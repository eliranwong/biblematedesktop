<template>
  <div class="column full-height no-wrap">
    <div class="q-pa-xs" style="border-bottom: 1px solid rgba(128,128,128,0.2)">
      <div class="row items-center q-gutter-xs">
        <div class="text-subtitle2 text-weight-bold q-pl-xs">{{ store.t('BibleMate Agents') }}</div>
        <q-select
          v-model="backend"
          :options="backendOptions"
          emit-value
          map-options
          dense
          outlined
          style="min-width: 170px"
          :disable="streaming"
        />
        <q-space />
        <q-btn flat dense round icon="add_comment" size="sm" :title="store.t('New conversation')" @click="newConversation" />
        <q-btn flat dense round icon="delete_sweep" size="sm" :title="store.t('Clear')" @click="clearChat" />
        <q-btn flat dense round icon="download" size="sm" :title="store.t('Export DOCX')" @click="exportChat" />
      </div>
      <div class="row items-center q-gutter-xs q-mt-xs">
        <q-select v-model="persona" :options="personaOptions" emit-value map-options dense outlined :label="store.t('Persona')" style="min-width: 190px" :disable="streaming" />
        <q-select v-model="skill" :options="skillOptions" emit-value map-options dense outlined :label="store.t('Skill')" style="min-width: 160px" :disable="streaming" />
      </div>
    </div>

    <q-scroll-area ref="scrollArea" class="col q-pa-md">
      <div v-if="messages.length === 0" class="text-center text-grey q-pa-lg">
        <q-icon name="smart_toy" size="48px" color="secondary" />
        <div class="text-h6 q-mt-sm">{{ store.t('BibleMate Agents') }}</div>
        <div class="text-caption q-mt-sm" style="max-width: 460px; margin: 0 auto">
          {{ store.t('Highlight text in the Bible, then choose Quote highlight. The buttons under the conversation look up the open verse in the local Bibles. A question that is not a lookup goes to the CLI you picked above.') }}
        </div>
        <div v-if="missing.length" class="text-caption q-mt-sm">
          {{ store.t('Not installed') }}: {{ missing.join(', ') }}
        </div>
      </div>

      <div v-for="(m, idx) in messages" :key="idx" class="q-mb-md">
        <q-chat-message
          :name="m.role === 'user' ? store.t('You') : agentName"
          :sent="m.role === 'user'"
          :bg-color="m.role === 'user' ? 'primary' : (store.settings.dark_mode ? 'grey-9' : 'grey-3')"
          :text-color="m.role === 'user' ? 'white' : (store.settings.dark_mode ? 'white' : 'black')"
        >
          <div v-if="m.role === 'user'" style="white-space: pre-wrap">{{ m.content }}</div>
          <div v-else>
            <q-expansion-item
              v-if="m.thinking"
              dense
              icon="psychology"
              :label="store.t('Reasoning')"
              header-class="text-caption text-secondary text-weight-bold"
              class="q-mb-sm"
              style="border: 1px solid rgba(199,194,121,0.35); border-radius: 6px;"
            >
              <div class="q-pa-sm text-caption" style="opacity: 0.9" v-html="renderMarkdown(m.thinking)" />
            </q-expansion-item>
            <div v-if="m.toolStatus && streaming && idx === messages.length - 1" class="text-caption text-amber-4 q-mb-xs">
              <q-spinner-dots size="14px" class="q-mr-xs" /> {{ m.toolStatus }}
            </div>
            <div v-html="renderMarkdown(m.content)" />
          </div>
        </q-chat-message>
      </div>
    </q-scroll-area>

    <div v-if="quotes.length" class="row q-gutter-xs q-px-sm q-pt-xs">
      <q-chip
        v-for="(q, i) in quotes"
        :key="i"
        removable
        dense
        color="secondary"
        text-color="white"
        @remove="quotes.splice(i, 1)"
      >
        {{ q.label }}
      </q-chip>
    </div>
    <div class="row items-center q-gutter-xs q-px-sm q-pt-xs" style="flex-wrap: wrap">
      <q-btn
        v-for="item in lookups"
        :key="item.label"
        flat
        dense
        no-caps
        size="sm"
        color="secondary"
        :label="item.label"
        :disable="streaming"
        @click="tapLookup(item)"
      />
    </div>
    <div class="row items-center q-gutter-xs q-px-sm q-pt-xs">
      <q-btn flat dense no-caps icon="format_quote" :label="store.t('Quote highlight')" :disable="streaming" @click="quoteHighlight" />
      <q-btn flat dense no-caps icon="menu_book" :label="store.t('Quote this verse')" :disable="streaming" @click="quoteVerse" />
    </div>
    <div class="row items-end q-gutter-xs q-pa-sm" style="border-top: 1px solid rgba(128,128,128,0.2)">
      <q-input
        v-model="input"
        type="textarea"
        autogrow
        outlined
        dense
        class="col"
        :placeholder="store.t('Ask, or /bible NET John 3:16…  ⌘/Ctrl+Enter to send')"
        :disable="streaming"
        @keydown.ctrl.enter.prevent="send"
        @keydown.meta.enter.prevent="send"
      />
      <q-btn v-if="!streaming" color="primary" icon="send" round :disable="sendDisabled" @click="send" />
      <q-btn v-else color="negative" icon="stop" round @click="stop" />
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, nextTick, onMounted, onUnmounted, ref, watch } from 'vue'
import { useQuasar } from 'quasar'
import { marked } from 'marked'
import { callGo, onGoEvent } from '../../bridge/wails'
import { selectedText } from '../../composables/useBibleEvents'
import { TabItem, useAppStore } from '../../stores/appStore'

