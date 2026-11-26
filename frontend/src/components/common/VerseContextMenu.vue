<template>
  <q-dialog v-model="open">
    <q-card style="min-width: 320px">
      <q-card-section class="row items-center q-pb-xs">
        <div class="text-subtitle1 text-weight-bold">{{ store.bookName(b) }} {{ c }}:{{ v }}</div>
        <q-space />
        <q-btn icon="close" flat round dense v-close-popup />
      </q-card-section>

      <q-list dense separator>
        <q-item clickable v-close-popup @click="openTool('Commentary')">
          <q-item-section avatar><q-icon name="comment" /></q-item-section>
          <q-item-section>{{ store.t('Commentary') }}</q-item-section>
        </q-item>
        <q-item clickable v-close-popup @click="openTool('Morphology')">
          <q-item-section avatar><q-icon name="translate" /></q-item-section>
          <q-item-section>{{ store.t('Morphology') }}</q-item-section>
        </q-item>
        <q-item clickable v-close-popup @click="openTool('Xrefs')">
          <q-item-section avatar><q-icon name="link" /></q-item-section>
          <q-item-section>{{ store.t('Cross References') }}</q-item-section>
        </q-item>
        <q-item clickable v-close-popup @click="openTool('Treasury')">
          <q-item-section avatar><q-icon name="library_books" /></q-item-section>
          <q-item-section>TSKE</q-item-section>
        </q-item>
        <q-item clickable v-close-popup @click="openTool('CompareChapter')">
          <q-item-section avatar><q-icon name="compare" /></q-item-section>
          <q-item-section>{{ store.t('Compare') }}</q-item-section>
        </q-item>
        <q-item clickable v-close-popup @click="openTool('Notes')">
          <q-item-section avatar><q-icon name="edit_note" /></q-item-section>
          <q-item-section>{{ store.t('Notes') }}</q-item-section>
        </q-item>
        <q-item clickable v-close-popup @click="askAI">
          <q-item-section avatar><q-icon name="smart_toy" color="secondary" /></q-item-section>
          <q-item-section>Ask BibleMate AI</q-item-section>
        </q-item>
        <q-item clickable v-close-popup @click="bookmark">
          <q-item-section avatar><q-icon name="bookmark_add" /></q-item-section>
          <q-item-section>{{ store.t('Bookmark') }}</q-item-section>
        </q-item>
      </q-list>

      <q-separator />
      <q-card-section class="row items-center justify-around q-py-sm">
        <q-btn
          v-for="(item, colorKey) in store.highlightPalette"
          :key="colorKey"
          round
          size="sm"
          :style="{ backgroundColor: item.swatch }"
          :title="item.label"
          @click="highlight(String(colorKey))"
        />
        <q-btn flat dense round icon="format_color_reset" size="sm" @click="highlight('')" title="Clear Highlight" />
      </q-card-section>
    </q-card>
  </q-dialog>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { useQuasar } from 'quasar'
import { useAppStore } from '../../stores/appStore'

const store = useAppStore()
const $q = useQuasar()
const open = ref(false)
const b = ref(1)
const c = ref(1)
const v = ref(1)

const emit = defineEmits<{ (e: 'highlighted'): void }>()

function show(book: number, chap: number, verse: number) {
  b.value = book
  c.value = chap
  v.value = verse
  open.value = true
}

function openTool(tool: string) {
  store.openInArea2(tool, { b: b.value, c: c.value, v: v.value })
}

function askAI() {
  const refStr = `${store.bookName(b.value)} ${c.value}:${v.value}`
  store.openInArea2('Chat', { b: b.value, c: c.value, v: v.value, query: `Explain ${refStr} in detail.` })
}

function bookmark() {
  store.addBookmark(b.value, c.value, v.value)
  $q.notify({ message: 'Bookmarked!', type: 'positive', timeout: 1200 })
}

function highlight(color: string) {
  store.setVerseHighlight(b.value, c.value, v.value, color)
  open.value = false
  emit('highlighted')
}

defineExpose({ show })
</script>
