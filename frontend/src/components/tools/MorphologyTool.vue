<template>
  <div class="column full-height no-wrap">
    <div class="row items-center q-gutter-xs q-pa-xs" style="border-bottom: 1px solid rgba(128,128,128,0.2)">
      <q-badge color="primary">{{ store.bookName(tab.b) }} {{ tab.c }}:{{ tab.v }}</q-badge>
      <div class="text-caption text-grey">{{ words.length }} words</div>
      <q-space />
      <q-btn flat dense round icon="table_view" size="sm" @click="exportExcel" title="Export XLSX" />
    </div>
    <q-scroll-area class="col q-pa-sm">
      <q-markup-table dense flat bordered wrap-cells>
        <thead>
          <tr>
            <th>Word</th>
            <th>Lexeme</th>
            <th>Translit</th>
            <th>Strong's</th>
            <th>Morphology</th>
            <th>Gloss</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="w in words" :key="w.word_id">
            <td>
              <span :class="w.b < 40 ? 'text-amber-4' : 'text-light-blue-4'" :style="{ fontFamily: w.b < 40 ? 'Ezra SIL' : 'KoineGreek', fontSize: '1.2em' }">
                {{ w.word }}
              </span>
            </td>
            <td>{{ w.lexeme }}</td>
            <td class="text-italic">{{ w.transliteration }}</td>
            <td>
              <ref @click="store.openInArea2('Lexicons', { query: w.lexical_entry.split(',')[0] })">
                {{ w.lexical_entry }}
              </ref>
            </td>
            <td class="text-caption text-green-5">{{ w.morphology }}</td>
            <td>{{ w.gloss || w.interlinear }}</td>
          </tr>
        </tbody>
      </q-markup-table>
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
const words = ref<any[]>([])

async function load() {
  words.value = (await callGo<any[]>('GetMorphology', props.tab.b, props.tab.c, props.tab.v)) || []
}

async function exportExcel() {
  const headers = ['WordID', 'Word', 'Lexeme', 'Transliteration', 'LexicalEntry', 'Morphology', 'Gloss']
  const rows = words.value.map((w) => [String(w.word_id), w.word, w.lexeme, w.transliteration, w.lexical_entry, w.morphology, w.gloss || w.interlinear])
  const saved = await callGo<string>('ExportXLSX', `Morphology_${store.bookName(props.tab.b)}_${props.tab.c}_${props.tab.v}`, headers, rows, 'Morphology')
  if (saved) $q.notify({ message: `Saved to ${saved}`, type: 'positive' })
}

watch(() => [props.tab.b, props.tab.c, props.tab.v], load)
onMounted(load)
</script>