interface ChatMsg {
  role: string
  content: string
  thinking?: string
  toolStatus?: string
}

interface BackendRow {
  id: string
  label: string
  available: boolean
}

const props = defineProps<{ tab: TabItem }>()
const store = useAppStore()
const $q = useQuasar()

const backends = ref<BackendRow[]>([])
const backend = ref(store.settings.workspace_backend || 'agy')
const persona = ref(localStorage.getItem('bm-agent-persona') || 'Auto')
const skill = ref(localStorage.getItem('bm-agent-skill') || 'Auto')
const personas = ref<string[]>(['Auto'])
const skills = ref<string[]>(['Auto'])
const input = ref('')
const quotes = ref<{ label: string; text: string }[]>([])
const messages = ref<ChatMsg[]>([])
const streaming = ref(false)
const scrollArea = ref<any>(null)
let currentStreamId = ''
let offWorkspace: (() => void) | null = null
let appliedInbox = 0

const backendOptions = computed(() =>
  backends.value.map((b) => ({
    label: b.available ? b.label : `${b.label} (${store.t('Not installed')})`,
    value: b.id,
    disable: !b.available,
  })),
)
function catalogOption(name: string) {
  return { label: name === 'Auto' ? store.t('Auto') : name, value: name }
}
const personaOptions = computed(() => personas.value.map(catalogOption))
const skillOptions = computed(() => skills.value.map(catalogOption))
const backendReady = computed(() => backends.value.some((b) => b.id === backend.value && b.available))
const agentName = computed(() => backends.value.find((b) => b.id === backend.value)?.label || 'Agents')
const missing = computed(() => backends.value.filter((b) => !b.available).map((b) => b.label))

const sendDisabled = computed(() => {
  const typed = input.value.trim()
  if (typed.startsWith('/')) return false
  return !backendReady.value
})

const lookups = computed(() => {
  const bible = store.currentBible || 'NET'
  const bcv = store.currentBCV
  const book = store.bookName(bcv.b, true)
  const ref = `${book} ${bcv.c}:${bcv.v}`
  const fav = String(store.settings.favorite_commentary || '').trim()
  const commentary = fav && !fav.includes(' ') ? `${fav} ${ref}` : ref
  return [
    { label: store.t('Bible'), command: `/bible ${bible} ${ref}`, send: true },
    { label: store.t('Commentary'), command: `/commentary ${commentary}`, send: true },
    { label: store.t('Cross-references'), command: `/xrefs ${bible} ${ref}`, send: true },
    { label: store.t('Morphology'), command: `/morphology ${ref}`, send: true },
    { label: store.t('Interlinear'), command: `/interlinear ${ref}`, send: true },
    { label: store.t('Hebrew/Greek'), command: `/original ${ref}`, send: true },
    { label: store.t('Summary'), command: `/summary ${book} ${bcv.c}`, send: true },
    { label: store.t('Book Analysis'), command: `/analysis ${book}`, send: true },
    { label: store.t('Lexicons'), command: '/lexicon ', send: false },
    { label: store.t('Search'), command: `/search ${bible} `, send: false },
    { label: store.t('Testimony'), command: '/testimony', send: true },
  ]
})

function renderMarkdown(md: string): string {
  return marked.parse(md || '') as string
}

function plainHTML(html: string) {
  const el = document.createElement('div')
  el.innerHTML = html || ''
  return (el.textContent || '').replace(/\s+/g, ' ').trim()
}

function scrollDown() {
  nextTick(() => scrollArea.value?.setScrollPercentage?.('vertical', 1, 150))
}

function addQuote(label: string, text: string) {
  const body = text.trim()
  if (!body) return
  if (quotes.value.some((q) => q.text === body)) return
  quotes.value.push({ label, text: body })
}

function quoteHighlight() {
  const text = selectedText()
  if (!text) {
    $q.notify({ message: store.t('Highlight some text first, then quote it here.'), type: 'warning' })
    return
  }
  const bcv = store.currentBCV
  const ref = `${store.bookName(bcv.b, true)} ${bcv.c}:${bcv.v}`
  addQuote(`${store.t('Quote highlight')} · ${ref}`, text)
}

