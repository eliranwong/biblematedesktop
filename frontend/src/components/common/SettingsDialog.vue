<template>
  <q-dialog v-model="store.settingsDialogOpen" @hide="onHide">
    <q-card style="min-width: 580px; max-width: 92vw">
      <q-card-section class="row items-center">
        <div class="text-h6">{{ store.t('Settings') }}</div>
        <q-space />
        <q-btn icon="close" flat round dense @click="cancel" />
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
            <div class="row items-center">
              <div class="text-caption">{{ store.t('Font Size (%)') }}</div>
              <q-space />
              <div class="text-caption">{{ fontSize }}%</div>
            </div>
            <q-slider :model-value="fontSize" :min="50" :max="200" :step="5" label color="primary" @update:model-value="store.settings.font_size = $event" />
          </div>
          <div class="col-4">
            <q-input :model-value="colorValue('primary_color', '#827e67')" :label="store.t('Primary')" dense outlined @update:model-value="store.settings.primary_color = String($event || '')">
              <template #prepend>
                <div class="bm-swatch" :style="{ background: colorValue('primary_color', '#827e67') }" />
              </template>
              <template #append>
                <q-icon name="colorize" class="cursor-pointer">
                  <q-popup-proxy cover>
                    <q-color :model-value="colorValue('primary_color', '#827e67')" @update:model-value="store.settings.primary_color = $event" />
                  </q-popup-proxy>
                </q-icon>
              </template>
            </q-input>
          </div>
          <div class="col-4">
            <q-input :model-value="colorValue('secondary_color', '#c7c279')" :label="store.t('Secondary')" dense outlined @update:model-value="store.settings.secondary_color = String($event || '')">
              <template #prepend>
                <div class="bm-swatch" :style="{ background: colorValue('secondary_color', '#c7c279') }" />
              </template>
              <template #append>
                <q-icon name="colorize" class="cursor-pointer">
                  <q-popup-proxy cover>
                    <q-color :model-value="colorValue('secondary_color', '#c7c279')" @update:model-value="store.settings.secondary_color = $event" />
                  </q-popup-proxy>
                </q-icon>
              </template>
            </q-input>
          </div>
          <div class="col-4">
            <q-input :model-value="colorValue('negative_color', '#ff384f')" :label="store.t('Negative')" dense outlined @update:model-value="store.settings.negative_color = String($event || '')">
              <template #prepend>
                <div class="bm-swatch" :style="{ background: colorValue('negative_color', '#ff384f') }" />
              </template>
              <template #append>
                <q-icon name="colorize" class="cursor-pointer">
                  <q-popup-proxy cover>
                    <q-color :model-value="colorValue('negative_color', '#ff384f')" @update:model-value="store.settings.negative_color = $event" />
                  </q-popup-proxy>
                </q-icon>
              </template>
            </q-input>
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
            <q-toggle v-model="store.settings.notes" :label="store.t('Note marks')" />
          </div>
          <div class="col-4">
            <q-toggle v-model="store.settings.show_tabs" :label="store.t('Show Tabs')" />
          </div>
          <div class="col-6">
            <div class="text-caption">{{ store.t('Bible Tabs') }}: {{ bibleTabCount }}</div>
            <q-slider :model-value="bibleTabCount" :min="1" :max="10" :step="1" label color="primary" @update:model-value="store.settings.default_number_of_tabs1 = $event" />
          </div>
          <div class="col-6">
            <div class="text-caption">{{ store.t('Tool Tabs') }}: {{ toolTabCount }}</div>
            <q-slider :model-value="toolTabCount" :min="1" :max="10" :step="1" label color="primary" @update:model-value="store.settings.default_number_of_tabs2 = $event" />
          </div>
          <div class="col-4">
            <q-toggle :model-value="fullscreen" :label="store.t('Fullscreen')" @update:model-value="setFullscreen" />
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
          <div class="col-12">
            <div class="text-caption q-mb-xs">{{ store.t('Verse Comparison') }}</div>
            <q-option-group
              v-model="store.settings.verse_comparison_mode"
              :options="[
                { label: store.t('Default'), value: 'default' },
                { label: store.t('Custom'), value: 'custom' },
              ]"
              inline
              dense
            />
            <q-select
              v-if="store.settings.verse_comparison_mode === 'custom'"
              :model-value="store.settings.verse_comparison_bibles || []"
              :options="store.resources.bibles"
              multiple
              use-chips
              outlined
              dense
              :label="store.t('Comparison Versions')"
              @update:model-value="store.settings.verse_comparison_bibles = $event"
            />
          </div>
          <div class="col-12">
            <div class="text-caption q-mb-xs">{{ store.t('Chapter Comparison') }}</div>
            <q-option-group
              v-model="store.settings.chapter_comparison_mode"
              :options="[
                { label: store.t('Default'), value: 'default' },
                { label: store.t('Custom'), value: 'custom' },
              ]"
              inline
              dense
            />
            <q-select
              v-if="store.settings.chapter_comparison_mode === 'custom'"
              :model-value="store.settings.chapter_comparison_bibles || []"
              :options="store.resources.bibles"
              multiple
              use-chips
              outlined
              dense
              :label="store.t('Comparison Versions')"
              @update:model-value="store.settings.chapter_comparison_bibles = $event"
            />
          </div>
          <div class="col-12">
            <q-select
              :model-value="store.settings.favorite_commentaries || []"
              :options="commentaryOptions"
              emit-value
              map-options
              multiple
              use-chips
              outlined
              dense
              :max-values="3"
              :label="store.t('Favorite commentaries')"
              :hint="store.t('Up to 3. Leave empty for AI, Cambridge, and the Biblical Illustrator.')"
              @update:model-value="store.settings.favorite_commentaries = $event"
            />
          </div>
          <div class="col-6">
            <q-select v-model="store.settings.hebrew_lexicon" :options="store.resources.lexicons" outlined dense :label="store.t('Hebrew Lexicon')" />
          </div>
          <div class="col-6">
            <q-select v-model="store.settings.greek_lexicon" :options="store.resources.lexicons" outlined dense :label="store.t('Greek Lexicon')" />
          </div>
          <div class="col-6">
            <q-select v-model="store.settings.opb_ot_trans1" :options="store.resources.clauses" outlined dense :label="store.t('OPB OT Translation 1')" />
          </div>
          <div class="col-6">
            <q-select v-model="store.settings.opb_ot_trans2" :options="store.resources.clauses" outlined dense :label="store.t('OPB OT Translation 2')" />
          </div>
          <div class="col-6">
            <q-select v-model="store.settings.opb_nt_trans1" :options="store.resources.clauses" outlined dense :label="store.t('OPB NT Translation 1')" />
          </div>
          <div class="col-6">
            <q-select v-model="store.settings.opb_nt_trans2" :options="store.resources.clauses" outlined dense :label="store.t('OPB NT Translation 2')" />
          </div>
          <div class="col-6">
            <q-select v-model="store.settings.odb_ot_trans" :options="translationBibles" outlined dense :label="store.t('ODB OT Translation')" />
          </div>
          <div class="col-6">
            <q-select v-model="store.settings.odb_nt_trans" :options="translationBibles" outlined dense :label="store.t('ODB NT Translation')" />
          </div>
        </div>

        <q-separator />
        <div class="text-subtitle2">{{ store.t('Semantic Searches') }}</div>
        <div class="text-caption text-grey-7">{{ store.t('How many closest articles or verses to keep when a search ranks by meaning.') }}</div>
        <div>
          <div class="text-caption">{{ store.t('Similar articles') }}: {{ store.settings.top_similar_entries || 5 }}</div>
          <q-slider
            :model-value="store.settings.top_similar_entries || 5"
            :min="3"
            :max="30"
            :step="1"
            label
            color="primary"
            @update:model-value="store.settings.top_similar_entries = $event"
          />
        </div>
        <div>
          <div class="text-caption">{{ store.t('Similar verses') }}: {{ store.settings.top_similar_verses || 20 }}</div>
          <q-slider
            :model-value="store.settings.top_similar_verses || 20"
            :min="5"
            :max="100"
            :step="1"
            label
            color="primary"
            @update:model-value="store.settings.top_similar_verses = $event"
          />
        </div>

        <q-separator />
        <div class="text-subtitle2">{{ store.t('BibleMate Agents') }}</div>
        <div class="text-caption text-grey-7">
          {{ store.t('Agents run through the signed-in Antigravity, Claude Code, Grok Build, or Codex CLI. Choose the CLI, a persona, and a skill in the Agents panel. No API key is used.') }}
        </div>

        <q-separator />
        <div class="text-subtitle2">{{ store.t('Data & Local HTTP API') }}</div>
        <q-toggle v-model="store.settings.check_library_on_launch" :label="store.t('Check for library updates at launch')" />
        <q-toggle v-model="store.settings.check_app_on_launch" :label="store.t('Check for app updates at launch')" />
        <div class="row q-gutter-sm">
          <q-btn outline no-caps color="secondary" :label="store.t('Check for library updates')" @click="store.askLibrary()" />
          <q-btn outline no-caps color="secondary" :label="store.t('Check for app updates')" @click="store.askAppUpdate()" />
          <q-btn outline no-caps color="primary" :label="store.t('More Bible audio')" @click="openAudio" />
        </div>
        <q-input v-model="store.settings.data_dir_override" outlined dense :label="store.t('Custom Data Folder (leave blank for ~/biblemate/data)')" />
        <div class="row items-center q-gutter-md">
          <q-toggle v-model="store.settings.enable_local_http_api" :label="store.t('Enable Local HTTP API (restart required)')" />
          <q-input v-model.number="store.settings.http_port" type="number" outlined dense :label="store.t('Port')" style="width: 110px" />
        </div>
      </q-card-section>

      <q-separator />
      <q-card-actions align="right">
        <q-btn flat :label="store.t('Rescan Data')" color="secondary" @click="store.rescanResources()" />
        <q-space />
        <q-btn flat :label="store.t('Cancel')" @click="cancel" />
        <q-btn color="primary" :label="store.t('Save')" @click="saveAndClose" />
      </q-card-actions>
    </q-card>
  </q-dialog>

  <q-dialog v-model="audioOpen">
    <q-card style="min-width: 360px; max-width: 520px">
      <q-card-section class="text-h6">{{ store.t('More Bible audio') }}</q-card-section>
      <q-card-section class="q-pt-none text-body2">
        {{ store.t('NET, OHGB, BHS5, and OGNT are installed automatically. Choosing another recording replaces the audio already installed for that Bible.') }}
      </q-card-section>
      <q-card-section>
        <q-select v-model="audioLabel" :options="audioOptions" emit-value map-options outlined dense :label="store.t('Bible Audio')" />
      </q-card-section>
      <q-card-actions align="right">
        <q-btn flat no-caps :label="store.t('Cancel')" v-close-popup />
        <q-btn color="primary" no-caps :label="store.t('Download')" :disable="!audioLabel" @click="downloadAudio" />
      </q-card-actions>
    </q-card>
  </q-dialog>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useQuasar } from 'quasar'
