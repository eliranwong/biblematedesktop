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
              { label: store.t('Area 1'), value: 1 },
              { label: store.t('Area 2'), value: 2 },
            ]"
          />
        </div>
        <q-item clickable v-for="mode in bibleModes" :key="mode.id" @click="openBibleMode(mode.id)">
          <q-item-section avatar><q-icon :name="mode.icon" size="xs" /></q-item-section>
          <q-item-section>{{ store.t(mode.label) }}</q-item-section>
        </q-item>

        <q-separator class="q-my-sm" />
        <q-item-label header class="text-weight-bold text-primary">{{ store.t('Study Tools') }}</q-item-label>
        <q-item clickable v-for="tool in studyTools" :key="tool.id" @click="openTool(tool.id)">
          <q-item-section avatar><q-icon :name="tool.icon" size="xs" /></q-item-section>
          <q-item-section>{{ store.t(tool.label) }}</q-item-section>
        </q-item>

        <q-separator class="q-my-sm" />
        <q-item-label header class="text-weight-bold text-primary">{{ store.t('Search') }}</q-item-label>
        <q-item clickable v-for="s in searchTools" :key="s.id" @click="openTool(s.id)">
          <q-item-section avatar><q-icon :name="s.icon" size="xs" /></q-item-section>
          <q-item-section>{{ store.t(s.label) }}</q-item-section>
        </q-item>

        <q-separator class="q-my-sm" />
        <q-item-label header class="text-weight-bold text-primary">{{ store.t('BibleMate Agents') }}</q-item-label>
        <q-item clickable @click="store.focusAgents()">
          <q-item-section avatar><q-icon name="smart_toy" size="xs" color="secondary" /></q-item-section>
          <q-item-section>{{ store.t('BibleMate Agents') }}</q-item-section>
        </q-item>

        <q-separator class="q-my-sm" />
        <q-item-label header class="text-weight-bold text-primary">{{ store.t('Bookmarks') }}</q-item-label>
        <q-item
          v-for="(bm, idx) in (store.settings.bookmarks || []).slice(0, 10)"
          :key="idx"
          clickable
          @click="store.openInArea1(bm.bible || store.currentBible, bm.b, bm.c, bm.v || 1)"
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
  { id: 'Xrefs', label: 'Cross-references', icon: 'link' },
  { id: 'Treasury', label: 'Treasury', icon: 'library_books' },
  { id: 'CompareChapter', label: 'Compare Chapter', icon: 'compare' },
  { id: 'MultiTool', label: 'Multi-Tool Workspace', icon: 'dashboard' },
  { id: 'Notes', label: 'Notes', icon: 'edit_note' },
  { id: 'Notepad', label: 'Notepad', icon: 'note_alt' },
  { id: 'Indexes', label: 'Indexes', icon: 'list_alt' },
  { id: 'BookIndex', label: 'Book Indexes', icon: 'library_books' },
  { id: 'ChapterIndex', label: 'Chapter Indexes', icon: 'format_list_numbered' },
  { id: 'Parousia', label: 'Parousia', icon: 'auto_awesome' },
  { id: 'Summary', label: 'Chapter Summary', icon: 'summarize' },
  { id: 'Analysis', label: 'Book Analysis', icon: 'analytics' },
  { id: 'Books', label: 'Books', icon: 'book' },
  { id: 'Chronology', label: 'Bible Chronology', icon: 'history' },
  { id: 'Timelines', label: 'Timelines', icon: 'timeline' },
  { id: 'ReadingPlan', label: 'Bible Reading Plan', icon: 'event_available' },
  { id: 'Audio', label: 'Bible Audio', icon: 'headphones' },
  { id: 'Podcast', label: 'Bible Podcast', icon: 'podcasts' },
]

const searchTools = [
  { id: 'Verses', label: 'Verse Search', icon: 'search' },
  { id: 'Lexicons', label: 'Lexicons', icon: 'translate' },
  { id: 'Dictionaries', label: 'Dictionaries', icon: 'dictionary' },
  { id: 'Encyclopedias', label: 'Encyclopedias', icon: 'school' },
  { id: 'Topics', label: 'Topics', icon: 'topic' },
  { id: 'Characters', label: 'Characters', icon: 'person' },
  { id: 'Locations', label: 'Locations', icon: 'place' },
  { id: 'Maps', label: 'Maps', icon: 'map' },
  { id: 'Names', label: 'Names', icon: 'badge' },
  { id: 'Relationships', label: 'Relationships', icon: 'hub' },
  { id: 'Promises', label: 'Promises', icon: 'verified' },
  { id: 'Parallels', label: 'Parallels', icon: 'compare_arrows' },
  { id: 'API', label: 'API Query Console', icon: 'terminal' },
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
