<template>
  <div class="column full-height no-wrap">
    <div class="row items-center q-gutter-xs q-pa-xs" style="border-bottom: 1px solid rgba(128,128,128,0.2)">
      <div class="text-subtitle2 q-px-xs">{{ tab.title }}</div>
      <q-input v-if="tab.title === 'Chronology'" v-model="filter" dense outlined placeholder="Filter events..." @keyup.enter="load" />
      <q-select v-if="tab.title === 'Books'" v-model="selectedBook" :options="store.resources.books" dense outlined style="min-width: 200px" @update:model-value="loadBookChapters" />
      <q-select v-if="tab.title === 'Books' && bookChapters.length" v-model="selectedChapter" :options="bookChapters" dense outlined style="min-width: 180px" @update:model-value="loadBookContent" />
      <q-select v-if="tab.title === 'Audio'" v-model="selectedAudio" :options="store.resources.audio" dense outlined style="min-width: 120px" @update:model-value="load" />
      <q-select v-if="tab.title === 'Podcast'" v-model="selectedPodcast" :options="store.resources.podcasts" dense outlined style="min-width: 160px" @update:model-value="load" />
      <q-space />
      <q-badge v-if="['Indexes', 'Summary', 'Analysis', 'Audio'].includes(tab.title)" color="primary">{{ store.bookName(tab.b) }} {{ tab.c }}:{{ tab.v }}</q-badge>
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
          <img :src="`/timelines/${pair[1]}`" style="max-width: 100%; height: auto;" />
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

      <!-- Audio / Podcast -->
      <div v-else-if="tab.title === 'Audio' || tab.title === 'Podcast'" class="q-gutter-sm">
        <q-card v-for="(src, idx) in mediaFiles" :key="idx" flat bordered>
          <q-card-section class="row items-center q-py-xs">
            <div class="col text-caption">{{ src.split('/').pop() }}</div>
            <audio controls :src="src" style="height: 36px" />
          </q-card-section>
        </q-card>
        <div v-if="mediaFiles.length === 0" class="text-grey">No audio files found for this selection.</div>
      </div>
    </q-scroll-area>
  </div>
</template>

<script setup lang="ts">
import { onMounted, ref, watch } from 'vue'
import { marked } from 'marked'
import { callGo } from '../../bridge/wails'
import { TabItem, useAppStore } from '../../stores/appStore'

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
const selectedAudio = ref(store.resources.audio[0] || '')
const selectedPodcast = ref(store.resources.podcasts[0] || '')
const mediaFiles = ref<string[]>([])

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
      mediaFiles.value = (await callGo<string[]>('GetAudioFiles', selectedAudio.value, props.tab.b, props.tab.c)) || []
      break
    case 'Podcast':
      mediaFiles.value = (await callGo<string[]>('GetPodcastFiles', selectedPodcast.value)) || []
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