import { callGo } from '../../bridge/wails'
import { useAppStore } from '../../stores/appStore'
const store = useAppStore()
const $q = useQuasar()
const fullscreen = ref(false)
const audioOpen = ref(false)
const audioLabel = ref('')
const audioOptions = ref<{ label: string; value: string }[]>([])

async function openAudio() {
  const rows = (await callGo<{ label: string; installed: boolean }[]>('ListBibleAudio')) || []
  audioOptions.value = rows.map((row) => ({
    label: row.installed ? `${row.label} ✓` : row.label,
    value: row.label,
  }))
  audioOpen.value = true
}

function downloadAudio() {
  const label = audioLabel.value
  audioOpen.value = false
  if (label) store.askAudio(label)
}
let snapshot: Record<string, any> | null = null
let saving = false

const originalModes = new Set(['ORB', 'OIB', 'OPB', 'ODB', 'OLB'])
const translationBibles = computed(() => (store.resources.bibles || []).filter((name) => !originalModes.has(name)))
const commentaryOptions = computed(() => (store.resources.commentaries || []).map((code) => {
  const name = store.resources.commentary_names?.[code]
  return { label: name && name !== code ? `${code} — ${name}` : code, value: code }
}))

function tabCount(raw: unknown) {
  const n = Number(raw)
  if (!Number.isFinite(n) || n <= 0) return 3
  return Math.min(10, Math.max(1, Math.round(n)))
}
const bibleTabCount = computed(() => tabCount(store.settings.default_number_of_tabs1))
const toolTabCount = computed(() => tabCount(store.settings.default_number_of_tabs2))

