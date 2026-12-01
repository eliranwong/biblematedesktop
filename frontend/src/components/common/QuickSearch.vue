<template>
  <q-input
    ref="field"
    v-model="text"
    dense
    dark
    standout
    :placeholder="store.t('Quick search')"
    class="col q-mx-sm bm-quick-search"
    @keyup.enter="run"
    @focus="menu = suggestions.length > 0"
    @blur="menu = false"
  >
    <template #append>
      <q-btn flat dense round icon="search" size="sm" @mousedown.prevent @click="run" />
    </template>
    <q-menu v-model="menu" no-focus no-refocus fit anchor="bottom left" self="top left">
      <q-list dense style="min-width: 260px">
        <q-item v-for="item in suggestions" :key="item" clickable @mousedown.prevent @click="pick(item)">
          <q-item-section>{{ item }}</q-item-section>
        </q-item>
      </q-list>
    </q-menu>
  </q-input>
</template>

<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { callGo } from '../../bridge/wails'
import { useAppStore } from '../../stores/appStore'

const store = useAppStore()
const text = ref('')
const menu = ref(false)
const field = ref<{ $el?: HTMLElement; focus?: () => void } | null>(null)
const searchTitle = computed(() => {
  const mac = /Mac|iPhone|iPad/.test(navigator.platform || navigator.userAgent)
  return `${store.t('Quick search')} (${mac ? '⌘F' : 'Ctrl+F'})`
})

function applyTitle() {
  field.value?.$el?.setAttribute('title', searchTitle.value)
}

onMounted(applyTitle)
watch(searchTitle, applyTitle)

function focus() {
  const input = field.value?.$el?.querySelector('input')
  if (input instanceof HTMLInputElement) {
    input.focus()
    input.select()
    return
  }
  field.value?.focus?.()
}

defineExpose({ focus })

const toolTitles: Record<string, string> = {
  analysis: 'Analysis',
  summary: 'Summary',
  comparechapter: 'CompareChapter',
  multitool: 'MultiTool',
  notes: 'Notes',
  notepad: 'Notepad',
  parousia: 'Parousia',
  parousia_zh: 'Parousia',
  chat: 'Agents',
  partner: 'Agents',
  agent: 'Agents',
  agents: 'Agents',
  studio: 'Agents',
  workspace: 'Agents',
  morphology: 'Morphology',
  indexes: 'Indexes',
  chapterindexes: 'ChapterIndex',
  bookindexes: 'BookIndex',
  podcast: 'Podcast',
  audio: 'Audio',
  verses: 'Verses',
  treasury: 'Treasury',
  commentary: 'Commentary',
  books: 'Books',
  chronology: 'Chronology',
  reading: 'ReadingPlan',
  timelines: 'Timelines',
  xrefs: 'Xrefs',
  promises: 'Promises',
  promises_: 'Promises',
  parallels: 'Parallels',
  parallels_: 'Parallels',
  topics: 'Topics',
  characters: 'Characters',
  locations: 'Locations',
  names: 'Names',
  dictionaries: 'Dictionaries',
  encyclopedias: 'Encyclopedias',
  lexicons: 'Lexicons',
  maps: 'Maps',
  relationships: 'Relationships',
}

const catalog = computed(() => {
  const books: string[] = []
  const seen = new Set<string>()
  const add = (name: string) => {
    const trimmed = name.trim()
    const key = trimmed.toLowerCase()
    if (!trimmed || trimmed.startsWith('Book ') || seen.has(key)) return
    seen.add(key)
    books.push(trimmed)
  }
  for (const names of Object.values(store.booksData.abbrev || {})) {
    for (const pair of Object.values(names || {})) {
      for (const name of pair || []) add(name)
    }
  }
  if (!books.length) {
    for (let i = 1; i <= 132; i++) {
      add(store.bookName(i))
      add(store.bookName(i, true))
    }
  }
  return [
    ...(store.resources.bibles || []),
    ...books,
    ...Object.keys(toolTitles).map((name) => `${name}:::`),
  ]
})

