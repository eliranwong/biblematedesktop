<template>
  <div class="column full-height no-wrap">
    <div class="row items-center q-gutter-xs q-pa-xs" style="border-bottom: 1px solid rgba(128,128,128,0.2)">
      <q-btn flat dense round icon="chevron_left" size="sm" :title="store.t('Prev Chapter')" @click="shiftChapter(-1)" />
      <q-select
        :model-value="tab.b"
        :options="bookOptions"
        emit-value
        map-options
        dense
        outlined
        options-dense
        style="min-width: 120px"
        @update:model-value="goBook"
      />
      <q-select
        :model-value="tab.c"
        :options="chapterOptions"
        dense
        outlined
        options-dense
        style="width: 76px"
        @update:model-value="goChapter"
      />
      <q-btn flat dense round icon="chevron_right" size="sm" :title="store.t('Next Chapter')" @click="shiftChapter(1)" />
      <q-select
        v-model="selectedBibles"
        :options="bibleOptions"
        multiple
        use-chips
        dense
        outlined
        options-dense
        style="min-width: 220px; max-width: 480px"
        @update:model-value="onBibles"
      />
      <q-toggle v-model="verseByVerse" dense :label="store.t('Verse-by-Verse')" @update:model-value="onMode" />
      <q-toggle v-if="verseByVerse" v-model="showDiff" dense :label="store.t('Diff')" @update:model-value="persist" />
      <q-space />
      <q-btn flat dense no-caps icon="download" :label="store.t('Export Verses')" @click="exportAs('txt')" />
      <q-btn flat dense no-caps icon="description" label="DOCX" @click="exportAs('docx')" />
      <q-btn flat dense no-caps icon="table_chart" :label="store.t('Export Table')" @click="exportAs('xlsx')" />
    </div>

    <q-scroll-area class="col">
      <div ref="compareRoot">
      <div v-if="!selectedBibles.length" class="text-grey text-center q-pa-xl">{{ store.t('Choose at least one translation.') }}</div>

      <div v-else-if="verseByVerse" class="q-pa-sm bm-compare-wrap">
        <div v-if="showDiff" class="text-caption text-grey q-mb-xs">
          {{ store.t('Highlight Differences') }}: {{ selectedBibles[0] }}
        </div>
        <table class="bm-compare">
          <thead>
            <tr>
              <th class="num">#</th>
              <th v-for="b in selectedBibles" :key="b" class="version">{{ b }}</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="vNum in verseNumbers" :key="vNum" class="verse-row">
              <td class="num" :data-verse="vNum" @click="openVerse(vNum)">{{ vNum }}</td>
              <td v-for="(b, idx) in selectedBibles" :key="b" class="version bm-chapter" v-html="cellHtml(b, idx, vNum)" />
            </tr>
          </tbody>
        </table>
      </div>

      <div v-else class="row no-wrap q-pa-sm q-gutter-sm">
        <div v-for="b in selectedBibles" :key="b" class="bm-compare-col">
          <div class="text-subtitle2 q-mb-sm">{{ b }}</div>
          <div class="bm-study-html bm-chapter" v-html="chapterHtml[b] || ''" />
        </div>
      </div>

      <div v-if="selectedBibles.length" class="row justify-center q-gutter-sm q-pt-lg bm-chapter-end">
        <q-btn outline no-caps icon="chevron_left" :label="store.t('Prev Chapter')" @click="shiftChapter(-1)" />
        <q-btn outline no-caps icon-right="chevron_right" :label="store.t('Next Chapter')" @click="shiftChapter(1)" />
      </div>
      </div>
    </q-scroll-area>
  </div>
</template>

<script setup lang="ts">
import { computed, nextTick, onMounted, ref, watch } from 'vue'
import { useQuasar } from 'quasar'
import { callGo } from '../../bridge/wails'
import { TabItem, useAppStore } from '../../stores/appStore'
import { chapterComparisonBibles, originalBibleOrder } from '../../utils/bibleOptions'
import { wordDiff } from '../../utils/wordDiff'

const props = defineProps<{ tab: TabItem }>()
const store = useAppStore()
const $q = useQuasar()

const bibleOptions = computed(() => (store.resources.bibles || []).filter((b) => !originalBibleOrder.includes(b)))

function usable(list: string[]) {
  const allowed = new Set(bibleOptions.value)
  return list.filter((b, i) => allowed.has(b) && list.indexOf(b) === i)
}

function versionsFromQuery(raw: string) {
  if (!raw || raw.includes(':::') || /\d/.test(raw)) return []
  return usable(raw.split(','))
}

