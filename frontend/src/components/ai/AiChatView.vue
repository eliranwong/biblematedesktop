<template>
  <div class="column full-height no-wrap bm-agents" @click="onAgentLink">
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
        <q-btn flat dense round icon="tune" size="sm" :title="store.t('Persona and skill')" @click="showOptions = !showOptions" />
        <q-btn flat dense round icon="folder" size="sm" :title="store.t('Saved studies')" @click="toggleFiles" />
        <q-btn flat dense round icon="add_comment" size="sm" :title="store.t('New conversation')" @click="newConversation" />
        <q-btn flat dense round icon="delete_sweep" size="sm" :title="store.t('Clear')" @click="clearChat" />
        <q-btn flat dense round icon="download" size="sm" :title="store.t('Export DOCX')" @click="exportChat" />
      </div>
      <div v-if="showOptions" class="row items-center q-gutter-xs q-mt-xs">
        <q-select
          v-model="persona"
          :options="filteredPersonas"
          emit-value
          map-options
          use-input
          input-debounce="0"
          dense
          outlined
          :label="store.t('Persona')"
          style="min-width: 190px"
          :disable="streaming"
          @filter="filterPersonas"
        />
        <q-select
          v-model="skill"
          :options="filteredSkills"
          emit-value
          map-options
          use-input
          input-debounce="0"
          dense
          outlined
          :label="store.t('Skill')"
          style="min-width: 160px; max-width: 280px"
          :disable="streaming"
          @filter="filterSkills"
        />
      </div>
    </div>

    <div v-if="filesOpen" class="bm-file-tree column no-wrap">
      <div class="row items-center q-px-sm q-py-xs">
        <div class="text-caption text-weight-bold col">{{ store.t('Saved studies') }}</div>
        <q-btn flat dense round icon="refresh" size="sm" @click="loadFiles" />
        <q-btn flat dense round icon="close" size="sm" @click="filesOpen = false" />
      </div>
      <q-scroll-area class="col">
        <q-tree
          :nodes="fileNodes"
          node-key="id"
          dense
          no-connectors
          :selected="selectedFileId"
          @update:selected="onSelectFile"
        />
        <div v-if="!fileNodes.length" class="text-caption text-grey q-pa-sm">{{ store.t('No files yet') }}</div>
      </q-scroll-area>
    </div>

    <div v-if="doc" class="col column no-wrap q-pa-sm">
      <div class="row items-center q-gutter-xs q-mb-xs">
        <q-btn flat dense no-caps icon="arrow_back" :label="store.t('Back')" @click="closeDoc" />
        <div class="col text-subtitle2 ellipsis">{{ doc.name }}</div>
        <q-btn
          v-if="doc.kind === 'md' && doc.editable"
          flat
          dense
          no-caps
          :icon="editing ? 'visibility' : 'edit'"
          :label="store.t(editing ? 'Read' : 'Edit')"
          @click="editing = !editing"
        />
        <q-btn v-if="editing" flat dense no-caps icon="save" :label="store.t('Save')" @click="saveDoc" />
        <q-btn v-if="doc.kind === 'docx'" flat dense no-caps icon="download" :label="store.t('Export')" @click="exportDoc" />
      </div>
      <q-scroll-area v-if="doc.kind === 'md' && !editing" class="col">
        <div class="bm-agent-body q-pr-sm" v-html="renderMarkdown(doc.text)" />
      </q-scroll-area>
      <textarea v-else-if="doc.kind === 'md'" v-model="doc.text" class="col bm-file-edit" />
      <q-scroll-area v-else-if="doc.kind === 'image'" class="col">
        <img :src="doc.image" :alt="doc.name" style="max-width: 100%; height: auto" />
      </q-scroll-area>
      <div v-else class="text-grey q-pa-md">{{ store.t('Use Export to save this Word file.') }}</div>
    </div>

    <q-scroll-area v-else ref="scrollArea" class="col q-pa-md">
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
            <div v-if="streaming && idx === messages.length - 1" class="row items-center q-mb-xs text-caption text-secondary text-weight-bold">
              <q-spinner-dots size="16px" class="q-mr-xs" />
              {{ store.t('Live execution') }}
            </div>
            <q-expansion-item
              v-if="m.thinking"
              dense
              icon="psychology"
              :label="store.t('Agent Thinking Monologue')"
              :model-value="panelShown(idx, 'think')"
              header-class="text-caption text-secondary"
              class="bm-agent-panel q-mb-xs"
              @update:model-value="setPanel(idx, 'think', $event)"
            >
              <div class="q-pa-sm bm-agent-log" v-html="renderMarkdown(m.thinking)" />
            </q-expansion-item>
            <q-expansion-item
              v-if="m.toolStatus || m.toolOutput"
              dense
              icon="construction"
              :label="store.t('Currently Executed Tool/Skill')"
              :model-value="panelShown(idx, 'tool')"
              header-class="text-caption text-secondary"
              class="bm-agent-panel q-mb-xs"
              @update:model-value="setPanel(idx, 'tool', $event)"
            >
              <div v-if="m.toolStatus" class="q-pa-sm text-caption">{{ m.toolStatus }}</div>
              <pre v-if="m.toolOutput" class="bm-agent-log q-ma-sm">{{ m.toolOutput }}</pre>
            </q-expansion-item>
            <q-expansion-item
              v-if="m.logs"
              dense
              icon="terminal"
              :label="store.t('System Logs (Stdout/Logger)')"
              :model-value="panelShown(idx, 'logs')"
              header-class="text-caption text-secondary"
              class="bm-agent-panel q-mb-sm"
              @update:model-value="setPanel(idx, 'logs', $event)"
            >
              <pre class="bm-agent-log q-ma-sm">{{ m.logs }}</pre>
            </q-expansion-item>
            <div class="bm-agent-body" v-html="renderMarkdown(m.content)" />
            <div
              v-if="m.content && !(streaming && idx === messages.length - 1)"
              class="row justify-end q-mt-xs"
            >
              <q-btn
                flat
                dense
                round
                size="sm"
                class="bm-agent-copy"
                :icon="copiedIdx === idx ? 'check' : 'content_copy'"
                :color="copiedIdx === idx ? 'positive' : undefined"
                :aria-label="store.t('Copy')"
                @click="copyResponse(m.content, idx)"
              >
                <q-tooltip>{{ store.t('Copy') }}</q-tooltip>
              </q-btn>
            </div>
          </div>
        </q-chat-message>
      </div>
    </q-scroll-area>

    <template v-if="!doc">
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
      <q-btn flat dense no-caps icon="format_quote" :label="store.t('Quote highlight')" :disable="streaming" @mousedown.prevent @click="quoteHighlight" />
      <q-btn flat dense no-caps icon="menu_book" :label="store.t('Quote this verse')" :disable="streaming" @click="quoteVerse" />
    </div>
    <div v-if="slashVisible" class="q-px-sm q-pt-xs">
      <q-list ref="slashListEl" dense bordered class="bm-slash rounded-borders">
        <q-item
          v-for="(cmd, i) in slashMatches"
          :key="cmd"
          clickable
          :active="i === slashIndex"
          active-class="bg-primary text-white"
          @mousedown.prevent
          @click="applySlash(cmd)"
        >
          <q-item-section class="text-mono">{{ cmd }}</q-item-section>
        </q-item>
      </q-list>
    </div>
    <div class="row items-end q-gutter-xs q-pa-sm" style="border-top: 1px solid rgba(128,128,128,0.2)">
      <q-input
        v-model="input"
        type="textarea"
        autogrow
        outlined
        dense
        class="col"
        :placeholder="store.t('Ask, or /bible NET John 3:16…  Ctrl+S or ⌘/Ctrl+Enter to send')"
        :disable="streaming"
        @keydown="onSlashKey"
        @keydown.ctrl.enter.prevent="send"
        @keydown.meta.enter.prevent="send"
        @keydown.ctrl.s.prevent="send"
        @keydown.meta.s.prevent="send"
        @keydown.escape="slashDismissed = true"
      />
      <q-btn v-if="!streaming" color="primary" icon="send" round :disable="sendDisabled" @click="send" />
      <q-btn v-else color="negative" icon="stop" round @click="stop" />
    </div>
    </template>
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
  toolOutput?: string
  logs?: string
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
const workspaceCommands = ref<string[]>([])
const input = ref('')
const slashDismissed = ref(false)
const slashIndex = ref(0)
const slashBuiltins = [
  '/bible', '/commentary', '/xrefs', '/lexicon', '/morphology', '/interlinear', '/original',
  '/search', '/summary', '/chapter-summary', '/analysis', '/book-analysis', '/testimony',
]
const slashMatches = computed(() => {
  const value = input.value
  if (!value.startsWith('/') || value.includes(' ') || value.includes('\n')) return []
  const commands = [
    ...slashBuiltins,
    ...skills.value.filter((name) => name !== 'Auto').map((name) => '/' + name),
    ...workspaceCommands.value.map((name) => '/' + name),
  ]
  const seen = new Set<string>()
  return commands.filter((cmd) => {
    const key = cmd.toLowerCase()
    if (seen.has(key) || !key.startsWith(value.toLowerCase())) return false
    seen.add(key)
    return true
  })
})
const quotes = ref<{ label: string; text: string }[]>([])
const messages = ref<ChatMsg[]>([])
const streaming = ref(false)
const showOptions = ref(localStorage.getItem('bm-agent-options') === '1')
const panelOpen = ref<Record<string, boolean>>({})
const filesOpen = ref(false)
const fileNodes = ref<WorkspaceNode[]>([])
const selectedFileId = ref('')
const doc = ref<WorkspaceDoc | null>(null)
const editing = ref(false)
const copiedIdx = ref<number | null>(null)
let copiedTimer: ReturnType<typeof setTimeout> | null = null

