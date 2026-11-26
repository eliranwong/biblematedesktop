<template>
  <q-drawer v-model="store.leftDrawerOpen" side="left" bordered :width="260">
    <q-scroll-area class="fit">
      <q-list dense padding>
        <div class="row items-center q-px-md q-pt-sm q-pb-xs">
          <div class="text-caption text-weight-bold text-primary">{{ store.t('Bible') }}</div>
          <q-space />
          <q-btn-toggle
            v-model="bibleTargetArea"
            dense
            size="xs"
            no-caps
            toggle-color="primary"
            :options="[
              { label: 'Area 1', value: 1 },
              { label: 'Area 2', value: 2 },
            ]"
          />
        </div>
        <q-item clickable v-for="mode in bibleModes" :key="mode.id" @click="openBibleMode(mode.id)">
          <q-item-section avatar><q-icon :name="mode.icon" size="xs" /></q-item-section>
          <q-item-section>{{ mode.label }}</q-item-section>
        </q-item>

        <q-separator class="q-my-sm" />
        <q-item-label header class="text-weight-bold text-primary">{{ store.t('Study Tools') }}</q-item-label>
        <q-item clickable v-for="tool in studyTools" :key="tool.id" @click="openTool(tool.id)">
          <q-item-section avatar><q-icon :name="tool.icon" size="xs" /></q-item-section>
          <q-item-section>{{ tool.label }}</q-item-section>
        </q-item>

        <q-separator class="q-my-sm" />
        <q-item-label header class="text-weight-bold text-primary">{{ store.t('Search') }}</q-item-label>
        <q-item clickable v-for="s in searchTools" :key="s.id" @click="openTool(s.id)">
          <q-item-section avatar><q-icon :name="s.icon" size="xs" /></q-item-section>
          <q-item-section>{{ s.label }}</q-item-section>
        </q-item>

        <q-separator class="q-my-sm" />
        <q-item-label header class="text-weight-bold text-primary">AI</q-item-label>
        <q-item clickable v-for="ai in aiTools" :key="ai.id" @click="openTool(ai.id)">
          <q-item-section avatar><q-icon :name="ai.icon" size="xs" color="secondary" /></q-item-section>
          <q-item-section>{{ ai.label }}</q-item-section>
        </q-item>

        <q-separator class="q-my-sm" />
        <q-item-label header class="text-weight-bold text-primary">{{ store.t('Bookmarks') }}</q-item-label>
        <q-item
          v-for="(bm, idx) in (store.settings.bookmarks || []).slice(0, 10)"
          :key="idx"
          clickable
          @click="store.openInArea1(store.currentBible, bm.b, bm.c, bm.v)"
        >
          <q-item-section avatar><q-icon name="bookmark" size="xs" /></q-item-section>
          <q-item-section>{{ bm.label }}</q-item-section>
        </q-item>
      </q-list>
    </q-scroll-area>
  </q-drawer>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { useAppStore } from '../../stores/appStore'

const store = useAppStore()
const bibleTargetArea = ref<1 | 2>(1)

const bibleModes = [
  { id: 'Bible', label: 'Bible Translation', icon: 'menu_book' },
  { id: 'ORB', label: 'Original Reader (ORB)', icon: 'auto_stories' },
  { id: 'OIB', label: 'Original Interlinear (OIB)', icon: 'view_agenda' },
  { id: 'OPB', label: 'Original Parallel (OPB)', icon: 'view_column' },
  { id: 'ODB', label: 'Original Discourse (ODB)', icon: 'account_tree' },
  { id: 'OLB', label: 'Original Linguistic (OLB)', icon: 'translate' },
]

const studyTools = [
  { id: 'Commentary', label: 'Commentary', icon: 'comment' },
  { id: 'Morphology', label: 'Morphology', icon: 'spellcheck' },
  { id: 'Xrefs', label: 'Cross References', icon: 'link' },
  { id: 'Treasury', label: 'Treasury (TSKE)', icon: 'library_books' },
  { id: 'CompareChapter', label: 'Compare Chapter', icon: 'compare' },
  { id: 'MultiTool', label: 'Multi-Tool Grid', icon: 'dashboard' },
  { id: 'Notes', label: 'Verse Notes', icon: 'edit_note' },
  { id: 'Notepad', label: 'Notepad', icon: 'note_alt' },
  { id: 'Indexes', label: 'Resource Indexes', icon: 'list_alt' },
  { id: 'Summary', label: 'Chapter Summary', icon: 'summarize' },
  { id: 'Analysis', label: 'Book Analysis', icon: 'analytics' },
  { id: 'Books', label: 'Reference Books', icon: 'book' },
  { id: 'Chronology', label: 'Chronology', icon: 'history' },
  { id: 'Timelines', label: 'Timelines', icon: 'timeline' },
  { id: 'ReadingPlan', label: 'Reading Plan', icon: 'event_available' },
  { id: 'Audio', label: 'Audio Bible', icon: 'headphones' },
  { id: 'Podcast', label: 'Podcasts', icon: 'podcasts' },
]

const searchTools = [
  { id: 'Verses', label: 'Verse Search', icon: 'search' },
  { id: 'Lexicons', label: 'Lexicons', icon: 'translate' },
  { id: 'Dictionaries', label: 'Dictionaries', icon: 'dictionary' },
  { id: 'Encyclopedias', label: 'Encyclopedias', icon: 'school' },
  { id: 'Topics', label: 'Topics', icon: 'topic' },
  { id: 'Characters', label: 'Characters', icon: 'person' },
  { id: 'Locations', label: 'Locations', icon: 'place' },
  { id: 'Names', label: 'Bible Names', icon: 'badge' },
  { id: 'Relationships', label: 'Relationships', icon: 'hub' },
  { id: 'Promises', label: 'Promises', icon: 'verified' },
  { id: 'Parallels', label: 'Parallels', icon: 'compare_arrows' },
  { id: 'API', label: 'API Query Console', icon: 'terminal' },
]

const aiTools = [
  { id: 'Chat', label: 'AI Chat', icon: 'chat' },
  { id: 'Partner', label: 'AI Partner', icon: 'psychology' },
  { id: 'Agent', label: 'AI Agent', icon: 'smart_toy' },
  { id: 'Workspace', label: 'Agentic Workspace', icon: 'terminal' },
]

function openBibleMode(mode: string) {
  const bcv = store.currentBCV
  const bible = mode === 'Bible' ? (bibleTargetArea.value === 2 ? store.settings.secondary_bible || 'KJV' : store.settings.primary_bible || 'NET') : mode
  if (bibleTargetArea.value === 2) {
    const title = ['ORB', 'OIB', 'OPB', 'ODB', 'OLB'].includes(bible) ? bible : 'Bible'
    store.openInArea2(title, {
      bible,
      b: bcv.b,
      c: bcv.c,
      v: bcv.v,
      label: `${bible} ${store.bookName(bcv.b)} ${bcv.c}`,
    }, true)
  } else {
    store.openInArea1(bible, bcv.b, bcv.c, bcv.v, true)
  }
}

function openTool(id: string) {
  store.openInArea2(id, {}, false)
}
</script>
