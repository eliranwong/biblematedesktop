<template>
  <div class="column full-height no-wrap q-pa-sm bm-notes">
    <div class="row items-center q-gutter-xs">
      <q-btn v-if="!isNotepad" flat dense no-caps icon="list" :label="`${store.t('Notes')} (${notes.length})`" @click="showIndex = !showIndex" />
      <q-input
        v-if="!isNotepad"
        v-model="passage"
        dense
        outlined
        class="col"
        :placeholder="store.t('Enter bible verse reference(s) here...')"
        @keyup.enter="jump"
      />
      <q-badge v-else color="primary">{{ store.t('Notepad') }}</q-badge>
      <div class="text-subtitle2">{{ isNotepad ? '~/biblemate/notes/notepad.md' : noteKind }}</div>
      <q-space />
      <q-btn flat dense round :icon="reading ? 'edit' : 'visibility'" :title="store.t(reading ? 'Edit' : 'Read')" @click="reading = !reading" />
      <q-btn v-if="!isNotepad" flat dense round icon="cloud" :title="driveMessage" @click="driveAction">
        <q-tooltip>{{ driveMessage }}</q-tooltip>
      </q-btn>
      <q-btn color="primary" dense icon="save" :label="store.t('Save')" @click="save" />
      <q-btn v-if="!isNotepad" flat dense icon="delete" @click="remove" :title="store.t('Delete this note')" />
      <q-btn flat dense icon="download" :title="store.t('Download')">
        <q-menu>
          <q-list dense>
            <q-item clickable v-close-popup @click="downloadMarkdown">
              <q-item-section>{{ store.t('Download') }}</q-item-section>
            </q-item>
            <q-item clickable v-close-popup @click="exportDocx">
              <q-item-section>DOCX</q-item-section>
            </q-item>
            <q-item clickable v-close-popup @click="pickImport">
              <q-item-section>{{ store.t('Import') }}</q-item-section>
            </q-item>
            <q-item clickable v-close-popup @click="exportAll">
              <q-item-section>{{ store.t('Download All') }}</q-item-section>
            </q-item>
            <q-item clickable v-close-popup @click="importArchive">
              <q-item-section>{{ store.t('Import notes archive') }}</q-item-section>
            </q-item>
            <q-item clickable v-close-popup @click="rebuildIndex">
              <q-item-section>{{ store.t('Rebuild Index') }}</q-item-section>
            </q-item>
            <q-item v-if="isNotepad" clickable v-close-popup @click="clearNotepad">
              <q-item-section>{{ store.t('Clear notepad') }}</q-item-section>
            </q-item>
          </q-list>
        </q-menu>
      </q-btn>
      <input ref="fileInput" type="file" accept=".md,.txt,text/markdown,text/plain" style="display: none" @change="onImport" />
    </div>

    <div class="col column no-wrap relative-position bm-note-pane">
      <textarea
        v-if="!reading"
        v-model="content"
        class="bm-note-editor"
        :placeholder="store.t('Start typing your notes here...')"
      />
      <q-scroll-area v-else class="col bordered rounded-borders q-pa-md bm-note-read">
        <div class="bm-study-html" v-html="rendered" />
      </q-scroll-area>
      <div v-if="showIndex && !isNotepad" class="bm-note-index column">
        <q-input v-model="filter" dense outlined :placeholder="store.t('Find a note')" class="q-mb-xs" />
        <q-scroll-area class="col">
          <q-list dense>
            <q-item
              v-for="note in filteredNotes"
              :key="note.key"
              clickable
              :active="note.b === tab.b && note.c === tab.c && note.v === tab.v"
              active-class="bg-primary text-white"
              @click="openNote(note)"
            >
              <q-item-section>
                <q-item-label>{{ note.label }}</q-item-label>
                <q-item-label v-if="note.snippet" caption class="ellipsis">{{ note.snippet }}</q-item-label>
              </q-item-section>
            </q-item>
            <q-item v-if="!filteredNotes.length">
              <q-item-section class="text-grey">{{ store.t('No saved notes yet.') }}</q-item-section>
            </q-item>
          </q-list>
        </q-scroll-area>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref, watch } from 'vue'
