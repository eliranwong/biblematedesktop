<template>
  <div class="column full-height no-wrap">
    <div class="row items-center q-gutter-xs q-pa-xs" style="border-bottom: 1px solid rgba(128,128,128,0.2)">
      <div class="text-subtitle2">{{ store.t(tab.title === 'Promises' ? 'Promises' : 'Parallels') }}</div>
      <q-btn-toggle
        v-model="view"
        dense
        no-caps
        toggle-color="primary"
        :options="[
          { label: store.t('Topics'), value: 'topics' },
          { label: store.t('Outline'), value: 'outline' },
        ]"
      />
      <q-input v-model="query" dense outlined class="col" :placeholder="store.t(tab.title === 'Promises' ? 'Search for bible promises' : 'Search for parallel passages')" @keyup.enter="applyQuery" @keyup.up="restoreLast">
        <template #append>
          <q-btn flat dense round size="sm" icon="history" :title="store.t('Restore last entry')" @click="restoreLast" />
        </template>
      </q-input>
      <q-btn color="primary" dense icon="search" :loading="searching" @click="applyQuery" />
      <q-btn flat dense no-caps icon="table_chart" label="XLSX" :disable="!visible.length" @click="exportAs('xlsx')" />
      <q-btn flat dense no-caps icon="description" label="DOCX" :disable="!visible.length" @click="exportAs('docx')" />
      <q-btn flat dense no-caps icon="download" label="TXT" :disable="!visible.length" @click="exportAs('txt')" />
    </div>
    <q-scroll-area v-if="view === 'outline'" class="col q-pa-sm">
      <q-expansion-item
        v-for="ch in outline"
        :key="ch.id"
        expand-separator
        icon="auto_stories"
        header-class="text-weight-bold text-secondary"
        :label="ch.title"
        @show="loadOutline(ch)"
      >
        <div class="bm-study-html q-pa-sm" v-html="ch.html || ''" />
      </q-expansion-item>
      <div v-if="!outline.length" class="text-grey text-center q-pa-lg">{{ store.t('No outline for this collection.') }}</div>
    </q-scroll-area>
    <q-splitter v-else v-model="split" class="col" style="min-height: 0">
      <template #before>
        <div v-if="meaningHits" class="text-caption text-secondary q-px-sm q-pt-xs">{{ store.t('Similar articles') }}</div>
        <q-virtual-scroll class="fit" :items="filteredTopics" :virtual-scroll-item-size="42" v-slot="{ item }">
          <q-item clickable dense :active="item.key === activeKey" active-class="bg-primary text-white" @click="openTopic(item)">
            <q-item-section>
              <q-item-label>{{ item.topic }}</q-item-label>
              <q-item-label caption :class="item.key === activeKey ? 'text-white' : ''">{{ item.key }}</q-item-label>
            </q-item-section>
          </q-item>
        </q-virtual-scroll>
      </template>
      <template #after>
        <div class="column full-height no-wrap">
          <div class="row items-center q-px-sm q-pt-sm q-gutter-sm">
            <div class="text-h6 col ellipsis">{{ topicTitle || store.t('Select an entry to view details.') }}</div>
            <q-input v-if="verses.length" v-model="filter" dense outlined class="col-4" :placeholder="store.t('Filter verses')" />
          </div>
          <div v-if="verses.length" class="q-px-sm text-caption text-grey">{{ visible.length }} {{ store.t('verses') }}</div>
          <q-scroll-area class="col q-pa-sm">
            <q-card v-for="v in visible" :key="`${v.b}-${v.c}-${v.v}`" flat bordered class="q-mb-sm">
              <q-card-section class="q-py-xs">
                <div class="row items-center">
                  <q-chip clickable dense color="primary" text-color="white" icon="menu_book">
                    {{ v.ref }}
                    <q-menu>
                      <q-list dense style="min-width: 160px">
                        <q-item clickable v-close-popup @click="store.openInArea1(v.bible || store.currentBible, v.b, v.c, v.v)">
                          <q-item-section>{{ store.t('Open in Bible') }}</q-item-section>
                        </q-item>
                        <q-item clickable v-close-popup @click="openHere(v, false)">
                          <q-item-section>{{ store.t('Open here') }}</q-item-section>
                        </q-item>
                        <q-item clickable v-close-popup @click="store.openBibleInNextTab(v.bible || store.currentBible, v.b, v.c, v.v)">
                          <q-item-section>{{ store.t('Open in next tab') }}</q-item-section>
                        </q-item>
                        <q-item clickable v-close-popup @click="openHere(v, true)">
                          <q-item-section>{{ store.t('Open in new tab') }}</q-item-section>
                        </q-item>
                      </q-list>
                    </q-menu>
                  </q-chip>
                  <q-space />
                  <q-btn flat dense round size="sm" icon="close" @click="removeVerse(v)" />
                </div>
                <div class="q-mt-xs bm-study-html" v-html="v.content" />
              </q-card-section>
            </q-card>
            <div v-if="!loading && !verses.length" class="text-grey text-center q-pa-lg">{{ store.t('Select an entry to view details.') }}</div>
            <div v-else-if="!loading && !visible.length" class="text-grey text-center q-pa-lg">{{ store.t('No verses match this filter.') }}</div>
          </q-scroll-area>
        </div>
      </template>
    </q-splitter>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { useQuasar } from 'quasar'