interface WorkspaceNode {
  id: string
  label: string
  dir?: boolean
  children?: WorkspaceNode[]
}

interface WorkspaceDoc {
  kind: string
  name: string
  text: string
  image: string
  path: string
  editable: boolean
}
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
const filteredPersonas = ref<{ label: string; value: string }[]>([])
const filteredSkills = ref<{ label: string; value: string }[]>([])
function filterCatalog(all: { label: string; value: string }[], val: string) {
  const q = val.trim().toLowerCase()
  return q ? all.filter((opt) => opt.label.toLowerCase().includes(q) || opt.value.toLowerCase().includes(q)) : all
}
function filterPersonas(val: string, update: (fn: () => void) => void) {
  update(() => { filteredPersonas.value = filterCatalog(personaOptions.value, val) })
}
function filterSkills(val: string, update: (fn: () => void) => void) {
  update(() => { filteredSkills.value = filterCatalog(skillOptions.value, val) })
}
watch(personaOptions, (opts) => { filteredPersonas.value = opts }, { immediate: true })
watch(skillOptions, (opts) => { filteredSkills.value = opts }, { immediate: true })
const slashListEl = ref<{ $el?: HTMLElement } | null>(null)
function scrollSlashItem() {
  nextTick(() => {
    slashListEl.value?.$el?.querySelector('.q-item--active')?.scrollIntoView({ block: 'nearest' })
  })
}
watch(slashIndex, scrollSlashItem)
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
  copiedIdx.value = null
}