import { useQuasar } from 'quasar'
import { marked } from 'marked'
import { callGo, onGoEvent } from '../../bridge/wails'
import { TabItem, useAppStore } from '../../stores/appStore'

const props = defineProps<{ tab: TabItem }>()
const store = useAppStore()
const $q = useQuasar()
const isNotepad = computed(() => props.tab.title === 'Notepad')
const noteKind = computed(() => store.t(props.tab.c <= 0 ? 'Book Note' : props.tab.v <= 0 ? 'Chapter Note' : 'Verse Note'))
const noteLabel = computed(() => {
  if (props.tab.c <= 0) return store.bookName(props.tab.b, true)
  if (props.tab.v <= 0) return `${store.bookName(props.tab.b)} ${props.tab.c}`
  return `${store.bookName(props.tab.b)} ${props.tab.c}:${props.tab.v}`
})
const content = ref('')
const loaded = ref('')
const driveConnected = ref(false)
const driveMessage = ref(store.t('Google Drive'))
const passage = ref('')
const filter = ref('')
const showIndex = ref(false)
const reading = ref(false)
interface NoteItem {
  key: string
  b: number
  c: number
  v: number
  label: string
  snippet?: string
}
const notes = ref<NoteItem[]>([])
const contentHits = ref<Record<string, string>>({})
let filterTimer = 0
function shortNoteQuery(q: string) {
  const chars = [...q]
  if (chars.length === 0) return true
  if (chars.length >= 2) return false
  return chars[0].charCodeAt(0) <= 127
}
watch(filter, (val) => {
  window.clearTimeout(filterTimer)
  const q = val.trim()
  if (shortNoteQuery(q)) {
    contentHits.value = {}
    return
  }
  filterTimer = window.setTimeout(async () => {
    const hits = (await callGo<{ key: string; snippet: string }[]>('SearchNotes', q)) || []
    const map: Record<string, string> = {}
    for (const hit of hits) map[hit.key] = hit.snippet
    contentHits.value = map
  }, 200)
})
const filteredNotes = computed(() => {
  const q = filter.value.trim().toLowerCase()
  if (!q) return notes.value
  const byLabel = notes.value
    .filter((note) => note.label.toLowerCase().includes(q))
    .map((note) => ({ ...note, snippet: contentHits.value[note.key] || '' }))
  const seen = new Set(byLabel.map((note) => note.key))
  const extra: NoteItem[] = []
  for (const [key, snippet] of Object.entries(contentHits.value)) {
    if (seen.has(key)) continue
    if (key === 'notepad') {
      extra.push({ key, b: 0, c: 0, v: 0, label: store.t('Notepad'), snippet })
      continue
    }
    const item = noteItem(key)
    if (item) extra.push({ ...item, snippet })
  }
  return [...byLabel, ...extra]
})

const rendered = ref('')
const fileInput = ref<HTMLInputElement | null>(null)
let renderTimer = 0

function schedulePreview() {
  window.clearTimeout(renderTimer)
  renderTimer = window.setTimeout(() => void renderPreview(), 150)
}

async function renderPreview() {
  const html = marked.parse(content.value || '') as string
  if (!html.trim()) {
    rendered.value = ''
    return
  }
  rendered.value = (await callGo<string>('LinkNoteHTML', html)) || html
}

function noteItem(key: string): NoteItem | null {
  const parts = key.split('_').map((part) => Number(part))
  if (parts.length !== 3 || parts.some((n) => Number.isNaN(n))) return null
  const [b, c, v] = parts
  let label = store.bookName(b, true)
  if (c > 0 && v > 0) label = `${store.bookName(b)} ${c}:${v}`
  else if (c > 0) label = `${store.bookName(b)} ${c} · ${store.t('Chapter Note')}`
  else label = `${label} · ${store.t('Book Note')}`
  return { key, b, c, v, label }
}

async function loadIndex() {
  const keys = (await callGo<string[]>('ListAllNotes')) || []
  notes.value = keys
    .map(noteItem)
    .filter((note): note is NoteItem => !!note)
    .sort((a, b) => a.b - b.b || a.c - b.c || a.v - b.v)
}

