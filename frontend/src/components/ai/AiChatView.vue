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
          { label: 'Studio', value: 'Workspace' },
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
        <div class="text-h6 q-mt-sm">BibleMate AI ({{ mode === 'Workspace' ? 'Studio' : mode }})</div>
        <div class="text-caption q-mt-xs">
          Current verse: {{ store.bookName(tab.b) }} {{ tab.c }}:{{ tab.v }}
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
          <div v-else>
            <!-- Separated Reasoning / Thinking Panel -->
            <q-expansion-item
              v-if="m.thinking"
              dense
              icon="psychology"
              label="Reasoning"
              header-class="text-caption text-secondary text-weight-bold"
              class="q-mb-sm bordered rounded-borders"
              style="border: 1px solid rgba(199,194,121,0.35); border-radius: 6px;"
            >
              <div class="q-pa-sm text-caption" style="opacity: 0.9" v-html="renderMarkdown(m.thinking)" />
            </q-expansion-item>

            <!-- Tool activity status -->
            <div v-if="m.toolStatus && streaming && idx === messages.length - 1" class="text-caption text-amber-4 q-mb-xs">
              <q-spinner-dots size="14px" class="q-mr-xs" /> {{ m.toolStatus }}
            </div>

            <!-- Final Response -->
            <div v-html="renderMarkdown(m.content)" />
          </div>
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
        :placeholder="`Ask BibleMate AI (${mode === 'Workspace' ? 'Studio' : mode})...`"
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

interface ChatMsg {
  role: string
  content: string
  thinking?: string
  toolStatus?: string
}

const props = defineProps<{ tab: TabItem }>()
const store = useAppStore()
const $q = useQuasar()

const mode = ref(props.tab.title === 'Partner' || props.tab.title === 'Agent' || props.tab.title === 'Workspace' ? props.tab.title : 'Chat')
const input = ref(props.tab.query || '')
const messages = ref<ChatMsg[]>([])
const streaming = ref(false)
const workspaceBackends = ref<Record<string, string>>({})
const workspaceBackend = ref(store.settings.workspace_backend || 'agy')
let currentStreamId = ''
let rawBuffer = ''
let offChunk: (() => void) | null = null
let offDone: (() => void) | null = null
let offWorkspace: (() => void) | null = null

function renderMarkdown(md: string): string {
  return marked.parse(md || '') as string
}

function splitThinkTags(raw: string): { thinking: string; content: string } {
  const match = raw.match(/<think>([\s\S]*?)(?:<\/think>|$)/)
  if (!match) return { thinking: '', content: raw }
  const thinking = match[1].trim()
  const content = raw.replace(/<think>[\s\S]*?(?:<\/think>|$)/, '').trim()
  return { thinking, content }
}

async function send() {
  const text = input.value.trim()
  if (!text || streaming.value) return
  input.value = ''
  messages.value.push({ role: 'user', content: text })
  messages.value.push({ role: 'assistant', content: '', thinking: '', toolStatus: '' })
  const assistantIdx = messages.value.length - 1
  streaming.value = true
  currentStreamId = `s_${Date.now()}`
  rawBuffer = ''

  try {
    if (mode.value === 'Workspace') {
      await callGo('StreamWorkspacePrompt', currentStreamId, workspaceBackend.value, text)
      return
    }

    const sysPrompt =
      mode.value === 'Agent'
        ? `You are BibleMate AI Autonomous Agent. Current active verse: ${store.bookName(props.tab.b)} ${props.tab.c}:${props.tab.v}. Provide thorough biblical analysis with references.`
        : mode.value === 'Partner'
        ? `You are BibleMate AI Study Partner. Current active verse: ${store.bookName(props.tab.b)} ${props.tab.c}:${props.tab.v}.`
        : `You are BibleMate AI, an assistant for Bible study. Current active verse: ${store.bookName(props.tab.b)} ${props.tab.c}:${props.tab.v}.`

    const payload = [
      { role: 'system', content: sysPrompt },
      ...messages.value.slice(0, -1).map((m) => ({ role: m.role, content: m.content })),
    ]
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
      rawBuffer += data.chunk || ''
      const parsed = splitThinkTags(rawBuffer)
      const last = messages.value[messages.value.length - 1]
      last.thinking = parsed.thinking
      last.content = parsed.content
    }
  })
  offDone = onGoEvent('ai:done', (data: any) => {
    if (data?.id === currentStreamId) {
      streaming.value = false
    }
  })
  offWorkspace = onGoEvent('workspace:event', (data: any) => {
    if (data?.id !== currentStreamId || messages.value.length === 0) return
    const last = messages.value[messages.value.length - 1]
    switch (data.kind) {
      case 'thinking':
        last.thinking = (last.thinking || '') + (data.content || '')
        break
      case 'tool':
        last.toolStatus = data.content || ''
        break
      case 'text':
        last.content += data.content || ''
        break
      case 'replace_text':
        last.content = data.content || ''
        break
      case 'done':
        last.toolStatus = ''
        if (data.content && !last.content) {
          last.content = `Error: ${data.content}`
        }
        streaming.value = false
        break
    }
  })
  if (input.value) send()
})

onUnmounted(() => {
  offChunk?.()
  offDone?.()
  offWorkspace?.()
})

watch(() => props.tab.query, (q) => {
  if (q) {
    input.value = q
    send()
  }
})
</script>
