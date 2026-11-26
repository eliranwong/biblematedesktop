<template>
  <q-layout view="hHh lpR fFf" class="full-height">
    <q-header elevated class="bg-primary text-white">
      <q-toolbar dense>
        <q-btn flat dense round icon="menu" @click="store.leftDrawerOpen = !store.leftDrawerOpen" />
        <q-toolbar-title class="text-subtitle1 text-weight-bold">
          BibleMate AI Desktop
        </q-toolbar-title>

        <q-btn flat dense icon="menu_book" label="Bible 1" @click="openBiblePicker(1)" class="q-mr-xs" />
        <q-btn flat dense icon="vertical_split" label="Bible 2" @click="openBiblePicker(2)" class="q-mr-xs" />
        <q-btn flat dense icon="compare" label="Compare" @click="store.openInArea2('CompareChapter', {}, false)" class="q-mr-xs" />
        <q-btn
          flat
          dense
          round
          :icon="store.syncScrollEnabled ? 'sync' : 'sync_disabled'"
          :color="store.syncScrollEnabled ? 'secondary' : 'grey-4'"
          title="Sync Scrolling"
          @click="toggleSyncScroll"
          class="q-mr-xs"
        />
        <q-btn-toggle
          :model-value="store.settings.layout || 2"
          dense
          flat
          color="white"
          toggle-color="secondary"
          :options="[
            { icon: 'looks_one', value: 1 },
            { icon: 'vertical_split', value: 2 },
            { icon: 'looks_two', value: 3 },
          ]"
          @update:model-value="(val) => store.setLayout(val)"
        />
        <q-btn flat dense round :icon="store.settings.dark_mode ? 'light_mode' : 'dark_mode'" @click="toggleDark" class="q-ml-xs" />
        <q-btn flat dense round icon="settings" @click="store.settingsDialogOpen = true" />
      </q-toolbar>
    </q-header>

    <LeftDrawer />

    <q-page-container class="full-height">
      <q-page class="full-height" style="height: calc(100vh - 40px)">
        <div v-if="!store.ready" class="flex flex-center full-height">
          <q-spinner-dots size="48px" color="primary" />
        </div>

        <q-splitter
          v-else
          v-model="splitterModel"
          :horizontal="isPortrait"
          class="full-height"
          style="height: 100%"
        >
          <template #before>
            <div v-show="layout !== 3" class="column full-height no-wrap">
              <div v-if="store.settings.show_tabs !== false" class="row items-center bg-transparent" style="border-bottom: 1px solid rgba(128,128,128,0.2)">
                <q-tabs v-model="store.activeArea1Tab" dense align="left" class="col text-secondary" inline-label outside-arrows mobile-arrows>
                  <q-tab v-for="t in store.area1Tabs" :key="t.id" :name="t.id" :label="t.label" no-caps>
                    <q-btn v-if="store.area1Tabs.length > 1" flat dense round icon="close" size="xs" class="q-ml-xs" @click.stop="store.closeTab(1, t.id)" />
                  </q-tab>
                </q-tabs>
                <q-btn flat dense round icon="add" size="sm" @click="addArea1Tab" title="New Bible Tab" />
              </div>
              <q-tab-panels v-model="store.activeArea1Tab" animated class="col">
                <q-tab-panel v-for="t in store.area1Tabs" :key="t.id" :name="t.id" class="q-pa-none full-height">
                  <BibleReaderView :tab="t" :area="1" />
                </q-tab-panel>
              </q-tab-panels>
            </div>
          </template>

          <template #after>
            <div v-show="layout !== 1" class="column full-height no-wrap">
              <div v-if="store.settings.show_tabs !== false" class="row items-center bg-transparent" style="border-bottom: 1px solid rgba(128,128,128,0.2)">
                <q-tabs v-model="store.activeArea2Tab" dense align="left" class="col text-secondary" inline-label outside-arrows mobile-arrows>
                  <q-tab v-for="t in store.area2Tabs" :key="t.id" :name="t.id" :label="t.label" no-caps>
                    <q-btn v-if="store.area2Tabs.length > 1" flat dense round icon="close" size="xs" class="q-ml-xs" @click.stop="store.closeTab(2, t.id)" />
                  </q-tab>
                </q-tabs>
                <q-btn flat dense round icon="add" size="sm" @click="addArea2Tab" title="New Tool Tab" />
              </div>
              <q-tab-panels v-model="store.activeArea2Tab" animated class="col">
                <q-tab-panel v-for="t in store.area2Tabs" :key="t.id" :name="t.id" class="q-pa-none full-height">
                  <BibleReaderView v-if="['Bible', 'ORB', 'OIB', 'OPB', 'ODB', 'OLB'].includes(t.title)" :tab="t" :area="2" />
                  <CommentaryTool v-else-if="t.title === 'Commentary'" :tab="t" />
                  <MorphologyTool v-else-if="t.title === 'Morphology'" :tab="t" />
                  <CrossReferencesTool v-else-if="t.title === 'Xrefs' || t.title === 'Treasury'" :tab="t" />
                  <CompareChapterTool v-else-if="t.title === 'CompareChapter'" :tab="t" />
                  <MultiTool v-else-if="t.title === 'MultiTool'" :tab="t" />
                  <NotesTool v-else-if="t.title === 'Notes' || t.title === 'Notepad'" :tab="t" />
                  <VerseSearchView v-else-if="t.title === 'Verses'" :tab="t" />
                  <AiChatView v-else-if="['Chat', 'Partner', 'Agent', 'Workspace'].includes(t.title)" :tab="t" />
                  <ReferenceToolsView v-else-if="['Chronology', 'Timelines', 'ReadingPlan', 'Books', 'Indexes', 'Summary', 'Analysis', 'Audio', 'Podcast'].includes(t.title)" :tab="t" />
                  <ReferenceSearchView v-else :tab="t" />
                </q-tab-panel>
              </q-tab-panels>
            </div>
          </template>
        </q-splitter>
      </q-page>
    </q-page-container>

    <BibleSelectionDialog />
    <SettingsDialog />
    <VerseContextMenu ref="verseCtxMenu" @highlighted="() => {}" />
    <TooltipPopup />
  </q-layout>