function openNote(note: NoteItem) {
  if (note.key === 'notepad') {
    store.openInArea2('Notepad', { label: store.t('Notepad') }, true)
    return
  }
  props.tab.b = note.b
  props.tab.c = note.c
  props.tab.v = note.v
}

async function load() {
  if (!isNotepad.value) passage.value = noteLabel.value
  if (isNotepad.value) {
    content.value = await callGo<string>('GetNotepad')
  } else {
    content.value = await callGo<string>('GetNote', props.tab.b, props.tab.c, props.tab.v)
  }
  loaded.value = content.value
}

function driveText(st?: { message?: string; last_sync?: string } | null) {
  if (st?.last_sync) {
    const when = new Date(st.last_sync)
    if (!Number.isNaN(when.getTime())) return `${store.t('Last sync')} ${when.toLocaleString()}`
  }
  const message = st?.message || ''
  return message ? store.t(message) : store.t('Google Drive')
}

async function refreshDrive() {
  const st = await callGo<{ connected: boolean; message: string; last_sync?: string }>('NotesSyncStatus')
  driveConnected.value = !!st?.connected
  driveMessage.value = driveText(st)
}

async function driveAction() {
  if (driveConnected.value) {
    const report = await callGo<{ error?: string; uploaded: number; downloaded: number; conflicts: number }>('SyncNotesNow')
    if (report?.error) $q.notify({ message: store.t(report.error), type: 'warning' })
    else $q.notify({ message: store.t('Notes synced'), type: 'positive', timeout: 1200 })
  } else {
    $q.notify({ message: store.t('Opening Google sign-in'), type: 'info', timeout: 1500 })
    const st = await callGo<{ message: string; connected: boolean; last_sync?: string }>('ConnectGoogleDrive')
    driveConnected.value = !!st?.connected
    driveMessage.value = driveText(st)
    $q.notify({ message: driveMessage.value, type: st?.connected ? 'positive' : 'warning' })
  }
  if (content.value === loaded.value) await load()
  await loadIndex()
}

async function jump() {
  const raw = passage.value.trim()
  const refs = (await callGo<{ b: number; c: number; v: number }[]>('CommentaryPassages', raw)) || []
  if (refs.length) {
    props.tab.b = refs[0].b
    props.tab.c = refs[0].c
    props.tab.v = refs[0].v
    return
  }
  if (raw && !/\d/.test(raw)) {
    const book = (await callGo<{ b: number; c: number; v: number }[]>('CommentaryPassages', `${raw} 1`)) || []
    if (book.length) {
      props.tab.b = book[0].b
      props.tab.c = 0
      props.tab.v = 0
      return
    }
  }
  $q.notify({ message: store.t('No passage in that reference'), type: 'warning' })
}

async function persist() {
  if (isNotepad.value) {
    await callGo('SaveNotepad', content.value)
    return
  }
  await callGo('SaveNote', props.tab.b, props.tab.c, props.tab.v, content.value)
  store.noteRevision++
  await loadIndex()
}

async function save() {
  await persist()
  $q.notify({ message: store.t('Saved!'), type: 'positive', timeout: 1200 })
}

function remove() {
  $q.dialog({
    title: store.t('Delete this note'),
    message: noteLabel.value,
    cancel: { label: store.t('Cancel'), flat: true },
    ok: { label: store.t('Delete'), color: 'negative' },
  }).onOk(async () => {
    await callGo('SaveNote', props.tab.b, props.tab.c, props.tab.v, '')
    content.value = ''
    store.noteRevision++
    await loadIndex()
    $q.notify({ message: store.t('Deleted'), type: 'positive', timeout: 1200 })
  })
}

function downloadMarkdown() {
  const name = isNotepad.value
    ? 'biblemate_notes.md'
    : `Note_${store.bookName(props.tab.b)}_${props.tab.c}_${props.tab.v}.md`
  const url = URL.createObjectURL(new Blob([content.value], { type: 'text/markdown' }))
  const link = document.createElement('a')
  link.href = url
  link.download = name
  link.click()
  URL.revokeObjectURL(url)
}