async function newConversation() {
  messages.value = []
  copiedIdx.value = null
  quotes.value = []
  input.value = ''
  await callGo('ClearAgentSession', backend.value)
}

async function copyResponse(text: string, idx: number) {
  if (!text) return
  try {
    await navigator.clipboard.writeText(text)
    copiedIdx.value = idx
    if (copiedTimer) clearTimeout(copiedTimer)
    copiedTimer = setTimeout(() => {
      if (copiedIdx.value === idx) copiedIdx.value = null
    }, 1500)
    $q.notify({ message: store.t('Copied'), type: 'positive', timeout: 1200 })
  } catch (err) {
    $q.notify({ message: String(err), type: 'warning' })
  }
}

async function exportChat() {
  const txt = messages.value.map((m) => `[${m.role.toUpperCase()}]\n${m.content}`).join('\n\n---\n\n')
  const saved = await callGo<string>('ExportDOCX', 'BibleMate_Agents', txt)
  if (saved) $q.notify({ message: `${store.t('Saved to')} ${saved}`, type: 'positive' })
}

async function loadCatalog() {
  const catalog = await callGo<{ personas?: { name: string }[]; skills?: string[]; commands?: string[] }>('GetAgentCatalog', backend.value)
  personas.value = (catalog?.personas || []).map((p) => p.name)
  skills.value = catalog?.skills?.length ? catalog.skills : ['Auto']
  workspaceCommands.value = catalog?.commands || []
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
      case 'replace_thinking':
        last.thinking = data.content || ''
        break
      case 'tool':
        last.toolStatus = data.content || ''
        break
      case 'tool_output':
        last.toolOutput = data.content || ''
        break
      case 'log':
        last.logs = (last.logs || '') + (data.content || '')
        break
      case 'error':
        last.logs = (last.logs || '') + (data.content || '') + '\n'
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
  if (copiedTimer) clearTimeout(copiedTimer)
})