const suggestions = computed(() => {
  const q = text.value.trim().toLowerCase()
  if (q.length < 1) return []
  const seen = new Set<string>()
  const out: string[] = []
  for (const item of catalog.value) {
    const key = item.toLowerCase()
    if (!key.startsWith(q) || seen.has(key)) continue
    seen.add(key)
    out.push(item)
    if (out.length >= 8) break
  }
  return out
})

watch(suggestions, (items) => {
  menu.value = items.length > 0 && text.value.trim().length > 0
})

function bookNumber(name: string) {
  const key = name.trim().toLowerCase()
  for (const names of Object.values(store.booksData.abbrev || {})) {
    for (const [id, pair] of Object.entries(names || {})) {
      if ((pair || []).some((item) => item.trim().toLowerCase() === key)) return Number(id)
    }
  }
  for (let i = 1; i <= 132; i++) {
    if (store.bookName(i).toLowerCase() === key || store.bookName(i, true).toLowerCase() === key) return i
  }
  return 0
}

async function findRefs(query: string) {
  return (await callGo<{ b: number; c: number; v: number }[]>('FindReferences', query)) || []
}

function canonicalBible(token: string) {
  const want = token.trim().toLowerCase()
  return (store.resources.bibles || []).find((code) => code.toLowerCase() === want) || ''
}

async function run() {
  const raw = text.value.trim()
  if (!raw) return
  menu.value = false
  const typedBible = canonicalBible(raw)
  if (typedBible) {
    const here = store.currentBCV
    store.openInArea1(typedBible, here.b, here.c, here.v)
    text.value = ''
    return
  }
  const colon = raw.indexOf(':::')
  if (colon > 0) {
    const head = raw.slice(0, colon).trim()
    const rest = raw.slice(colon + 3).trim()
    const key = head.toLowerCase()
    if (key === 'bible') {
      let version = store.settings.secondary_bible || 'KJV'
      let passage = rest
      const nested = rest.indexOf(':::')
      const nestedBible = nested > 0 ? canonicalBible(rest.slice(0, nested)) : ''
      if (nestedBible) {
        version = nestedBible
        passage = rest.slice(nested + 3).trim()
      }
      const refs = await findRefs(passage)
      const ref = refs[0] || store.currentBCV
      store.openInArea2('Bible', {
        bible: version,
        b: ref.b,
        c: ref.c,
        v: ref.v,
        label: `${version} ${store.bookName(ref.b)} ${ref.c}`,
      }, true)
      text.value = ''
      return
    }
    const tool = toolTitles[key]
    if (tool) {
      const outline = key === 'promises_' || key === 'parallels_'
      const refs = outline || key === 'parousia_zh' ? [] : await findRefs(rest)
      const query = outline ? '' : key === 'parousia_zh' ? 'zh' : rest
      const outlineLabel = key === 'promises_' ? 'Bible Promises' : 'Bible Parallels'
      store.openInArea2(tool, {
        query,
        ...(refs[0] ? refs[0] : {}),
        label: outline ? store.t(outlineLabel) : rest && key !== 'parousia_zh' ? `${head}: ${rest.slice(0, 28)}` : store.t(tool),
      }, true)
      text.value = ''
      return
    }
    const headBible = canonicalBible(head)
    if (headBible) {
      const refs = await findRefs(rest)
      if (refs.length === 1) {
        store.openInArea1(headBible, refs[0].b, refs[0].c, refs[0].v)
        text.value = ''
        return
      }
    }
  }
  const refs = await findRefs(raw)
  if (refs.length === 1) {
    store.openInArea1(store.currentBible, refs[0].b, refs[0].c, refs[0].v)
  } else {
    store.openInArea2('Verses', { query: raw, label: `${store.t('Search')}: ${raw.slice(0, 32)}` }, true)
  }
  text.value = ''
}

function pick(item: string) {
  if (item.endsWith(':::')) {
    text.value = item
    menu.value = false
    return
  }
  const book = bookNumber(item)
  if (book) {
    store.openInArea1(store.currentBible, book, 1, 1)
    text.value = ''
    menu.value = false
    return
  }
  text.value = item
  void run()
}
</script>