async function exportAll() {
  try {
    const saved = await callGo<string>('ExportNotesZip')
    if (saved) $q.notify({ message: `${store.t('Saved to')} ${saved}`, type: 'positive' })
  } catch (err) {
    $q.notify({ message: err instanceof Error ? err.message : store.t('No notes to export'), type: 'warning' })
  }
}

async function rebuildIndex() {
  await loadIndex()
  store.noteRevision++
  $q.notify({ message: store.t('Index rebuilt'), type: 'positive', timeout: 1200 })
}

async function importArchive() {
  try {
    const n = await callGo<number>('ImportNotesArchive')
    if (!n) return
    store.noteRevision++
    await loadIndex()
    await load()
    $q.notify({ message: `${store.t('Imported')} ${n} ${store.t('Notes')}`, type: 'positive' })
  } catch (err) {
    $q.notify({ message: err instanceof Error ? err.message : store.t('Could not import notes'), type: 'warning' })
  }
}

function pickImport() {
  fileInput.value?.click()
}

async function onImport(ev: Event) {
  const input = ev.target as HTMLInputElement
  const file = input.files?.[0]
  input.value = ''
  if (!file) return
  content.value = await file.text()
  await persist()
  $q.notify({ message: `${store.t('Imported')} ${file.name}`, type: 'positive', timeout: 1200 })
}

function clearNotepad() {
  $q.dialog({
    title: store.t('Clear the notepad?'),
    message: store.t('This removes the text saved in the notepad.'),
    cancel: { label: store.t('Cancel'), flat: true },
    ok: { label: store.t('Delete'), color: 'negative' },
  }).onOk(async () => {
    content.value = ''
    await callGo('SaveNotepad', '')
    $q.notify({ message: store.t('Cleared'), type: 'positive', timeout: 1200 })
  })
}

async function exportDocx() {
  const name = isNotepad.value ? 'Notepad' : `Note_${store.bookName(props.tab.b)}_${props.tab.c}_${props.tab.v}`
  const saved = await callGo<string>('ExportDOCX', name, content.value)
  if (saved) $q.notify({ message: `${store.t('Saved to')} ${saved}`, type: 'positive' })
}

function applyNoteQuery(raw: string) {
  if (isNotepad.value) return
  const q = raw.trim()
  if (!q) return
  filter.value = q
  showIndex.value = true
}

watch(content, schedulePreview)
watch(() => [props.tab.title, props.tab.b, props.tab.c, props.tab.v], load)
watch(() => props.tab.query, (q) => applyNoteQuery(q || ''))
const stopSync = onGoEvent('notes-sync', async () => {
  if (content.value === loaded.value) await load()
  if (!isNotepad.value) await loadIndex()
  await refreshDrive()
})
onMounted(async () => {
  applyNoteQuery(props.tab.query || '')
  await load()
  if (!isNotepad.value) {
    await loadIndex()
    await refreshDrive()
  }
})
onUnmounted(stopSync)
</script>

<style scoped>
.bm-notes {
  min-height: 0;
  gap: 8px;
}
.bm-note-pane {
  min-height: 0;
}
.bm-note-read {
  min-height: 0;
}
.bm-note-index {
  position: absolute;
  z-index: 2;
  top: 0;
  bottom: 0;
  left: 0;
  width: min(320px, 80%);
  padding: 8px;
  background: var(--bm-panel, #fff);
  border-right: 1px solid rgba(128, 128, 128, 0.35);
  box-shadow: 4px 0 16px rgba(0, 0, 0, 0.12);
}
.bm-note-editor {
  flex: 1 1 0;
  width: 100%;
  height: auto;
  min-height: 0;
  box-sizing: border-box;
  resize: none;
  overflow: auto;
  border: 1px solid rgba(128, 128, 128, 0.45);
  border-radius: 4px;
  padding: 12px 14px;
  font-family: inherit;
  font-size: 1.15rem;
  line-height: 1.6;
  background: transparent;
  color: inherit;
}
.bm-note-editor:focus {
  outline: 2px solid var(--q-primary);
  outline-offset: -1px;
}
.bm-note-editor::placeholder {
  color: #9ca3af;
}
</style>