watch(backend, async (id) => {
  store.settings.workspace_backend = id
  store.saveSettings()
  await loadCatalog()
})
watch(persona, (v) => localStorage.setItem('bm-agent-persona', v))
watch(skill, (v) => localStorage.setItem('bm-agent-skill', v))
watch(showOptions, (v) => localStorage.setItem('bm-agent-options', v ? '1' : '0'))
watch(streaming, (on, was) => {
  if (was && !on) {
    const idx = messages.value.length - 1
    const next = { ...panelOpen.value }
    for (const kind of ['think', 'tool', 'logs']) next[panelKey(idx, kind)] = false
    panelOpen.value = next
  }
})

function panelKey(idx: number, kind: string) {
  return `${idx}:${kind}`
}

function panelShown(idx: number, kind: string) {
  const key = panelKey(idx, kind)
  if (key in panelOpen.value) return panelOpen.value[key]
  return streaming.value && idx === messages.value.length - 1
}

function setPanel(idx: number, kind: string, open: boolean) {
  panelOpen.value = { ...panelOpen.value, [panelKey(idx, kind)]: open }
}

function toggleFiles() {
  filesOpen.value = !filesOpen.value
  if (filesOpen.value) void loadFiles()
}

async function loadFiles() {
  fileNodes.value = (await callGo<WorkspaceNode[]>('ListWorkspaceFiles')) || []
}

function findNode(nodes: WorkspaceNode[], id: string): WorkspaceNode | null {
  for (const node of nodes) {
    if (node.id === id) return node
    if (node.children) {
      const hit = findNode(node.children, id)
      if (hit) return hit
    }
  }
  return null
}

function canEditFile(id: string) {
  const lower = id.toLowerCase()
  if (!lower.endsWith('.md')) return false
  if (lower === 'readme.md' || lower.endsWith('/readme.md')) return false
  if (lower === 'docs' || lower.startsWith('docs/')) return false
  if (lower === 'images/timelines' || lower.startsWith('images/timelines/')) return false
  return true
}

async function onSelectFile(id: string) {
  if (!id) return
  const node = findNode(fileNodes.value, id)
  if (!node || node.dir) return
  selectedFileId.value = id
  try {
    const got = await callGo<{ kind: string; name: string; text: string; image: string; path?: string }>('ReadWorkspaceFile', id)
    if (!got) return
    const path = got.path || id
    doc.value = { ...got, path, editable: canEditFile(path) }
    editing.value = false
  } catch (err) {
    $q.notify({ message: String(err), type: 'warning' })
  }
}

function onAgentLink(ev: MouseEvent) {
  const link = (ev.target as Element | null)?.closest?.('a[href]') as HTMLAnchorElement | null
  if (!link?.closest('.bm-agent-body, .bm-agent-log')) return
  const href = (link.getAttribute('href') || '').trim()
  const label = (link.textContent || '').replace(/\s+/g, ' ').trim()
  if ((!href || href.startsWith('#') || /^javascript:/i.test(href)) && !label) return
  ev.preventDefault()
  ev.stopPropagation()
  void openAgentLink(href, label)
}

async function openAgentLink(href: string, label: string) {
  try {
    const got = await callGo<{
      kind: string
      book?: number
      chapter?: number
      verse?: number
      url?: string
      file_kind?: string
      name?: string
      text?: string
      image?: string
      path?: string
    }>('ResolveAgentLink', href, label)
    if (got?.kind === 'bible' && got.book && got.chapter) {
      store.openInArea1(store.windowBible(), got.book, got.chapter, got.verse || 1)
      return
    }
    if (got?.kind === 'url' && got.url) {
      void callGo('OpenExternalURL', got.url)
      return
    }
    if (got?.kind === 'file' && got.file_kind) {
      const path = got.path || ''
      doc.value = {
        kind: got.file_kind,
        name: got.name || '',
        text: got.text || '',
        image: got.image || '',
        path,
        editable: !!path && canEditFile(path),
      }
      editing.value = false
      selectedFileId.value = path
      return
    }
  } catch (err) {
    $q.notify({ message: String(err), type: 'warning' })
  }
}

