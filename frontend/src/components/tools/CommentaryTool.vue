<template>
  <div class="column full-height no-wrap">
    <div class="row items-center q-gutter-xs q-pa-xs" style="border-bottom: 1px solid rgba(128,128,128,0.2)">
      <q-select
        v-model="selectedComm"
        :options="store.resources.commentaries"
        dense
        outlined
        options-dense
        style="min-width: 120px"
        @update:model-value="load"
      />
      <q-badge color="primary" class="q-pa-xs">{{ store.bookName(tab.b) }} {{ tab.c }}:{{ tab.v }}</q-badge>
      <q-toggle v-model="wholeChapter" dense label="Chapter" @update:model-value="load" />
      <q-space />
      <q-btn flat dense round icon="download" size="sm" @click="exportDocx" title="Export DOCX" />
    </div>
    <q-scroll-area class="col q-pa-md">
      <div v-if="html" :style="{ fontSize: (store.settings.font_size || 100) + '%' }" v-html="html" />
      <div v-else class="text-grey text-center q-pa-lg">No commentary found for this selection.</div>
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
const selectedComm = ref(store.settings.favorite_commentary || 'AIC')
const wholeChapter = ref(false)
const html = ref('')

async function load() {
  const v = wholeChapter.value ? 0 : props.tab.v
  html.value = await callGo<string>('GetCommentary', selectedComm.value, props.tab.b, props.tab.c, v)
}

async function exportDocx() {
  const tmp = document.createElement('div')
  tmp.innerHTML = html.value
  const saved = await callGo<string>('ExportDOCX', `${selectedComm.value}_${store.bookName(props.tab.b)}_${props.tab.c}`, tmp.innerText)
  if (saved) $q.notify({ message: `Saved to ${saved}`, type: 'positive' })
}

watch(() => [props.tab.b, props.tab.c, props.tab.v], load)
onMounted(load)
</script>
