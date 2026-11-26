<template>
  <div class="row items-center q-gutter-xs no-wrap q-pa-xs bg-transparent" style="border-bottom: 1px solid rgba(128,128,128,0.2)">
    <q-btn flat dense round icon="chevron_left" size="sm" @click="prevChapter" :title="store.t('Previous Chapter')" />
    <q-select
      v-model="localBible"
      :options="store.resources.bibles"
      dense
      outlined
      options-dense
      style="min-width: 95px"
      @update:model-value="emitChange"
    />
    <q-select
      v-model="localBook"
      :options="bookOptions"
      option-value="value"
      option-label="label"
      emit-value
      map-options
      dense
      outlined
      options-dense
      style="min-width: 115px"
      @update:model-value="onBookChange"
    />
    <q-select
      v-model="localChapter"
      :options="chapterOptions"
      dense
      outlined
      options-dense
      style="min-width: 72px"
      @update:model-value="onChapterChange"
    />
    <q-select
      v-model="localVerse"
      :options="verseOptions"
      dense
      outlined
      options-dense
      style="min-width: 72px"
      @update:model-value="onVerseChange"
    />
    <q-btn flat dense round icon="chevron_right" size="sm" @click="nextChapter" :title="store.t('Next Chapter')" />
    <q-space />
    <slot name="actions" />
  </div>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useAppStore } from '../../stores/appStore'

const props = defineProps<{
  bible: string
  b: number
  c: number
  v: number
}>()

const emit = defineEmits<{
  (e: 'change', payload: { bible: string; b: number; c: number; v: number }): void
  (e: 'verse', v: number): void
}>()

const store = useAppStore()
const localBible = ref(props.bible)
const localBook = ref(props.b)
const localChapter = ref(props.c)
const localVerse = ref(props.v)

watch(
  () => [props.bible, props.b, props.c, props.v],
  ([nb, book, chap, verse]) => {
    localBible.value = String(nb)
    localBook.value = Number(book)
    localChapter.value = Number(chap)
    localVerse.value = Number(verse)
  }
)

const bookOptions = computed(() => {
  const out = []
  for (let i = 1; i <= 66; i++) {
    out.push({ value: i, label: store.bookName(i) })
  }
  return out
})

const chapterOptions = computed(() => {
  const count = store.booksData.chapters[String(localBook.value)] || 1
  return Array.from({ length: count }, (_, i) => i + 1)
})

const verseOptions = computed(() => {
  const count = store.booksData.verses[String(localBook.value)]?.[String(localChapter.value)] || 30
  return Array.from({ length: count }, (_, i) => i + 1)
})

function emitChange() {
  emit('change', {
    bible: localBible.value,
    b: localBook.value,
    c: localChapter.value,
    v: localVerse.value,
  })
}

function onBookChange() {
  localChapter.value = 1
  localVerse.value = 1
  emitChange()
}

function onChapterChange() {
  localVerse.value = 1
  emitChange()
}

function onVerseChange() {
  emit('verse', localVerse.value)
}

function prevChapter() {
  if (localChapter.value > 1) {
    localChapter.value--
    localVerse.value = 1
    emitChange()
  } else if (localBook.value > 1) {
    localBook.value--
    localChapter.value = store.booksData.chapters[String(localBook.value)] || 1
    localVerse.value = 1
    emitChange()
  }
}

function nextChapter() {
  const maxC = store.booksData.chapters[String(localBook.value)] || 1
  if (localChapter.value < maxC) {
    localChapter.value++
    localVerse.value = 1
    emitChange()
  } else if (localBook.value < 66) {
    localBook.value++
    localChapter.value = 1
    localVerse.value = 1
    emitChange()
  }
}
</script>
