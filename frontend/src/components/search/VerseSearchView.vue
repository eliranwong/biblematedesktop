<template>
  <div class="column full-height no-wrap">
    <div class="row items-center q-gutter-xs q-pa-xs" style="border-bottom: 1px solid rgba(128,128,128,0.2)">
      <q-input
        v-model="query"
        dense
        outlined
        placeholder="Search verses, e.g. John 3:16 or love..."
        class="col"
        @keyup.enter="runSearch"
      />
      <q-select
        v-model="selectedBibles"
        :options="store.resources.bibles"
        multiple
        dense
        outlined
        options-dense
        style="min-width: 130px; max-width: 240px"
      />
      <q-select
        v-model="searchMode"
        :options="[
          { label: 'Literal', value: 1 },
          { label: 'Regex', value: 2 },
        ]"
        emit-value
        map-options
        dense
        outlined
        style="width: 100px"
      />
      <q-checkbox v-model="caseSensitive" dense label="Aa" />
      <q-btn color="primary" dense icon="search" @click="runSearch" :loading="loading" />
      <q-btn flat dense round icon="download" size="sm" @click="exportResults" title="Export XLSX" />
    </div>

    <div v-if="results.length" class="q-px-sm q-py-xs text-caption text-grey row items-center q-gutter-sm">
      <span>{{ results.length }} verses found</span>
      <span v-if="limitReached" class="text-warning">(Limit reached)</span>
    </div>

    <q-scroll-area class="col q-pa-sm">
      <div class="q-gutter-sm">
        <q-card v-for="(r, idx) in results" :key="idx" flat bordered>
          <q-card-section class="q-py-xs">
            <ref @click="store.openInArea1(r.bible || store.currentBible, r.b, r.c, r.v)">{{ r.ref }}</ref>
            <div class="q-mt-xs" v-html="r.content" />
          </q-card-section>
        </q-card>
      </div>
    </q-scroll-area>
  </div>
</template>

<script setup lang="ts">
import { onMounted, ref, watch } from 'vue'
import { useQuasar } from 'quasar'
import { callGo } from '../../bridge/wails'
import { TabItem, useAppStore } from '../../stores/appStore'

const props = defineProps<{ tab: TabItem }>()
const store = useAppStore()
const $q = useQuasar()

const query = ref(props.tab.query || '')
const selectedBibles = ref<string[]>([store.settings.primary_bible || 'NET'])
const searchMode = ref(1)
const caseSensitive = ref(false)
const loading = ref(false)
const results = ref<any[]>([])
const limitReached = ref(false)

async function runSearch() {
  if (!query.value.trim()) return
  loading.value = true
  try {
    const res = await callGo<any>('SearchBible', query.value, selectedBibles.value, [], searchMode.value, caseSensitive.value)
    results.value = res?.results || []
    limitReached.value = !!res?.limit_reached
  } finally {
    loading.value = false
  }
}

async function exportResults() {
  const headers = ['Reference', 'Bible', 'Content']
  const rows = results.value.map((r) => [r.ref, r.bible, r.content.replace(/<[^>]+>/g, '')])
  const saved = await callGo<string>('ExportXLSX', 'BibleSearch', headers, rows, 'Search')
  if (saved) $q.notify({ message: `Saved to ${saved}`, type: 'positive' })
}

watch(
  () => props.tab.query,
  (q) => {
    if (q) {
      query.value = q
      runSearch()
    }
  }
)
onMounted(() => {
  if (query.value) runSearch()
})
</script>