import { callGo } from '../../bridge/wails'
import { TabItem, useAppStore } from '../../stores/appStore'

interface Topic { tool: number; number: number; topic: string; key: string }
interface Verse { ref: string; content: string; bible: string; b: number; c: number; v: number }

const props = defineProps<{ tab: TabItem }>()
const store = useAppStore()
const $q = useQuasar()
const query = ref(props.tab.query || '')
const lastQuery = ref('')
const topics = ref<Topic[]>([])
const meaningHits = ref<Topic[] | null>(null)
const searching = ref(false)
const activeKey = ref('')
const topicTitle = ref('')
const verses = ref<Verse[]>([])
const filter = ref('')
const loading = ref(false)
const split = ref(34)
const view = ref(props.tab.query ? 'topics' : 'outline')
interface OutlineChapter { id: number; title: string; html?: string }
const outline = ref<OutlineChapter[]>([])

const table = computed(() => (props.tab.title === 'Promises' ? 'PROMISES' : 'PARALLEL'))
function titleMatches(q: string) {
  const needle = q.trim().toLowerCase()
  if (!needle || /^\d+\.\d+$/.test(needle)) return topics.value
  return topics.value.filter((t) => t.topic.toLowerCase().includes(needle) || t.key.includes(needle))
}

const filteredTopics = computed(() => meaningHits.value || titleMatches(query.value))
const visible = computed(() => {
  const q = filter.value.trim().toLowerCase()
  if (!q) return verses.value
  return verses.value.filter((v) => v.ref.toLowerCase().includes(q) || plain(v.content).toLowerCase().includes(q))
})

async function loadTopics() {
  topics.value = (await callGo<Topic[]>('ListCollectionTopics', table.value, '')) || []
  const wanted = (props.tab.query || '').trim()
  const match = topics.value.find((t) => t.key === wanted) || filteredTopics.value[0]
  if (match) await openTopic(match)
}

async function openTopic(item: Topic) {
  activeKey.value = item.key
  loading.value = true
  filter.value = ''
  try {
    const res = await callGo<{ topic: string; verses: Verse[] }>('GetCollectionVerses', table.value, item.key, store.currentBible)
    topicTitle.value = res?.topic || item.topic
    verses.value = res?.verses || []
  } finally {
    loading.value = false
  }
}

function restoreLast() {
  if (!query.value.trim() && lastQuery.value) query.value = lastQuery.value
}

function plainTopic(raw: string) {
  return raw.replace(/<[^>]+>/g, ' ').replace(/\s+/g, ' ').trim()
}

