<template>
  <div class="column full-height no-wrap">
    <div class="row items-center q-gutter-xs q-pa-xs" style="border-bottom: 1px solid rgba(128,128,128,0.2)">
      <q-btn-toggle
        v-model="mode"
        dense
        no-caps
        toggle-color="primary"
        :options="[
          { label: 'Chat', value: 'Chat' },
          { label: 'Partner', value: 'Partner' },
          { label: 'Agent', value: 'Agent' },
          { label: 'Workspace', value: 'Workspace' },
        ]"
      />
      <q-select
        v-if="mode === 'Workspace'"
        v-model="workspaceBackend"
        :options="Object.keys(workspaceBackends)"
        dense
        outlined
        style="min-width: 110px"
      />
      <q-space />
      <q-btn flat dense round icon="delete_sweep" size="sm" @click="clearChat" title="Clear" />
      <q-btn flat dense round icon="download" size="sm" @click="exportChat" title="Export DOCX" />
    </div>

    <q-scroll-area ref="scrollArea" class="col q-pa-md">
      <div v-if="messages.length === 0" class="text-center text-grey q-pa-xl">
        <q-icon name="smart_toy" size="48px" color="secondary" />
        <div class="text-h6 q-mt-sm">BibleMate AI ({{ mode }})</div>
        <div class="text-caption q-mt-xs">
          Tip: Prefix with <code>@tool_name</code> or ask any Bible study question. Current verse: {{ store.bookName(tab.b) }} {{ tab.c }}:{{ tab.v }}
        </div>
      </div>

      <div v-for="(m, idx) in messages" :key="idx" class="q-mb-md">
        <q-chat-message
          :name="m.role === 'user' ? 'You' : 'BibleMate AI'"
          :sent="m.role === 'user'"
          :bg-color="m.role === 'user' ? 'primary' : (store.settings.dark_mode ? 'grey-9' : 'grey-3')"
          :text-color="m.role === 'user' ? 'white' : (store.settings.dark_mode ? 'white' : 'black')"
        >
          <div v-if="m.role === 'user'" style="white-space: pre-wrap">{{ m.content }}</div>
          <div v-else v-html="renderMarkdown(m.content)" />
        </q-chat-message>
      </div>
    </q-scroll-area>

    <div class="row items-end q-gutter-xs q-pa-sm" style="border-top: 1px solid rgba(128,128,128,0.2)">
      <q-input
        v-model="input"
        type="textarea"
        autogrow
        outlined
        dense
        class="col"
        :placeholder="`Ask BibleMate AI (${mode})...`"
        :disable="streaming"
        @keydown.ctrl.enter.prevent="send"
        @keydown.meta.enter.prevent="send"
      />
      <q-btn v-if="!streaming" color="primary" icon="send" round @click="send" />
      <q-btn v-else color="negative" icon="stop" round @click="stop" />
    </div>
  </div>
</template>

<script setup lang="ts">
import { onMounted, onUnmounted, ref, watch } from 'vue'
import { useQuasar } from 'quasar'
import { marked } from 'marked'
import { callGo, onGoEvent } from '../../bridge/wails'
import { TabItem, useAppStore } from '../../stores/appStore'

const props = defineProps<{ tab: TabItem }>()
const store = useAppStore()
const $q = useQuasar()

const mode = ref(props.tab.title === 'Partner' || props.tab.title === 'Agent' || props.tab.title === 'Workspace' ? props.tab.title : 'Chat')
const input = ref(props.tab.query || '')
const messages = ref<{ role: string; content: string }[]>([])
const streaming = ref(false)
const workspaceBackends = ref<Record<string, string>>({})
const workspaceBackend = ref(store.settings.workspace_backend || 'agy')
let currentStreamId = ''
let offChunk: (() => void) | null = null
let offDone: (() => void) | null = null

function renderMarkdown(md: string): string {
  return marked.parse(md || '') as string
}

async function send() {
  const text = input.value.trim()
  if (!text || streaming.value) return
  input.value = ''
  messages.value.push({ role: 'user', content: text })
  messages.value.push({ role: 'assistant', content: '' })
  const assistantIdx = messages.value.length - 1
  streaming.value = true

  try {
    if (mode.value === 'Workspace') {
      const res = await callGo<string>('RunWorkspacePrompt', workspaceBackend.value, text)
      messages.value[assistantIdx].content = res || '(No output)'
      streaming.value = false
      return
    }

    currentStreamId = `s_${Date.now()}`
    const sysPrompt =
      mode.value === 'Agent'
        ? `You are BibleMate AI Autonomous Agent. Current active verse: ${store.bookName(props.tab.b)} ${props.tab.c}:${props.tab.v}. Provide thorough biblical analysis with references.`
        : mode.value === 'Partner'
        ? `You are BibleMate AI Study Partner. Current active verse: ${store.bookName(props.tab.b)} ${props.tab.c}:${props.tab.v}.`
        : `You are BibleMate AI, an assistant for Bible study. Current active verse: ${store.bookName(props.tab.b)} ${props.tab.c}:${props.tab.v}.`

    const payload = [{ role: 'system', content: sysPrompt }, ...messages.value.slice(0, -1)]
    await callGo('StreamAIChat', currentStreamId, payload)
  } catch (err: any) {
    if (!messages.value[assistantIdx].content) {
      messages.value[assistantIdx].content = `Error: ${err?.message || err}`
    }
    streaming.value = false
  }
}

async function stop() {
  await callGo('CancelAIChat')
  streaming.value = false
}

function clearChat() {
  messages.value = []
}

async function exportChat() {
  const txt = messages.value.map((m) => `[${m.role.toUpperCase()}]\n${m.content}`).join('\n\n---\n\n')
  const saved = await callGo<string>('ExportDOCX', 'BibleMate_AI_Conversation', txt)
  if (saved) $q.notify({ message: `Saved to ${saved}`, type: 'positive' })
}

onMounted(async () => {
  workspaceBackends.value = (await callGo<Record<string, string>>('GetWorkspaceBackends')) || {}
  offChunk = onGoEvent('ai:chunk', (data: any) => {
    if (data?.id === currentStreamId && messages.value.length > 0) {
      messages.value[messages.value.length - 1].content += data.chunk || ''
    }
  })
  offDone = onGoEvent('ai:done', (data: any) => {
    if (data?.id === currentStreamId) {
      streaming.value = false
    }
  })
  if (input.value) send()
})

onUnmounted(() => {
  offChunk?.()
  offDone?.()
})

watch(() => props.tab.query, (q) => {
  if (q) {
    input.value = q
    send()
  }
})
</script>
