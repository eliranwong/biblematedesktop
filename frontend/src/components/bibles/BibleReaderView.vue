<template>
  <div class="column full-height no-wrap">
    <BibleSelector
      :bible="tab.bible || 'NET'"
      :b="tab.b"
      :c="tab.c"
      :v="tab.v"
      @change="onNavigate"
      @verse="onVerseSelect"
    >
      <template #actions>
        <q-btn
          v-if="area === 1"
          flat
          dense
          round
          icon="vertical_split"
          size="sm"
          title="Open Parallel Bible in Area 2"
          @click="openParallelInArea2"
        />
        <q-btn flat dense round icon="download" size="sm" title="Export">
          <q-menu>
            <q-list dense>
              <q-item clickable v-close-popup @click="exportFile('txt')">
                <q-item-section>Export TXT</q-item-section>
              </q-item>
              <q-item clickable v-close-popup @click="exportFile('docx')">
                <q-item-section>Export DOCX</q-item-section>
              </q-item>
            </q-list>
          </q-menu>
        </q-btn>
      </template>
    </BibleSelector>

    <q-scroll-area class="col q-pa-md" :class="tab.id + '_scroll'">
      <div
        v-if="htmlContent"
        :class="tab.id + '_chapter'"
        :style="{ fontSize: (store.settings.font_size || 100) + '%' }"
        v-html="htmlContent"
      />
      <div v-else class="text-grey text-center q-pa-xl">
        {{ store.resources.data_available ? 'No content found for this chapter.' : 'Please place Bible data in ~/biblemate/data/ or configure a custom data folder in Settings.' }}
      </div>
    </q-scroll-area>
  </div>
</template>

<script setup lang="ts">
import { nextTick, onMounted, ref, watch } from 'vue'
import { useQuasar } from 'quasar'
import { callGo } from '../../bridge/wails'
import { TabItem, useAppStore } from '../../stores/appStore'
import { scrollToVerse } from '../../composables/useBibleEvents'
import { setupSyncScrollForActiveTabs } from '../../composables/useSyncScroll'
import BibleSelector from '../common/BibleSelector.vue'

const props = defineProps<{
  tab: TabItem
  area: 1 | 2
}>()

const store = useAppStore()
const $q = useQuasar()
const htmlContent = ref('')

async function loadChapter() {
  const bible = props.tab.bible || store.settings.primary_bible || 'NET'
  htmlContent.value = await callGo<string>('GetBibleChapterHTML', bible, props.tab.b, props.tab.c)
  await nextTick()
  if (props.tab.v > 1) {
    scrollToVerse(`v${props.tab.b}.${props.tab.c}.${props.tab.v}`)
  }
  setupSyncScrollForActiveTabs()
}

function onNavigate(p: { bible: string; b: number; c: number; v: number }) {
  if (props.area === 1) {
    store.openInArea1(p.bible, p.b, p.c, p.v)
  } else {
    store.openInArea2(props.tab.title, {
      bible: p.bible,
      b: p.b,
      c: p.c,
      v: p.v,
      label: `${p.bible} ${store.bookName(p.b)} ${p.c}`,
    })
  }
}

function onVerseSelect(v: number) {
  props.tab.v = v
  scrollToVerse(`v${props.tab.b}.${props.tab.c}.${v}`)
}

function openParallelInArea2() {
  const sec = store.settings.secondary_bible || 'KJV'
  store.openInArea2('Bible', {
    bible: sec,
    b: props.tab.b,
    c: props.tab.c,
    v: props.tab.v,
    label: `${sec} ${store.bookName(props.tab.b)} ${props.tab.c}`,
  }, true)
}

async function exportFile(ext: 'txt' | 'docx') {
  const tmp = document.createElement('div')
  tmp.innerHTML = htmlContent.value
  const plain = tmp.innerText
  const name = `${props.tab.bible || 'Bible'}_${store.bookName(props.tab.b)}_${props.tab.c}`
  const method = ext === 'docx' ? 'ExportDOCX' : 'ExportTXT'
  const saved = await callGo<string>(method, name, plain)
  if (saved) $q.notify({ message: `Saved to ${saved}`, type: 'positive' })
}

watch(() => [props.tab.bible, props.tab.b, props.tab.c, store.settings.verse_highlights, store.settings.dark_mode], loadChapter, { deep: true })
onMounted(loadChapter)

defineExpose({ reload: loadChapter })
</script>
