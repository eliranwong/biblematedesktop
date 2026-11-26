<template>
  <div class="column full-height no-wrap">
    <div class="row items-center q-gutter-xs q-pa-xs" style="border-bottom: 1px solid rgba(128,128,128,0.2)">
      <q-badge color="primary">{{ store.bookName(tab.b) }} {{ tab.c }}:{{ tab.v }}</q-badge>
      <div class="text-subtitle2">{{ isTreasury ? 'Treasury of Scripture Knowledge (TSKE)' : store.t('Cross References') }}</div>
    </div>
    <q-scroll-area class="col q-pa-md">
      <div v-if="isTreasury">
        <div v-if="tskeHtml" v-html="tskeHtml" />
        <div v-else class="text-grey">No TSKE entries found.</div>
      </div>
      <div v-else class="q-gutter-sm">
        <q-card v-for="(v, idx) in xrefVerses" :key="idx" flat bordered>
          <q-card-section class="q-py-xs">
            <ref @click="store.openInArea1(store.currentBible, v.b, v.c, v.v)">{{ v.ref }}</ref>
            <div class="q-mt-xs" v-html="v.content" />
          </q-card-section>
        </q-card>
        <div v-if="xrefVerses.length === 0" class="text-grey">No cross-references found for this verse.</div>
      </div>
    </q-scroll-area>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { callGo } from '../../bridge/wails'
import { TabItem, useAppStore } from '../../stores/appStore'

const props = defineProps<{ tab: TabItem }>()
const store = useAppStore()
const isTreasury = computed(() => props.tab.title === 'Treasury')
const tskeHtml = ref('')
const xrefVerses = ref<any[]>([])

async function load() {
  if (isTreasury.value) {
    tskeHtml.value = await callGo<string>('GetTSKE', props.tab.b, props.tab.c, props.tab.v)
  } else {
    const res = await callGo<{ raw: string; verses: any[] }>('GetXrefs', store.currentBible, props.tab.b, props.tab.c, props.tab.v)
    xrefVerses.value = res?.verses || []
  }
}

watch(() => [props.tab.title, props.tab.b, props.tab.c, props.tab.v], load)
onMounted(load)
</script>
