<template>
  <div class="column full-height no-wrap">
    <div class="row items-center q-gutter-xs q-pa-xs" style="border-bottom: 1px solid rgba(128,128,128,0.2)">
      <q-badge color="primary">{{ store.bookName(tab.b) }} {{ tab.c }}:{{ tab.v }}</q-badge>
      <q-select
        v-model="panels"
        :options="['Commentary', 'Morphology', 'Xrefs', 'Treasury']"
        multiple
        use-chips
        dense
        outlined
        options-dense
        style="min-width: 260px"
      />
      <q-select
        v-model="cols"
        :options="[1, 2, 3, 4]"
        dense
        outlined
        label="Cols"
        style="width: 80px"
      />
    </div>
    <q-scroll-area class="col q-pa-sm">
      <div class="row q-col-gutter-sm">
        <div v-for="p in panels" :key="p" :class="`col-${Math.floor(12 / cols)}`">
          <q-card flat bordered style="height: 360px" class="column">
            <q-card-section class="q-py-xs bg-primary text-white text-weight-bold">{{ p }}</q-card-section>
            <div class="col overflow-hidden">
              <CommentaryTool v-if="p === 'Commentary'" :tab="tab" />
              <MorphologyTool v-else-if="p === 'Morphology'" :tab="tab" />
              <CrossReferencesTool v-else-if="p === 'Xrefs'" :tab="{ ...tab, title: 'Xrefs' }" />
              <CrossReferencesTool v-else-if="p === 'Treasury'" :tab="{ ...tab, title: 'Treasury' }" />
            </div>
          </q-card>
        </div>
      </div>
    </q-scroll-area>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { TabItem, useAppStore } from '../../stores/appStore'
import CommentaryTool from './CommentaryTool.vue'
import MorphologyTool from './MorphologyTool.vue'
import CrossReferencesTool from './CrossReferencesTool.vue'

defineProps<{ tab: TabItem }>()
const store = useAppStore()
const panels = ref(['Commentary', 'Morphology', 'Xrefs', 'Treasury'])
const cols = ref(store.settings.multitool_cols || 2)
</script>
