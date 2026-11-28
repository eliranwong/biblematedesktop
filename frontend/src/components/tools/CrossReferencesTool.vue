<template>
  <div class="column full-height no-wrap">
    <div class="row items-center q-gutter-xs q-pa-xs" style="border-bottom: 1px solid rgba(128,128,128,0.2)">
      <q-input
        v-model="query"
        dense
        outlined
        class="col"
        :placeholder="store.t('Enter bible verse reference(s) here...')"
        @keyup.enter="isTreasury ? runTreasury() : runQuery()"
        @keyup.up="restoreLast"
      >
        <template #append>
          <q-btn flat dense round size="sm" icon="history" :title="store.t('Restore last entry')" @click="restoreLast" />
        </template>
      </q-input>
      <q-btn color="primary" dense icon="search" :title="store.t('Search')" :loading="loading" @click="isTreasury ? runTreasury() : runQuery()" />
    </div>

    <div v-if="isTreasury && tskeHtml" class="row items-center q-px-sm q-py-xs q-gutter-xs">
      <div class="text-subtitle2">{{ store.t('Treasury of Scripture Knowledge') }}</div>
      <q-space />
      <q-btn v-if="cited.length" flat dense no-caps icon="open_in_new" :label="`${store.t('Open References in Verses')} (${cited.length})`" @click="openCited" />
      <q-btn flat dense no-caps icon="download" :label="store.t('Export Treasury')" @click="exportTreasury('txt')" />
      <q-btn flat dense no-caps icon="description" label="DOCX" @click="exportTreasury('docx')" />
    </div>

    <div v-if="!isTreasury && verses.length" class="row items-center q-px-sm q-py-xs q-gutter-xs">
      <q-btn flat dense no-caps icon="bar_chart" :label="showChart ? store.t('Hide distribution') : store.t('Distribution Analysis')" @click="showChart = !showChart" />
      <span class="text-caption text-secondary">{{ store.t('OT') }} {{ otCount }} · {{ store.t('NT') }} {{ ntCount }} · {{ citedVerses.length }}</span>
      <q-btn v-if="bookFilter" flat dense no-caps icon="filter_alt_off" :label="store.t('Reset Filter')" @click="clearChartFilter" />
      <q-space />
      <q-btn flat dense no-caps icon="download" :label="store.t('Export Cross-References')" @click="exportAs('txt')" />
      <q-btn flat dense no-caps icon="description" label="DOCX" @click="exportAs('docx')" />
      <q-btn flat dense no-caps icon="table_chart" :label="store.t('Export Table')" @click="exportAs('xlsx')" />
    </div>

    <div v-if="!isTreasury && showChart && chartBars.length" class="q-px-md q-pb-sm" style="max-height: 220px; overflow: auto">
      <div
        v-for="bar in chartBars"
        :key="bar.key"
        class="row items-center no-wrap q-mb-xs cursor-pointer bm-xref-bar"
        @click="clickBar(bar)"
      >
        <div class="text-caption text-right q-pr-sm" style="width: 72px">{{ bar.label }}</div>
        <div class="col bm-xref-track">
          <div class="bm-xref-fill" :style="{ width: bar.pct + '%' }" />
        </div>
        <div class="text-caption q-pl-sm" style="width: 36px">{{ bar.count }}</div>
      </div>
    </div>

    <q-input
      v-if="!isTreasury && verses.length"
      v-model="filterText"
      dense
      outlined
      class="q-ma-xs"
      :placeholder="`${store.t('Type to filter')} ${visible.length} ${store.t('results')}...`"
      clearable
    />

    <q-scroll-area class="col">
      <div v-if="isTreasury" class="q-pa-md bm-study-html">
        <div v-if="tskeHtml" v-html="tskeHtml" />
        <div v-else class="text-grey">{{ store.t('No TSKE entry for this verse.') }}</div>
      </div>
      <div v-else class="q-pa-sm q-gutter-sm">
        <div v-if="loading" class="text-center q-pa-lg"><q-spinner color="primary" size="32px" /></div>
        <q-card v-for="(v, idx) in visible" :key="v.b + ':' + v.c + ':' + v.v + ':' + idx" flat bordered :class="{ 'bm-xref-source': v.source }">
          <q-card-section class="q-py-sm">
            <div class="row items-center">
              <q-chip dense clickable color="primary" text-color="white" icon="menu_book">
                {{ v.ref }}
                <q-menu>
                  <q-list dense style="min-width: 180px">
                    <q-item clickable v-close-popup @click="store.openInArea1(v.bible || store.currentBible, v.b, v.c, v.v)">
                      <q-item-section>{{ store.t('Open in Bible') }}</q-item-section>
                    </q-item>
                    <q-item clickable v-close-popup @click="openBibleHere(v, false)">
                      <q-item-section>{{ store.t('Open here') }}</q-item-section>
                    </q-item>
                    <q-item clickable v-close-popup @click="store.openBibleInNextTab(v.bible || store.currentBible, v.b, v.c, v.v)">
                      <q-item-section>{{ store.t('Open in next tab') }}</q-item-section>
                    </q-item>
                    <q-item clickable v-close-popup @click="openBibleHere(v, true)">
                      <q-item-section>{{ store.t('Open in new tab') }}</q-item-section>
                    </q-item>
                  </q-list>
                </q-menu>
              </q-chip>
              <q-chip v-if="v.source" dense outline color="secondary" class="q-ml-sm">{{ store.t('This verse') }}</q-chip>
              <q-space />
              <q-btn flat dense round size="sm" icon="close" @click="removeVerse(v)" />
            </div>
            <div class="q-mt-xs bm-study-html" v-html="v.content" />
          </q-card-section>
        </q-card>
        <div v-if="!loading && verses.length === 0" class="text-grey text-center q-pa-lg">
          {{ store.t('No cross-references for this passage. Try another reference.') }}
        </div>
        <div v-else-if="!loading && visible.length === 0" class="text-grey text-center q-pa-lg">{{ store.t('No verses in this filter.') }}</div>
      </div>
    </q-scroll-area>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { useQuasar } from 'quasar'
