<template>
  <div class="column full-height no-wrap">
    <div class="row items-center q-gutter-xs q-pa-xs" style="border-bottom: 1px solid rgba(128,128,128,0.2)">
      <q-select v-if="tab.title === 'Lexicons'" v-model="selectedLex" :options="store.resources.lexicons" dense outlined style="min-width: 110px" @update:model-value="search" />
      <q-select v-if="tab.title === 'Encyclopedias'" v-model="selectedEnc" :options="Object.keys(store.resources.encyclopedias)" dense outlined style="min-width: 90px" @update:model-value="search" />
      <q-input v-model="query" dense outlined :placeholder="`Search ${tab.title}...`" class="col" @keyup.enter="search" />
      <q-btn color="primary" dense icon="search" @click="search" />
    </div>

    <q-splitter v-model="split" class="col" style="min-height: 0">
      <template #before>
        <q-scroll-area class="full-height">
          <q-list dense separator>
            <q-item
              v-for="item in items"
              :key="item.key"
              clickable
              :active="activeKey === item.key"
              active-class="bg-primary text-white"
              @click="selectItem(item)"
            >
              <q-item-section>{{ item.label }}</q-item-section>
            </q-item>
          </q-list>
        </q-scroll-area>
      </template>
      <template #after>
        <q-scroll-area class="full-height q-pa-md">
          <div v-if="detailHtml" :style="{ fontSize: (store.settings.font_size || 100) + '%' }" v-html="detailHtml" />
          <div v-else class="text-grey text-center q-pa-lg">Select an entry to view details.</div>
        </q-scroll-area>
      </template>
    </q-splitter>
  </div>
</template>

<script setup lang="ts">
import { onMounted, ref, watch } from 'vue'
import { marked } from 'marked'
import { callGo } from '../../bridge/wails'
import { TabItem, useAppStore } from '../../stores/appStore'

const props = defineProps<{ tab: TabItem }>()
const store = useAppStore()
const query = ref(props.tab.query || '')
const selectedLex = ref(store.settings.hebrew_lexicon || 'TBESH')
const selectedEnc = ref(store.settings.favorite_encyclopedia || 'ISB')
const items = ref<{ key: string; label: string; extra?: any }[]>([])
const activeKey = ref('')
const detailHtml = ref('')
const split = ref(32)

async function search() {
  detailHtml.value = ''
  const q = query.value.trim()
  switch (props.tab.title) {
    case 'Lexicons': {
      if (q.includes(':::')) {
        const [lx, tp] = q.split(':::')
        selectedLex.value = lx
        query.value = tp
      } else if (/^H\d+/.test(q)) {
        selectedLex.value = store.settings.hebrew_lexicon || 'TBESH'
      } else if (/^G\d+/.test(q)) {
        selectedLex.value = store.settings.greek_lexicon || 'TBESG'
      }
      const list = (await callGo<string[]>('SearchLexiconTopics', selectedLex.value, query.value)) || []
      items.value = list.map((x) => ({ key: x, label: x }))
      if (list.length > 0) await selectItem(items.value[0])
      break
    }
    case 'Dictionaries': {
      const list = (await callGo<string[]>('SearchDictionary', q)) || []
      items.value = list.map((x) => ({ key: x, label: x }))
      if (list.length > 0) await selectItem(items.value[0])
      break
    }
    case 'Encyclopedias': {
      const list = (await callGo<string[]>('SearchEncyclopedia', selectedEnc.value, q)) || []
      items.value = list.map((x) => ({ key: x, label: x }))
      if (list.length > 0) await selectItem(items.value[0])
      break
    }
    case 'Topics':
    case 'Characters':
    case 'Locations':
    case 'Maps': {
      const tbl = props.tab.title === 'Topics' ? 'exlbt' : props.tab.title === 'Characters' ? 'exlbp' : 'exlbl'
      const list = (await callGo<string[]>('SearchEXLB', tbl, q)) || []
      items.value = list.map((x) => ({ key: x, label: x, extra: tbl }))
      if (list.length > 0) await selectItem(items.value[0])
      break
    }
    case 'Names': {
      const res = (await callGo<Record<string, string>>('GetBibleNames', q)) || {}
      items.value = Object.keys(res).map((k) => ({ key: k, label: k, extra: res[k] }))
      if (items.value.length > 0) await selectItem(items.value[0])
      break
    }
    case 'Relationships': {
      const res = (await callGo<any[]>('GetPeopleRelationships', q)) || []
      items.value = res.map((r, i) => ({
        key: String(i),
        label: `${r.name} (${r.relationship})`,
        extra: `<b>${r.name}</b> — ${r.relationship} (Related Person ID: ${r.related_person_id})`,
      }))
      if (items.value.length > 0) await selectItem(items.value[0])
      break
    }
    case 'Promises':
    case 'Parallels': {
      const tbl = props.tab.title === 'Promises' ? 'PROMISES' : 'PARALLEL'
      const list = (await callGo<any[]>('GetCollectionList', tbl, q)) || []
      items.value = list.map((e) => ({ key: `${e.tool}.${e.number}`, label: `${e.tool}.${e.number} ${e.topic}`, extra: e.passages }))
      if (items.value.length > 0) await selectItem(items.value[0])
      break
    }
    case 'API': {
      const md = await callGo<string>('ExecuteAPIQuery', q)
      detailHtml.value = marked.parse(md || '') as string
      break
    }
  }
}

async function selectItem(item: { key: string; label: string; extra?: any }) {
  activeKey.value = item.key
  switch (props.tab.title) {
    case 'Lexicons':
      detailHtml.value = await callGo<string>('GetLexiconEntry', selectedLex.value, item.key)
      break
    case 'Dictionaries':
      detailHtml.value = await callGo<string>('GetDictionaryEntry', item.key)
      break
    case 'Encyclopedias':
      detailHtml.value = await callGo<string>('GetEncyclopediaEntry', selectedEnc.value, item.key)
      break
    case 'Topics':
    case 'Characters':
    case 'Locations':
    case 'Maps':
      detailHtml.value = await callGo<string>('GetEXLBEntry', item.extra, item.key)
      break
    case 'Names':
    case 'Relationships':
      detailHtml.value = item.extra
      break
    case 'Promises':
    case 'Parallels': {
      const res = await callGo<any>('SearchBible', item.extra, [store.currentBible], [], 1, false)
      const verses = res?.results || []
      detailHtml.value = verses.map((v: any) => `<div class="q-mb-sm"><ref onclick="bcv(${v.b},${v.c},${v.v})">${v.ref}</ref><br>${v.content}</div>`).join('')
      break
    }
  }
}

watch(() => [props.tab.title, props.tab.query], ([, nq]) => {
  if (nq) query.value = nq
  search()
})
onMounted(search)
</script>