async function applyQuery() {
  const typed = query.value.trim()
  if (typed) lastQuery.value = typed
  meaningHits.value = null
  if (!typed) return
  view.value = 'topics'
  const exact = topics.value.find((t) => t.key === typed)
  if (exact) {
    await openTopic(exact)
    return
  }
  const local = titleMatches(typed)
  if (local.length) {
    if (local.length === 1) await openTopic(local[0])
    return
  }
  searching.value = true
  try {
    const list = (await callGo<{ tool: number; number: number; topic: string }[]>('GetCollectionList', table.value, typed)) || []
    const hits: Topic[] = list.map((e) => ({
      tool: e.tool,
      number: e.number,
      topic: plainTopic(e.topic || ''),
      key: `${e.tool}.${e.number}`,
    }))
    if (!hits.length) {
      $q.notify({ message: store.t('No matching articles. Meaning search uses the local paraphrase-multilingual model.'), type: 'warning' })
      return
    }
    meaningHits.value = hits
    await openTopic(hits[0])
  } finally {
    searching.value = false
  }
}

function removeVerse(target: Verse) {
  verses.value = verses.value.filter((v) => !(v.b === target.b && v.c === target.c && v.v === target.v))
}

function openHere(v: Verse, newTab: boolean) {
  const bible = v.bible || store.currentBible
  store.openInArea2('Bible', { bible, b: v.b, c: v.c, v: v.v, label: `${bible} ${store.bookName(v.b)} ${v.c}` }, newTab || props.tab.id.includes('__'))
}

function plain(html: string) {
  const tmp = document.createElement('div')
  tmp.innerHTML = html
  return tmp.innerText
}

async function exportAs(fmt: 'txt' | 'docx' | 'xlsx') {
  const rows = visible.value
  if (!rows.length) return
  const name = `${props.tab.title}_${(activeKey.value || 'topic').replace(/[^\w\-]+/g, '_')}`
  if (fmt === 'xlsx') {
    const saved = await callGo<string>('ExportXLSX', name, ['Reference', 'Bible', 'Text'], rows.map((v) => [v.ref, v.bible, plain(v.content)]), topicTitle.value || props.tab.title)
    if (saved) $q.notify({ message: `${store.t('Saved to')} ${saved}`, type: 'positive' })
    return
  }
  const body = `# ${topicTitle.value}\n\n` + rows.map((v) => `${v.ref}\n${plain(v.content)}`).join('\n\n')
  const saved = await callGo<string>(fmt === 'docx' ? 'ExportDOCX' : 'ExportTXT', name, body)
  if (saved) $q.notify({ message: `${store.t('Saved to')} ${saved}`, type: 'positive' })
}

function outlineKind() {
  return props.tab.title === 'Parallels' ? 'parallels' : 'promises'
}

async function loadOutlineList() {
  const rows = (await callGo<OutlineChapter[]>('GetOutlineChapters', outlineKind())) || []
  outline.value = rows.map((ch) => ({ id: ch.id, title: ch.title, html: '' }))
}

async function loadOutline(ch: OutlineChapter) {
  if (ch.html) return
  ch.html = (await callGo<string>('GetOutlineChapter', outlineKind(), ch.id)) || ''
}

watch(query, (val) => {
  if (meaningHits.value && val.trim() !== lastQuery.value) meaningHits.value = null
})
watch(() => [props.tab.title, props.tab.query], () => {
  meaningHits.value = null
  query.value = props.tab.query || ''
  if (props.tab.query) view.value = 'topics'
  void loadTopics()
  void loadOutlineList()
})
watch(() => store.currentBible, () => {
  const current = topics.value.find((t) => t.key === activeKey.value)
  if (current) void openTopic(current)
})
watch(() => store.settings.dark_mode, () => {
  for (const ch of outline.value) ch.html = ''
})
onMounted(() => {
  void loadTopics()
  void loadOutlineList()
})
</script>
