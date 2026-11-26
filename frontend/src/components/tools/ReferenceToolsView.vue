<template>
  <div class="column full-height no-wrap">
    <div class="row items-center q-gutter-xs q-pa-xs" style="border-bottom: 1px solid rgba(128,128,128,0.2)">
      <div class="text-subtitle2 q-px-xs">{{ tab.title }}</div>
      <q-input v-if="tab.title === 'Chronology'" v-model="filter" dense outlined placeholder="Filter events..." @keyup.enter="load" />
      <q-select v-if="tab.title === 'Books'" v-model="selectedBook" :options="store.resources.books" dense outlined style="min-width: 200px" @update:model-value="loadBookChapters" />
      <q-select v-if="tab.title === 'Books' && bookChapters.length" v-model="selectedChapter" :options="bookChapters" dense outlined style="min-width: 180px" @update:model-value="loadBookContent" />
      <q-select v-if="tab.title === 'Audio'" v-model="selectedAudio" :options="audioVersions" dense outlined style="min-width: 120px" @update:model-value="load" />
      <q-space />
      <q-badge v-if="['Indexes', 'Summary', 'Analysis', 'Audio', 'Podcast'].includes(tab.title)" color="primary">
        {{ store.bookName(tab.b) }} {{ tab.c }}:{{ tab.v }}
      </q-badge>
    </div>

    <!-- Audio / Podcast Player Bar -->
    <div v-if="(tab.title === 'Audio' || tab.title === 'Podcast') && tracks.length > 0" class="row items-center q-gutter-sm q-px-md q-py-sm" style="border-bottom: 1px solid rgba(128,128,128,0.2)">
      <div class="text-subtitle2 text-secondary" style="min-width: 120px">
        {{ currentTrackIndex >= 0 ? tracks[currentTrackIndex]?.label : `${store.bookName(tab.b)} ${tab.c}` }}
      </div>
      <audio ref="audioPlayerEl" controls class="col" :src="currentTrackURL" @ended="onTrackEnded" />
      <q-toggle v-model="loopMedia" dense :label="store.t('Loop')" />
    </div>

    <q-scroll-area class="col q-pa-md">
      <!-- Chronology -->
      <q-markup-table v-if="tab.title === 'Chronology'" dense flat bordered>
        <thead>
          <tr><th>Year</th><th>Event</th><th>Reference</th></tr>
        </thead>
        <tbody>
          <tr v-for="(ev, idx) in chronology" :key="idx">
            <td class="text-weight-bold">{{ ev.year }}</td>
            <td>{{ ev.event }}</td>
            <td><ref @click="openRef(ev.reference)">{{ ev.reference }}</ref></td>
          </tr>
        </tbody>
      </q-markup-table>

      <!-- Timelines -->
      <div v-else-if="tab.title === 'Timelines'" class="q-gutter-md">
        <q-card v-for="(pair, key) in timelines" :key="key" flat bordered>
          <q-card-section class="text-subtitle2">{{ pair[0] }}</q-card-section>
          <img :src="`${store.mediaBaseURL}/timelines/${pair[1]}`" style="max-width: 100%; height: auto;" />
        </q-card>
      </div>

      <!-- Reading Plan -->
      <div v-else-if="tab.title === 'ReadingPlan'" class="q-gutter-xs">
        <q-list dense bordered separator>
          <q-item v-for="(passages, day) in readingPlan" :key="day">
            <q-item-section avatar>
              <q-checkbox
                :model-value="(store.settings.reading_plan_completed || []).includes(Number(day))"
                @update:model-value="toggleDay(Number(day))"
              />
            </q-item-section>
            <q-item-section>
              <q-item-label>Day {{ day }}</q-item-label>
              <q-item-label caption>
                <ref @click="openRef(passages[0])">{{ passages[0] }}</ref>
              </q-item-label>
            </q-item-section>
          </q-item>
        </q-list>
      </div>

      <!-- Books -->
      <div v-else-if="tab.title === 'Books'" v-html="htmlContent" />

      <!-- Indexes -->
      <div v-else-if="tab.title === 'Indexes'" class="q-gutter-md">
        <q-card v-for="(val, key) in indexes" :key="key" flat bordered>
          <q-card-section class="q-py-xs text-weight-bold bg-primary text-white">{{ key }}</q-card-section>
          <q-card-section v-html="val" />
        </q-card>
      </div>

      <!-- Summary / Analysis -->
      <div v-else-if="tab.title === 'Summary' || tab.title === 'Analysis'" v-html="htmlContent" />

      <!-- Audio / Podcast Track List -->
      <div v-else-if="tab.title === 'Audio' || tab.title === 'Podcast'">
        <q-list v-if="tracks.length > 0" bordered separator>
          <q-item
            v-for="(trk, idx) in tracks"
            :key="idx"
            clickable
            :active="currentTrackIndex === idx"
            active-class="bg-primary text-white"
            @click="toggleTrack(idx)"
          >
            <q-item-section avatar>
              <q-btn flat round dense :icon="currentTrackIndex === idx && isPlaying ? 'volume_up' : 'volume_off'" />
            </q-item-section>
            <q-item-section>
              <div v-if="trk.text" v-html="`<vid>${trk.verse}</vid> ${trk.text}`" />
              <div v-else>{{ trk.label }}</div>
            </q-item-section>
          </q-item>
        </q-list>
        <div v-else class="text-grey text-center q-pa-lg">No audio files found for this book/chapter.</div>
      </div>
    </q-scroll-area>
  </div>