</template>

<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { useAppStore } from './stores/appStore'
import { setupGlobalBibleEvents } from './composables/useBibleEvents'
import { initTooltipListeners } from './composables/useTooltip'
import { initOriginalHighlightListeners } from './composables/useOriginalHighlight'
import { setupSyncScrollForActiveTabs } from './composables/useSyncScroll'

import LeftDrawer from './components/layout/LeftDrawer.vue'
import BibleSelectionDialog from './components/common/BibleSelectionDialog.vue'
import SettingsDialog from './components/common/SettingsDialog.vue'
import VerseContextMenu from './components/common/VerseContextMenu.vue'
import TooltipPopup from './components/common/TooltipPopup.vue'
import BibleReaderView from './components/bibles/BibleReaderView.vue'
import CommentaryTool from './components/tools/CommentaryTool.vue'
import MorphologyTool from './components/tools/MorphologyTool.vue'
import CrossReferencesTool from './components/tools/CrossReferencesTool.vue'
import CompareChapterTool from './components/tools/CompareChapterTool.vue'
import MultiTool from './components/tools/MultiTool.vue'
import NotesTool from './components/tools/NotesTool.vue'
import ReferenceToolsView from './components/tools/ReferenceToolsView.vue'
import VerseSearchView from './components/search/VerseSearchView.vue'
import ReferenceSearchView from './components/search/ReferenceSearchView.vue'
import AiChatView from './components/ai/AiChatView.vue'

const store = useAppStore()
const verseCtxMenu = ref<InstanceType<typeof VerseContextMenu> | null>(null)
const isPortrait = ref(window.innerWidth < window.innerHeight)

const layout = computed(() => store.settings.layout || 2)
const splitterModel = computed({
  get() {
    if (layout.value === 1) return 100
    if (layout.value === 3) return 0
    return 50
  },
  set() {},
})

function toggleDark() {
  store.settings.dark_mode = !store.settings.dark_mode
  store.saveSettings()
}

function toggleSyncScroll() {
  store.syncScrollEnabled = !store.syncScrollEnabled
  setupSyncScrollForActiveTabs()
}

watch(() => [store.activeArea1Tab, store.activeArea2Tab], () => {
  setupSyncScrollForActiveTabs()
})

function openBiblePicker(area: 1 | 2) {
  store.bibleSelectTargetArea = area
  store.bibleSelectDialogOpen = true
}

function addArea1Tab() {
  const bcv = store.currentBCV
  store.openInArea1(store.currentBible, bcv.b, bcv.c, bcv.v, true)
}

function addArea2Tab() {
  store.openInArea2('Commentary', {}, true)
}

onMounted(async () => {
  window.addEventListener('resize', () => {
    isPortrait.value = window.innerWidth < window.innerHeight
  })
  setupGlobalBibleEvents((b, c, v) => {
    verseCtxMenu.value?.show(b, c, v)
  })
  initTooltipListeners()
  initOriginalHighlightListeners()
  await store.init()
})
</script>
