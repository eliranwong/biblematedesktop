<template>
  <q-dialog v-model="store.settingsDialogOpen">
    <q-card style="min-width: 580px; max-width: 92vw">
      <q-card-section class="row items-center">
        <div class="text-h6">{{ store.t('Settings') }}</div>
        <q-space />
        <q-btn icon="close" flat round dense v-close-popup />
      </q-card-section>

      <q-separator />

      <q-card-section style="max-height: 70vh" class="scroll q-gutter-md">
        <div class="row q-col-gutter-md">
          <div class="col-6">
            <q-select
              v-model="store.settings.ui_language"
              :options="[
                { label: 'English', value: 'eng' },
                { label: '繁體中文', value: 'tc' },
                { label: '简体中文', value: 'sc' },
              ]"
              emit-value
              map-options
              outlined
              dense
              :label="store.t('Language')"
            />
          </div>
          <div class="col-6">
            <q-input v-model.number="store.settings.font_size" type="number" outlined dense :label="store.t('Font Size (%)')" />
          </div>
        </div>

        <div class="row q-col-gutter-md items-center">
          <div class="col-4">
            <q-toggle v-model="store.settings.dark_mode" :label="store.t('Dark Mode')" />
          </div>
          <div class="col-4">
            <q-toggle v-model="store.settings.hover_tooltip" :label="store.t('Hover Tooltip')" />
          </div>
          <div class="col-4">
            <q-toggle v-model="store.settings.show_tabs" :label="store.t('Show Tabs')" />
          </div>
        </div>

        <q-separator />
        <div class="text-subtitle2">{{ store.t('Bible & Study Resources') }}</div>
        <div class="row q-col-gutter-md">
          <div class="col-6">
            <q-select v-model="store.settings.primary_bible" :options="store.resources.bibles" outlined dense :label="store.t('Primary Bible')" />
          </div>
          <div class="col-6">
            <q-select v-model="store.settings.secondary_bible" :options="store.resources.bibles" outlined dense :label="store.t('Secondary Bible')" />
          </div>
          <div class="col-6">
            <q-select v-model="store.settings.favorite_commentary" :options="store.resources.commentaries" outlined dense :label="store.t('Commentary')" />
          </div>
          <div class="col-6">
            <q-select v-model="store.settings.hebrew_lexicon" :options="store.resources.lexicons" outlined dense :label="store.t('Hebrew Lexicon')" />
          </div>
          <div class="col-6">
            <q-select v-model="store.settings.greek_lexicon" :options="store.resources.lexicons" outlined dense :label="store.t('Greek Lexicon')" />
          </div>
          <div class="col-6">
            <q-select v-model="store.settings.odb_ot_trans" :options="store.resources.clauses" outlined dense label="ODB Clause Translation" />
          </div>
        </div>

        <q-separator />
        <div class="text-subtitle2">{{ store.t('AI Settings') }}</div>
        <div class="row q-col-gutter-md">
          <div class="col-6">
            <q-select
              v-model="store.settings.ai_backend"
              :options="['openai', 'anthropic', 'gemini', 'ollama', 'groq', 'xai', 'deepseek', 'mistral', 'openrouter']"
              outlined
              dense
              :label="store.t('AI Backend')"
            />
          </div>
          <div class="col-6">
            <q-input v-model="store.settings.ai_model" outlined dense :label="store.t('AI Model')" placeholder="e.g. gpt-4o-mini, gemini-2.5-flash" />
          </div>
          <div class="col-6">
            <q-input v-model="store.settings.api_key" type="password" outlined dense label="API Key" />
          </div>
          <div class="col-6">
            <q-input v-model="store.settings.api_endpoint" outlined dense label="Custom Endpoint (optional)" />
          </div>
          <div class="col-6">
            <q-input v-model.number="store.settings.max_tokens" type="number" outlined dense label="Max Tokens" />
          </div>
          <div class="col-6">
            <q-input v-model.number="store.settings.temperature" type="number" step="0.1" outlined dense label="Temperature" />
          </div>
        </div>

        <q-separator />
        <div class="text-subtitle2">Data & Local HTTP API</div>
        <q-input v-model="store.settings.data_dir_override" outlined dense label="Custom Data Folder (leave blank for ~/biblemate/data)" />
        <div class="row items-center q-gutter-md">
          <q-toggle v-model="store.settings.enable_local_http_api" label="Enable Local HTTP API (restart required)" />
          <q-input v-model.number="store.settings.http_port" type="number" outlined dense label="Port" style="width: 110px" />
        </div>
      </q-card-section>

      <q-separator />
      <q-card-actions align="right">
        <q-btn flat label="Rescan Data" color="secondary" @click="store.rescanResources()" />
        <q-space />
        <q-btn flat :label="store.t('Cancel')" v-close-popup />
        <q-btn color="primary" :label="store.t('Save')" @click="saveAndClose" />
      </q-card-actions>
    </q-card>
  </q-dialog>
</template>

<script setup lang="ts">
import { useQuasar } from 'quasar'
import { useAppStore } from '../../stores/appStore'

const store = useAppStore()
const $q = useQuasar()

async function saveAndClose() {
  await store.saveSettings()
  store.settingsDialogOpen = false
  $q.notify({ message: store.t('Saved!'), type: 'positive', timeout: 1500 })
}
</script>