</template>

<script setup lang="ts">
import { computed, nextTick, onMounted, ref, watch } from 'vue'
import { marked } from 'marked'
import { callGo } from '../../bridge/wails'
import { TabItem, useAppStore } from '../../stores/appStore'

interface AudioTrack {
  verse: number
  label: string
  text?: string
  url: string
}

const props = defineProps<{ tab: TabItem }>()
const store = useAppStore()
const filter = ref('')
const chronology = ref<any[]>([])
const timelines = ref<Record<string, string[]>>({})
const readingPlan = ref<Record<string, string[]>>({})
const selectedBook = ref(store.resources.books[0] || '')
const bookChapters = ref<string[]>([])
const selectedChapter = ref('')
const htmlContent = ref('')
const indexes = ref<Record<string, string>>({})

const audioVersions = computed(() => {
  const list = [...(store.resources.audio || [])]
  if (!list.includes('BHS5')) list.push('BHS5')
  if (!list.includes('OGNT')) list.push('OGNT')
  return list.sort()
})
const selectedAudio = ref(store.resources.audio[0] || 'NET')
const tracks = ref<AudioTrack[]>([])
const currentTrackIndex = ref(-1)
const isPlaying = ref(false)
const loopMedia = ref(true)
const audioPlayerEl = ref<HTMLAudioElement | null>(null)

const currentTrackURL = computed(() =>
  currentTrackIndex.value >= 0 && currentTrackIndex.value < tracks.value.length
    ? tracks.value[currentTrackIndex.value].url
    : ''
)

async function playTrack(idx: number) {
  if (idx < 0 || idx >= tracks.value.length) return
  currentTrackIndex.value = idx
  isPlaying.value = true
  await nextTick()
  if (audioPlayerEl.value) {
    audioPlayerEl.value.load()
    try {
      await audioPlayerEl.value.play()
    } catch {
      // autoplay blocked or aborted
    }
  }
}

function toggleTrack(idx: number) {
  if (currentTrackIndex.value === idx && isPlaying.value) {
    audioPlayerEl.value?.pause()
    isPlaying.value = false
  } else {
    playTrack(idx)
  }
}

function onTrackEnded() {
  const nextIdx = currentTrackIndex.value + 1
  if (nextIdx < tracks.value.length) {
    playTrack(nextIdx)
  } else if (loopMedia.value && tracks.value.length > 0) {
    playTrack(0)
  } else {
    isPlaying.value = false
  }
}

async function loadBookChapters() {
  if (!selectedBook.value) return
  bookChapters.value = (await callGo<string[]>('GetBookChapters', selectedBook.value)) || []
  if (bookChapters.value.length > 0) {
    selectedChapter.value = bookChapters.value[0]
    await loadBookContent()
  }
}

async function loadBookContent() {
  if (!selectedBook.value || !selectedChapter.value) return
  htmlContent.value = await callGo<string>('GetBookContent', selectedBook.value, selectedChapter.value)
}

async function load() {
  switch (props.tab.title) {
    case 'Chronology':
      chronology.value = (await callGo<any[]>('GetChronology', filter.value)) || []
      break
    case 'Timelines':
      timelines.value = (await callGo<Record<string, string[]>>('GetTimelines')) || {}
      break
    case 'ReadingPlan':
      readingPlan.value = (await callGo<Record<string, string[]>>('GetReadingPlan')) || {}
      break
    case 'Books':
      await loadBookChapters()
      break
    case 'Indexes':
      indexes.value = (await callGo<Record<string, string>>('GetIndexes', props.tab.b, props.tab.c, props.tab.v)) || {}
      break
    case 'Summary': {
      const md = await callGo<string>('GetChapterSummary', props.tab.b, props.tab.c)
      htmlContent.value = marked.parse(md || 'No summary available.') as string
      break
    }
    case 'Analysis': {
      const parts = (await callGo<string[]>('GetBookAnalysis', props.tab.b)) || []
      htmlContent.value = parts.join('<hr>') || 'No book analysis available.'
      break
    }
    case 'Audio':
      tracks.value = (await callGo<AudioTrack[]>('GetAudioFiles', selectedAudio.value, props.tab.b, props.tab.c)) || []
      currentTrackIndex.value = tracks.value.length > 0 ? Math.min(Math.max(0, props.tab.v - 1), tracks.value.length - 1) : -1
      isPlaying.value = false
      break
    case 'Podcast':
      tracks.value = (await callGo<AudioTrack[]>('GetPodcastFilesByBook', props.tab.b)) || []
      currentTrackIndex.value = tracks.value.length > 0 ? Math.min(Math.max(0, props.tab.c - 1), tracks.value.length - 1) : -1
      isPlaying.value = false
      break
  }
}

function toggleDay(day: number) {
  const list: number[] = store.settings.reading_plan_completed || []
  if (list.includes(day)) {
    store.settings.reading_plan_completed = list.filter((d) => d !== day)
  } else {
    store.settings.reading_plan_completed = [...list, day]
  }
  store.saveSettings()
}

function openRef(refText: string) {
  store.openInArea2('Verses', { query: refText, label: refText })
}

watch(() => [props.tab.title, props.tab.b, props.tab.c, props.tab.v], load)
onMounted(load)
</script>