async function quoteVerse() {
  const bcv = store.currentBCV
  const bible = store.currentBible
  const ref = `${bible} ${store.bookName(bcv.b, true)} ${bcv.c}:${bcv.v}`
  let text = ''
  try {
    const rows = await callGo<{ v: number; text: string }[]>('GetBibleChapterVerses', bible, bcv.b, bcv.c)
    text = plainHTML((rows || []).find((r) => r.v === bcv.v)?.text || '')
  } catch {
    text = ''
  }
  addQuote(ref, text || ref)
}

function composedPrompt(user: string) {
  const quoted = quotes.value
    .map((q) => `> ${q.label}\n> ${q.text.replace(/\n/g, '\n> ')}`)
    .join('\n\n')
  return [quoted, user].filter(Boolean).join('\n\n')
}

function tapLookup(item: { command: string; send: boolean }) {
  input.value = item.command
  if (item.send) void send()
}

async function send() {
  const user = input.value.trim()
  const localLookup = user.startsWith('/')
  if ((!user && quotes.value.length === 0) || streaming.value) return
  if (!localLookup && !backendReady.value) return
  input.value = ''
  messages.value.push({ role: 'user', content: user || composedPrompt('') })
  messages.value.push({ role: 'assistant', content: '', thinking: '', toolStatus: '' })
  const assistantIdx = messages.value.length - 1
  streaming.value = true
  currentStreamId = `s_${Date.now()}`
  const streamID = currentStreamId
  scrollDown()
  try {
    if (user.startsWith('/')) {
      const lookup = await callGo<{ direct: boolean; text: string }>('RunAgentLookup', user)
      if (currentStreamId !== streamID) return
      if (lookup?.direct) {
        messages.value[assistantIdx].content = lookup.text || store.t('(no output)')
        streaming.value = false
        scrollDown()
        return
      }
    }
    const text = composedPrompt(user)
    quotes.value = []
    messages.value[assistantIdx - 1].content = text
    await callGo('StreamWorkspacePrompt', streamID, backend.value, text, persona.value || 'Auto', skill.value || 'Auto')
  } catch (err: any) {
    if (currentStreamId === streamID && !messages.value[assistantIdx].content) {
      messages.value[assistantIdx].content = `${store.t('Error')}: ${err?.message || err}`
    }
    if (currentStreamId === streamID) streaming.value = false
  }
}

async function stop() {
  currentStreamId = ''
  await callGo('CancelAIChat')
  streaming.value = false
  const last = messages.value[messages.value.length - 1]
  if (last && last.role === 'assistant' && !last.content) last.content = store.t('Stopped.')
}

function clearChat() {
  messages.value = []
}

async function newConversation() {
  messages.value = []
  quotes.value = []
  input.value = ''
  await callGo('ClearAgentSession', backend.value)
}

async function exportChat() {
  const txt = messages.value.map((m) => `[${m.role.toUpperCase()}]\n${m.content}`).join('\n\n---\n\n')
  const saved = await callGo<string>('ExportDOCX', 'BibleMate_Agents', txt)
  if (saved) $q.notify({ message: `${store.t('Saved to')} ${saved}`, type: 'positive' })
}

async function loadCatalog() {
  const catalog = await callGo<{ personas?: { name: string }[]; skills?: string[] }>('GetAgentCatalog', backend.value)
  personas.value = (catalog?.personas || []).map((p) => p.name)
  skills.value = catalog?.skills?.length ? catalog.skills : ['Auto']
  if (!personas.value.length) personas.value = ['Auto']
  if (!personas.value.includes(persona.value)) persona.value = 'Auto'
  if (!skills.value.includes(skill.value)) skill.value = 'Auto'
}

function takeInbox() {
  const box = store.agentInbox
  if (!box || box.n === appliedInbox) return
  appliedInbox = box.n
  for (const q of box.quotes || []) addQuote(q.label, q.text)
  if (box.prompt) input.value = box.prompt
  store.agentInbox = null
}

onMounted(async () => {
  backends.value = (await callGo<BackendRow[]>('GetAgentBackends')) || []
  if (!backends.value.some((b) => b.id === backend.value && b.available)) {
    const first = backends.value.find((b) => b.available)
    if (first) backend.value = first.id
  }
  await loadCatalog()
  const mine = store.area2Tabs.find((t) => t.id === props.tab.id)
  if (mine?.query) {
    input.value = mine.query
    mine.query = ''
  }
  takeInbox()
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
        if (data.content && !last.content) last.content = `${store.t('Error')}: ${data.content}`
        streaming.value = false
        break
    }
    scrollDown()
  })
})

onUnmounted(() => {
  offWorkspace?.()
})

watch(backend, async (id) => {
  store.settings.workspace_backend = id
  store.saveSettings()
  await loadCatalog()
})
watch(persona, (v) => localStorage.setItem('bm-agent-persona', v))
watch(skill, (v) => localStorage.setItem('bm-agent-skill', v))
watch(() => store.agentInbox, () => takeInbox())
</script>
