<template>
  <div class="column full-height no-wrap">
    <div class="row items-center q-gutter-xs q-pa-xs" style="border-bottom: 1px solid rgba(128,128,128,0.2)">
      <q-select
        v-model="selectedBibles"
        :options="store.resources.bibles"
        multiple
        use-chips
        dense
        outlined
        options-dense
        style="min-width: 220px; max-width: 480px"
        @update:model-value="load"
      />
      <q-badge color="primary">{{ store.bookName(tab.b) }} {{ tab.c }}</q-badge>
      <q-toggle v-model="verseByVerse" dense label="Verse-by-Verse" />
    </div>

    <q-scroll-area class="col q-pa-md">
      <div v-if="verseByVerse" class="q-gutter-md">
        <q-card v-for="vNum in maxVerses" :key="vNum" flat bordered>
          <q-card-section class="q-py-xs">
            <div class="text-caption text-weight-bold text-secondary q-mb-xs">{{ store.bookName(tab.b) }} {{ tab.c }}:{{ vNum }}</div>
            <div v-for="b in selectedBibles" :key="b" class="q-mb-xs">
              <q-badge outline color="primary" class="q-mr-xs">{{ b }}</q-badge>
              <span v-html="verseMap[b]?.[vNum] || ''" />
            </div>
          </q-card-section>
        </q-card>
      </div>
      <div v-else class="row q-col-gutter-md">
        <div v-for="b in selectedBibles" :key="b" :class="`col-${Math.max(3, Math.floor(12 / Math.max(1, selectedBibles.length)))}`">
          <q-card flat bordered class="full-height">
            <q-card-section class="q-py-xs bg-primary text-white text-weight-bold">{{ b }}</q-card-section>
            <q-card-section>
              <div v-for="(txt, vNum) in verseMap[b]" :key="vNum" class="q-mb-xs">
                <vid>{{ vNum }}</vid> <span v-html="txt" />
              </div>
            </q-card-section>
          </q-card>
        </div>
      </div>
    </q-scroll-area>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { callGo } from '../../bridge/wails'
import { TabItem, useAppStore } from '../../stores/appStore'

const props = defineProps<{ tab: TabItem }>()
const store = useAppStore()
const selectedBibles = ref<string[]>([store.settings.primary_bible || 'NET', store.settings.secondary_bible || 'KJV'])
const verseByVerse = ref(true)
const verseMap = ref<Record<string, Record<number, string>>>({})

const maxVerses = computed(() => {
  let max = 0
  for (const b of Object.keys(verseMap.value)) {
    const keys = Object.keys(verseMap.value[b] || {}).map(Number)
    if (keys.length) max = Math.max(max, ...keys)
  }
  return max
})

async function load() {
  const out: Record<string, Record<number, string>> = {}
  await Promise.all(
    selectedBibles.value.map(async (b) => {
      const rows = (await callGo<any[]>('GetBibleChapterVerses', b, props.tab.b, props.tab.c)) || []
      const m: Record<number, string> = {}
      for (const r of rows) m[r.v] = r.text
      out[b] = m
    })
  )
  verseMap.value = out
}

watch(() => [props.tab.b, props.tab.c], load)
onMounted(load)
</script>