import { callGo } from '../../bridge/wails'
import { TabItem, useAppStore } from '../../stores/appStore'

interface XrefVerse {
  ref: string
  content: string
  bible: string
  b: number
  c: number
  v: number
  source?: boolean
}

const props = defineProps<{ tab: TabItem; compact?: boolean }>()
const store = useAppStore()
const $q = useQuasar()
const isTreasury = computed(() => props.tab.title === 'Treasury')
const tskeHtml = ref('')
const verses = ref<XrefVerse[]>([])
const query = ref('')
const lastQuery = ref('')
const filterText = ref('')
const loading = ref(false)
const showChart = ref(!props.compact)
const bookFilter = ref<number | null>(null)
const chapterFilter = ref<number | null>(null)

const visible = computed(() => {
  const q = (filterText.value || '').trim().toLowerCase()
  return verses.value.filter((v) => {
    if (bookFilter.value != null && v.b !== bookFilter.value) return false
    if (chapterFilter.value != null && v.c !== chapterFilter.value) return false
    if (!q) return true
    const plain = v.content.replace(/<[^>]+>/g, ' ').toLowerCase()
    return v.ref.toLowerCase().includes(q) || plain.includes(q)
  })
})

const cited = computed(() => {
  const seen = new Set<string>()
  const refs: string[] = []
  const re = /emitEvent\('(cr|bcv)',\s*\[(\d+)\s*,\s*(\d+)\s*,\s*(\d+)|(?:^|[^\w])(cr|bcv)\((\d+)\s*,\s*(\d+)\s*,\s*(\d+)/g
  let match: RegExpExecArray | null
  while ((match = re.exec(tskeHtml.value || ''))) {
    const kind = match[1] || match[5]
    let book = Number(match[2] || match[6])
    const chapter = Number(match[3] || match[7])
    const verse = Number(match[4] || match[8])
    if (kind === 'cr') book = Number(store.crBooks[String(book)] || book)
    const name = store.bookName(book)
    if (book < 1 || chapter < 1 || verse < 1 || !name || name.startsWith('Book ')) continue
    const key = `${book}.${chapter}.${verse}`
    if (seen.has(key)) continue
    seen.add(key)
    refs.push(`${store.bookName(book, true)} ${chapter}:${verse}`)
  }
  return refs
})

const citedVerses = computed(() => visible.value.filter((v) => !v.source))
const otCount = computed(() => citedVerses.value.filter((v) => v.b < 40).length)
const ntCount = computed(() => citedVerses.value.filter((v) => v.b >= 40).length)

const chartBars = computed(() => {
  const rows = citedVerses.value
  const books = new Set(rows.map((v) => v.b))
  let pairs: { key: string; label: string; count: number; book?: number; chapter?: number }[] = []
  if (books.size === 1 && rows.length > 0) {
    const b = rows[0].b
    const counts = new Map<number, number>()
    for (const v of rows) counts.set(v.c, (counts.get(v.c) || 0) + 1)
    pairs = [...counts.entries()]
      .sort((a, b2) => a[0] - b2[0])
      .map(([c, count]) => ({
        key: `c${c}`,
        label: `${store.bookName(b)} ${c}`,
        count,
        book: b,
        chapter: c,
      }))
  } else {
    const counts = new Map<number, number>()
    for (const v of rows) counts.set(v.b, (counts.get(v.b) || 0) + 1)
    pairs = [...counts.entries()]
      .sort((a, b2) => a[0] - b2[0])
      .map(([b, count]) => ({
        key: `b${b}`,
        label: store.bookName(b),
        count,
        book: b,
      }))
  }
  const max = Math.max(1, ...pairs.map((p) => p.count))
  return pairs.map((p) => ({ ...p, pct: Math.round((p.count / max) * 100) }))
})

function referenceForTab() {
  return `${store.bookName(props.tab.b)} ${props.tab.c}:${props.tab.v}`
}

async function load(q: string) {
  loading.value = true
  try {
    const res = await callGo<{ verses: XrefVerse[]; query?: string }>('GetXrefs', store.currentBible, props.tab.b, props.tab.c, props.tab.v, q)
    verses.value = res?.verses || []
    lastQuery.value = q
    bookFilter.value = null
    chapterFilter.value = null
    filterText.value = ''
  } finally {
    loading.value = false
  }
}

async function runQuery() {
  const q = query.value.trim()
  if (!q) return
  await load(q)
}

function restoreLast() {
  if (!query.value.trim() && lastQuery.value) query.value = lastQuery.value
}

function clearChartFilter() {
  bookFilter.value = null
  chapterFilter.value = null
}

function clickBar(bar: { book?: number; chapter?: number }) {
  if (bar.chapter != null) {
    if (chapterFilter.value === bar.chapter) clearChartFilter()
    else {
      bookFilter.value = bar.book ?? null
      chapterFilter.value = bar.chapter
    }
    return
  }
  if (bookFilter.value === bar.book && chapterFilter.value == null) clearChartFilter()
  else {
    bookFilter.value = bar.book ?? null
    chapterFilter.value = null
  }
}

function removeVerse(target: XrefVerse) {
  verses.value = verses.value.filter((v) => !(v.b === target.b && v.c === target.c && v.v === target.v && v.ref === target.ref))
}

function openBibleHere(v: XrefVerse, newTab: boolean) {
  const bible = v.bible || store.currentBible
  store.openInArea2('Bible', {
    bible,
    b: v.b,
    c: v.c,
    v: v.v,
    label: `${bible} ${store.bookName(v.b)} ${v.c}`,
  }, newTab || props.tab.id.includes('__'))
}

function plain(html: string) {
  const tmp = document.createElement('div')
  tmp.innerHTML = html
  return tmp.innerText
}

async function exportAs(fmt: 'txt' | 'docx' | 'xlsx') {
  const rows = visible.value
  if (!rows.length) return
  const name = `CrossReferences_${(query.value || 'verses').replace(/[^\w\-]+/g, '_')}`
  if (fmt === 'xlsx') {
    const saved = await callGo<string>(
      'ExportXLSX',
      name,
      ['Reference', 'Bible', 'Text'],
      rows.map((v) => [v.ref, v.bible, plain(v.content)]),
      'Cross References'
    )
    if (saved) $q.notify({ message: `${store.t('Saved to')} ${saved}`, type: 'positive' })
    return
  }
  const body = rows.map((v) => `${v.ref}\n${plain(v.content)}`).join('\n\n')
  const saved = await callGo<string>(fmt === 'docx' ? 'ExportDOCX' : 'ExportTXT', name, body)
  if (saved) $q.notify({ message: `${store.t('Saved to')} ${saved}`, type: 'positive' })
}

async function runTreasury() {
  const q = query.value.trim() || referenceForTab()
  loading.value = true
  try {
    tskeHtml.value = (await callGo<string>('GetTreasury', q)) || ''
    lastQuery.value = q
  } finally {
    loading.value = false
  }
}

function openCited() {
  if (!cited.value.length) return
  store.openInArea2('Verses', { query: cited.value.join('; '), label: store.t('Treasury verses') }, true)
}

async function exportTreasury(fmt: 'txt' | 'docx') {
  const tmp = document.createElement('div')
  tmp.innerHTML = tskeHtml.value
  const name = `Treasury_${(query.value || 'verse').replace(/[^\w\-]+/g, '_')}`
  const saved = await callGo<string>(fmt === 'docx' ? 'ExportDOCX' : 'ExportTXT', name, tmp.innerText)
  if (saved) $q.notify({ message: `${store.t('Saved to')} ${saved}`, type: 'positive' })
}

async function refreshFromTab() {
  query.value = props.tab.query?.trim() || referenceForTab()
  if (isTreasury.value) {
    await runTreasury()
    return
  }
  await load(query.value)
}

watch(() => [props.tab.title, props.tab.b, props.tab.c, props.tab.v, store.currentBible], refreshFromTab)
onMounted(refreshFromTab)
</script>
