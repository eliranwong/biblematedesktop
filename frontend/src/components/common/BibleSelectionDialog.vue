<template>
  <q-dialog v-model="store.bibleSelectDialogOpen">
    <q-card style="min-width: 520px; max-width: 92vw">
      <q-card-section class="row items-center q-pb-none">
        <div class="text-h6">{{ store.t('Bible') }}</div>
        <q-space />
        <q-btn-toggle
          v-model="store.bibleSelectTargetArea"
          dense
          no-caps
          toggle-color="primary"
          :options="[
            { label: 'Area 1', value: 1 },
            { label: 'Area 2', value: 2 },
          ]"
          class="q-mr-sm"
        />
        <q-btn icon="close" flat round dense v-close-popup />
      </q-card-section>

      <q-card-section class="q-gutter-sm">
        <q-select
          v-model="selectedBible"
          :options="store.resources.bibles"
          :label="store.t('Bible Version')"
          outlined
          dense
        />
        <div class="row q-col-gutter-sm">
          <div class="col-6">
            <div class="text-caption q-mb-xs">{{ store.t('Old Testament') }} / {{ store.t('New Testament') }}</div>
            <q-scroll-area style="height: 260px" class="bordered rounded-borders">
              <q-list dense>
                <q-item
                  v-for="i in 66"
                  :key="i"
                  clickable
                  :active="selectedBook === i"
                  active-class="bg-primary text-white"
                  @click="selectBook(i)"
                >
                  <q-item-section>{{ i }}. {{ store.bookName(i, true) }}</q-item-section>
                </q-item>
              </q-list>
            </q-scroll-area>
          </div>
          <div class="col-3">
            <div class="text-caption q-mb-xs">{{ store.t('Chapter') }}</div>
            <q-scroll-area style="height: 260px" class="bordered rounded-borders">
              <div class="row q-pa-xs q-gutter-xs">
                <q-btn
                  v-for="ch in chapterCount"
                  :key="ch"
                  :label="String(ch)"
                  size="sm"
                  :color="selectedChapter === ch ? 'primary' : 'grey-7'"
                  :flat="selectedChapter !== ch"
                  @click="selectChapter(ch)"
                />
              </div>
            </q-scroll-area>
          </div>
          <div class="col-3">
            <div class="text-caption q-mb-xs">{{ store.t('Verse') }}</div>
            <q-scroll-area style="height: 260px" class="bordered rounded-borders">
              <div class="row q-pa-xs q-gutter-xs">
                <q-btn
                  v-for="vs in verseCount"
                  :key="vs"
                  :label="String(vs)"
                  size="sm"
                  :color="selectedVerse === vs ? 'secondary' : 'grey-7'"
                  :flat="selectedVerse !== vs"
                  @click="confirm(vs)"
                />
              </div>
            </q-scroll-area>
          </div>
        </div>
      </q-card-section>

      <q-card-actions align="right">
        <q-btn flat :label="store.t('Cancel')" v-close-popup />
        <q-btn color="primary" :label="store.t('Open')" @click="confirm(selectedVerse)" />
      </q-card-actions>
    </q-card>
  </q-dialog>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useAppStore } from '../../stores/appStore'

const store = useAppStore()
const selectedBible = ref(store.currentBible)
const selectedBook = ref(store.currentBCV.b)
const selectedChapter = ref(store.currentBCV.c)
const selectedVerse = ref(store.currentBCV.v)

watch(
  () => store.bibleSelectDialogOpen,
  (open) => {
    if (open) {
      selectedBible.value = store.currentBible
      selectedBook.value = store.currentBCV.b
      selectedChapter.value = store.currentBCV.c
      selectedVerse.value = store.currentBCV.v
    }
  }
)

const chapterCount = computed(() => store.booksData.chapters[String(selectedBook.value)] || 1)
const verseCount = computed(() => store.booksData.verses[String(selectedBook.value)]?.[String(selectedChapter.value)] || 30)

function selectBook(b: number) {
  selectedBook.value = b
  selectedChapter.value = 1
  selectedVerse.value = 1
}

function selectChapter(c: number) {
  selectedChapter.value = c
  selectedVerse.value = 1
}

function confirm(v: number) {
  selectedVerse.value = v
  if (store.bibleSelectTargetArea === 1) {
    store.openInArea1(selectedBible.value, selectedBook.value, selectedChapter.value, selectedVerse.value)
  } else {
    store.openInArea2('Bible', {
      bible: selectedBible.value,
      b: selectedBook.value,
      c: selectedChapter.value,
      v: selectedVerse.value,
      label: `${selectedBible.value} ${store.bookName(selectedBook.value)} ${selectedChapter.value}`,
    })
  }
  store.bibleSelectDialogOpen = false
}
</script>