const selectedBibles = ref<string[]>(
  versionsFromQuery(props.tab.query || '').length
    ? versionsFromQuery(props.tab.query || '')
    : chapterComparisonBibles({
        bibles: store.resources.bibles || [],
        mode: store.settings.chapter_comparison_mode,
        custom: store.settings.chapter_comparison_bibles || [],
        active: props.tab.bible,
        primary: store.settings.primary_bible,
        secondary: store.settings.secondary_bible,
      })
)
const verseByVerse = ref(!!store.settings.compare_chapter_verse_by_verse)
const showDiff = ref(!!store.settings.compare_chapter_diff)
const verseMap = ref<Record<string, Record<number, string>>>({})
const chapterHtml = ref<Record<string, string>>({})
const compareRoot = ref<HTMLElement | null>(null)

const verseNumbers = computed(() => {
  const set = new Set<number>()
  for (const b of selectedBibles.value) {
    for (const key of Object.keys(verseMap.value[b] || {})) set.add(Number(key))
  }
  return [...set].sort((a, b) => a - b)
})

function plain(html: string) {
  return (html || '').replace(/<[^>]+>/g, ' ').replace(/\s+/g, ' ').trim()
}

function highlightWrap(vNum: number, body: string) {
  const color = (store.settings.verse_highlights || {})[`${props.tab.b}.${props.tab.c}.${vNum}`]
  const item = color ? store.highlightPalette?.[color] : null
  if (!item) return body
  const style = store.settings.dark_mode ? item.dark : item.light
  if (!style) return body
  return `<span style="${style} border-radius: 4px; padding: 1px 3px;">${body}</span>`
}

function cellHtml(bible: string, idx: number, vNum: number) {
  const raw = verseMap.value[bible]?.[vNum] || ''
  if (!raw) return ''
  if (showDiff.value && idx > 0) {
    const base = verseMap.value[selectedBibles.value[0]]?.[vNum] || ''
    return highlightWrap(vNum, wordDiff(base, raw, (word) => `<span class="bm-diff">${word}</span>`))
  }
  return highlightWrap(vNum, raw)
}

function persist() {
  if (store.settings.chapter_comparison_mode === 'custom') {
    store.settings.chapter_comparison_bibles = [...selectedBibles.value]
  }
  store.settings.compare_chapter_verse_by_verse = verseByVerse.value
  store.settings.compare_chapter_diff = showDiff.value
  store.saveSettings()
}

async function load() {
  if (!selectedBibles.value.length) {
    verseMap.value = {}
    chapterHtml.value = {}
    return
  }
  if (!verseByVerse.value) {
    const out: Record<string, string> = {}
    await Promise.all(
      selectedBibles.value.map(async (b) => {
        out[b] = (await callGo<string>('GetBibleChapterHTML', b, props.tab.b, props.tab.c)) || ''
      })
    )
    chapterHtml.value = out
    scrollToOpenVerse()
    return
  }
  const out: Record<string, Record<number, string>> = {}
  await Promise.all(
    selectedBibles.value.map(async (b) => {
      const rows = (await callGo<{ v: number; text: string }[]>('GetBibleChapterVerses', b, props.tab.b, props.tab.c)) || []
      const m: Record<number, string> = {}
      for (const r of rows) m[r.v] = r.text
      out[b] = m
    })
  )
  verseMap.value = out
  scrollToOpenVerse()
}

function scrollToOpenVerse() {
  const v = Number(props.tab.v || 0)
  if (v < 1) return
  const id = `v${props.tab.b}.${props.tab.c}.${v}`
  void nextTick(() => {
    const el = compareRoot.value?.querySelector(`[data-verse="${v}"], [id="${id}"]`) as HTMLElement | null
    el?.scrollIntoView({ block: 'center' })
  })
}

function onBibles() {
  selectedBibles.value = usable(selectedBibles.value)
  persist()
  load()
}

function onMode() {
  persist()
  load()
}

const fallbackBooks = Array.from({ length: 66 }, (_, i) => i + 1)
const bookIds = ref<number[]>(fallbackBooks)
const chapterIds = ref<number[]>([])

const bookOptions = computed(() =>
  bookIds.value.map((id) => ({ label: store.bookName(id) || `Book ${id}`, value: id }))
)
const chapterOptions = computed(() => (chapterIds.value.length ? chapterIds.value : [1]))

async function loadOutline() {
  const lists = await Promise.all(
    selectedBibles.value.map((bible) => callGo<number[]>('GetBibleBookList', bible))
  )
  const ids = new Set<number>()
  for (const list of lists) {
    for (const id of list || []) ids.add(id)
  }
  bookIds.value = ids.size ? [...ids].sort((a, b) => a - b) : fallbackBooks
  await loadChapters()
}

async function loadChapters() {
  for (const bible of selectedBibles.value) {
    const chapters = (await callGo<number[]>('GetBibleChapterList', bible, props.tab.b)) || []
    if (chapters.length) {
      chapterIds.value = chapters
      return
    }
  }
  const count = Number(store.booksData.chapters[String(props.tab.b)] || 1)
  chapterIds.value = Array.from({ length: count }, (_, i) => i + 1)
}

