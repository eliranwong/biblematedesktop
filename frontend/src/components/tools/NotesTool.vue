<template>
  <div class="column full-height no-wrap q-pa-sm q-gutter-sm">
    <div class="row items-center q-gutter-xs">
      <q-badge v-if="!isNotepad" color="primary">{{ store.bookName(tab.b) }} {{ tab.c }}:{{ tab.v }}</q-badge>
      <div class="text-subtitle2">{{ isNotepad ? 'Notepad (~/biblemate/notes/notepad.md)' : 'Verse Note (Local Markdown)' }}</div>
      <q-space />
      <q-btn color="primary" dense icon="save" :label="store.t('Save')" @click="save" />
      <q-btn flat dense icon="download" @click="exportDocx" title="Export DOCX" />
    </div>

    <q-splitter v-model="split" class="col" style="min-height: 0">
      <template #before>
        <q-input
          v-model="content"
          type="textarea"
          outlined
          class="full-height q-pr-xs"
          input-style="height: 100%; font-family: monospace;"
          placeholder="Write Markdown notes here..."
        />
      </template>
      <template #after>
        <q-scroll-area class="full-height q-pl-sm bordered rounded-borders q-pa-sm">
          <div v-html="rendered" />
        </q-scroll-area>
      </template>
    </q-splitter>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { useQuasar } from 'quasar'
import { marked } from 'marked'
import { callGo } from '../../bridge/wails'
import { TabItem, useAppStore } from '../../stores/appStore'

const props = defineProps<{ tab: TabItem }>()
const store = useAppStore()
const $q = useQuasar()
const isNotepad = computed(() => props.tab.title === 'Notepad')
const content = ref('')
const split = ref(50)

const rendered = computed(() => marked.parse(content.value || '') as string)

async function load() {
  if (isNotepad.value) {
    content.value = await callGo<string>('GetNotepad')
  } else {
    content.value = await callGo<string>('GetNote', props.tab.b, props.tab.c, props.tab.v)
  }
}

async function save() {
  if (isNotepad.value) {
    await callGo('SaveNotepad', content.value)
  } else {
    await callGo('SaveNote', props.tab.b, props.tab.c, props.tab.v, content.value)
  }
  $q.notify({ message: store.t('Saved!'), type: 'positive', timeout: 1200 })
}

async function exportDocx() {
  const name = isNotepad.value ? 'Notepad' : `Note_${store.bookName(props.tab.b)}_${props.tab.c}_${props.tab.v}`
  const saved = await callGo<string>('ExportDOCX', name, content.value)
  if (saved) $q.notify({ message: `Saved to ${saved}`, type: 'positive' })
}

watch(() => [props.tab.title, props.tab.b, props.tab.c, props.tab.v], load)
onMounted(load)
</script>