const fontSize = computed(() => {
  const n = Number(store.settings.font_size)
  if (!n) return 100
  return Math.min(200, Math.max(50, n))
})

function colorValue(key: string, fallback: string) {
  const value = String(store.settings[key] || '').trim()
  return value || fallback
}

function restore() {
  if (!snapshot) return
  const next = JSON.parse(JSON.stringify(snapshot)) as Record<string, any>
  for (const key of Object.keys(store.settings)) {
    if (!(key in next)) delete store.settings[key]
  }
  Object.assign(store.settings, next)
  store.applyTheme()
}

watch(
  () => store.settingsDialogOpen,
  (open) => {
    if (open) snapshot = JSON.parse(JSON.stringify(store.settings))
  },
)

watch(
  () => [
    store.settings.font_size,
    store.settings.primary_color,
    store.settings.secondary_color,
    store.settings.negative_color,
    store.settings.dark_mode,
  ],
  () => {
    if (store.settingsDialogOpen) store.applyTheme()
  },
)

function cancel() {
  store.settingsDialogOpen = false
}

function onHide() {
  if (saving) {
    saving = false
    return
  }
  restore()
}

async function setFullscreen(on: boolean) {
  fullscreen.value = on
  await callGo('SetFullscreen', on)
}

async function saveAndClose() {
  saving = true
  try {
    store.ensureDefaultTabs()
    await store.saveSettings()
    snapshot = JSON.parse(JSON.stringify(store.settings))
    store.settingsDialogOpen = false
    $q.notify({ message: store.t('Saved!'), type: 'positive', timeout: 1500 })
  } catch {
    saving = false
    $q.notify({ message: store.t('Could not save settings'), type: 'negative' })
  }
}
</script>

<style scoped>
.bm-swatch {
  width: 16px;
  height: 16px;
  border-radius: 50%;
  border: 1px solid rgba(128, 128, 128, 0.5);
}
</style>