function goTo(b: number, c: number) {
  if (b < 1 || c < 1) return
  props.tab.b = b
  props.tab.c = c
  props.tab.v = 1
  props.tab.label = `${store.t('Chapter Comparison')} ${store.bookName(b)} ${c}`
  store.followFromTool(b, c, 1)
  store.saveSettings()
}

function goBook(b: number) {
  goTo(Number(b), 1)
}

function goChapter(c: number) {
  goTo(props.tab.b, Number(c))
}

async function shiftChapter(delta: number) {
  const chapters = chapterOptions.value
  const idx = chapters.indexOf(props.tab.c)
  if (delta > 0 && idx >= 0 && idx < chapters.length - 1) {
    goTo(props.tab.b, chapters[idx + 1])
    return
  }
  if (delta < 0 && idx > 0) {
    goTo(props.tab.b, chapters[idx - 1])
    return
  }
  const books = bookIds.value.length ? bookIds.value : fallbackBooks
  const bi = books.indexOf(props.tab.b)
  if (delta > 0) {
    const next = bi >= 0 && bi < books.length - 1 ? books[bi + 1] : books[0]
    goTo(next, 1)
    return
  }
  const prev = bi > 0 ? books[bi - 1] : books[books.length - 1]
  let last = Number(store.booksData.chapters[String(prev)] || 1)
  for (const bible of selectedBibles.value) {
    const list = (await callGo<number[]>('GetBibleChapterList', bible, prev)) || []
    if (list.length) {
      last = list[list.length - 1]
      break
    }
  }
  goTo(prev, last)
}

function openVerse(v: number) {
  store.openInArea1(store.currentBible, props.tab.b, props.tab.c, v)
}

function exportRows() {
  if (verseByVerse.value) {
    const headers = ['Verse', ...selectedBibles.value]
    const rows = verseNumbers.value.map((v) => [
      String(v),
      ...selectedBibles.value.map((b) => plain(verseMap.value[b]?.[v] || '')),
    ])
    return { headers, rows, body: rows.map((r) => r.join('\t')).join('\n') }
  }
  const headers = ['Bible', 'Chapter']
  const rows = selectedBibles.value.map((b) => [b, plain(chapterHtml.value[b] || '')])
  const body = selectedBibles.value.map((b) => `${b}\n${plain(chapterHtml.value[b] || '')}`).join('\n\n')
  return { headers, rows, body }
}

async function exportAs(fmt: 'txt' | 'docx' | 'xlsx') {
  const name = `Compare_${store.bookName(props.tab.b)}_${props.tab.c}`
  const { headers, rows, body } = exportRows()
  const saved =
    fmt === 'xlsx'
      ? await callGo<string>('ExportXLSX', name, headers, rows, 'Compare')
      : await callGo<string>(fmt === 'docx' ? 'ExportDOCX' : 'ExportTXT', name, body)
  if (saved) $q.notify({ message: `${store.t('Saved to')} ${saved}`, type: 'positive' })
}

watch(
  () => [props.tab.b, props.tab.c, store.settings.dark_mode, store.settings.verse_highlights],
  load,
  { deep: true },
)
watch(() => props.tab.v, () => scrollToOpenVerse())
watch(() => selectedBibles.value.join(','), () => {
  void loadOutline()
})
watch(() => props.tab.b, () => {
  void loadChapters()
})
onMounted(() => {
  void loadOutline()
  void load()
})
</script>

<style scoped>
.bm-compare-wrap {
  overflow: auto;
}
.bm-compare {
  border-collapse: separate;
  border-spacing: 0;
  table-layout: fixed;
  width: 100%;
  min-width: 100%;
}
.bm-compare th,
.bm-compare td {
  border: 1px solid rgba(128, 128, 128, 0.35);
  padding: 8px 10px;
  vertical-align: top;
  text-align: left;
  overflow-wrap: anywhere;
}
.bm-compare th {
  position: sticky;
  top: 0;
  background: #fafafa;
  z-index: 2;
  font-weight: 600;
}
.bm-compare .version {
  min-width: 240px;
  width: 240px;
}
.bm-compare .num {
  width: 48px;
  min-width: 48px;
  max-width: 48px;
  text-align: center;
  font-weight: 600;
  position: sticky;
  left: 0;
  background: #fafafa;
  cursor: pointer;
  z-index: 1;
}
.bm-compare th.num {
  z-index: 3;
}
.bm-compare tbody tr.verse-row:hover td.version {
  background: rgba(25, 118, 210, 0.06);
}
:global(.body--dark) .bm-compare th,
:global(.body--dark) .bm-compare .num {
  background: #1d1d1d;
}
:global(.body--dark) .bm-compare tbody tr.verse-row:hover td.version {
  background: rgba(255, 255, 255, 0.04);
}
.bm-compare :deep(.bm-diff) {
  background-color: rgba(245, 158, 11, 0.35);
  border-radius: 3px;
  padding: 0 2px;
}
.bm-compare-col {
  min-width: 320px;
  flex: 1 0 320px;
}
</style>