function closeDoc() {
  doc.value = null
  editing.value = false
  selectedFileId.value = ''
}

async function saveDoc() {
  const current = doc.value
  if (!current) return
  try {
    await callGo('SaveWorkspaceFile', current.path, current.text)
    editing.value = false
    $q.notify({ message: store.t('Saved!'), type: 'positive' })
  } catch (err) {
    $q.notify({ message: String(err), type: 'warning' })
  }
}

async function exportDoc() {
  const current = doc.value
  if (!current) return
  try {
    const saved = await callGo<string>('ExportWorkspaceFile', current.path)
    if (saved) $q.notify({ message: `${store.t('Saved to')} ${saved}`, type: 'positive' })
  } catch (err) {
    $q.notify({ message: String(err), type: 'warning' })
  }
}
const slashVisible = computed(() => !slashDismissed.value && slashMatches.value.length > 0)
watch(input, () => {
  slashDismissed.value = false
})
watch(slashMatches, () => {
  slashIndex.value = 0
})

function onSlashKey(e: KeyboardEvent) {
  if (!slashVisible.value) return
  if (e.key === 'ArrowDown') {
    e.preventDefault()
    slashIndex.value = (slashIndex.value + 1) % slashMatches.value.length
    return
  }
  if (e.key === 'ArrowUp') {
    e.preventDefault()
    slashIndex.value = (slashIndex.value - 1 + slashMatches.value.length) % slashMatches.value.length
    return
  }
  if (e.key === 'Tab' || (e.key === 'Enter' && !e.ctrlKey && !e.metaKey)) {
    e.preventDefault()
    applySlash(slashMatches.value[slashIndex.value] || slashMatches.value[0])
  }
}

function applySlash(cmd: string) {
  input.value = cmd + ' '
  slashDismissed.value = true
}

watch(() => store.agentInbox, () => takeInbox())
</script>

<style scoped>
.bm-agents {
  position: relative;
}
.bm-file-tree {
  position: absolute;
  z-index: 4;
  top: 42px;
  bottom: 0;
  left: 0;
  width: 280px;
  background: #fff;
  border-right: 1px solid rgba(128, 128, 128, 0.35);
}
.bm-file-edit {
  width: 100%;
  min-height: 0;
  resize: none;
  border: 1px solid rgba(128, 128, 128, 0.35);
  border-radius: 8px;
  padding: 10px;
  font: inherit;
  font-size: 1.05rem;
  line-height: 1.55;
  background: transparent;
  color: inherit;
}
.bm-agent-body :deep(a),
.bm-agent-log :deep(a) {
  color: #9d174d;
  text-decoration: underline;
}
.bm-agents :deep(.q-message-name) {
  font-size: 0.75rem;
  font-weight: 600;
}
.bm-agent-body {
  font-size: 1.12rem;
  line-height: 1.6;
}
.bm-agent-copy {
  opacity: 0.6;
  transition: opacity 0.15s ease;
}
.bm-agent-copy:hover,
.bm-agent-copy:focus-visible {
  opacity: 1;
}
.bm-agent-panel {
  border: 1px solid rgba(128, 128, 128, 0.35);
  border-radius: 8px;
}
.bm-slash {
  max-height: 220px;
  overflow: auto;
}
.bm-agent-body :deep(h1) { font-size: 1.2rem; margin: 0.4em 0 0.2em; }
.bm-agent-body :deep(h2) { font-size: 1.08rem; margin: 0.4em 0 0.2em; }
.bm-agent-body :deep(h3),
.bm-agent-body :deep(h4) { font-size: 1rem; margin: 0.35em 0 0.15em; }
.bm-agent-body :deep(p) { margin: 0.35em 0; }
.bm-agent-log {
  margin: 4px 0 0;
  max-height: 160px;
  overflow: auto;
  white-space: pre-wrap;
  font-size: 0.75rem;
  line-height: 1.4;
  font-family: ui-monospace, SFMono-Regular, Menlo, monospace;
}
</style>
