<template>
  <div class="column full-height no-wrap">
    <div class="row items-center q-gutter-xs q-pa-xs">
      <q-input
        v-model="query"
        dense
        outlined
        class="col"
        :placeholder="store.t('Search for location(s) or verse reference(s)')"
        @keyup.enter="search(false)"
        @keyup.up="restoreLast"
      >
        <template #append>
          <q-btn flat dense round size="sm" icon="history" :title="store.t('Restore last entry')" @click="restoreLast" />
        </template>
      </q-input>
      <q-btn color="primary" dense icon="search" :loading="loading" :title="store.t('Add to the map')" @click="search(false)" />
      <q-btn flat dense no-caps icon="public" :label="store.t('All')" :title="store.t('Show every mapped place')" :disable="!catalog.length" @click="showAll" />
      <q-btn flat dense round icon="clear" :title="store.t('Clear markers')" :disable="!places.length" @click="clearPlaces" />
      <q-btn flat dense round icon="center_focus_strong" :title="store.t('Fit markers')" @click="fit" />
      <q-btn flat dense round icon="route" :title="store.t('Draw a journey from these places')" @click="openJourney" />
    </div>
    <div class="row items-center q-gutter-xs q-px-xs q-pb-xs">
      <q-select
        v-model="fromId"
        :options="fromOptions"
        emit-value
        map-options
        use-input
        input-debounce="0"
        dense
        outlined
        options-dense
        virtual-scroll
        :label="store.t('From')"
        class="bm-one-line"
        style="min-width: 180px"
        @filter="filterFrom"
      />
      <q-select
        v-model="toId"
        :options="toOptions"
        emit-value
        map-options
        use-input
        input-debounce="0"
        dense
        outlined
        options-dense
        virtual-scroll
        :label="store.t('To')"
        class="bm-one-line"
        style="min-width: 180px"
        @filter="filterTo"
      />
      <q-btn-toggle v-model="unit" dense no-caps toggle-color="primary" :options="[{ label: store.t('km'), value: 'km' }, { label: store.t('miles'), value: 'mi' }]" />
      <div class="text-subtitle2 text-secondary">{{ distanceLabel }}</div>
    </div>
    <div ref="mapEl" class="col bm-leaflet" />
    <q-virtual-scroll v-if="places.length" style="height: 120px" :items="places" v-slot="{ item: p }">
      <q-item :key="p.id" dense clickable @click="focus(p)">
        <q-item-section>
          <q-item-label>{{ p.name }}</q-item-label>
          <q-item-label caption>{{ p.id }} · {{ p.lat.toFixed(3) }}, {{ p.lng.toFixed(3) }}</q-item-label>
        </q-item-section>
        <q-item-section side>
          <q-btn flat dense no-caps :label="store.t('Article')" @click.stop="openArticle(p)" />
        </q-item-section>
      </q-item>
    </q-virtual-scroll>
  </div>
</template>

<script setup lang="ts">
import { computed, nextTick, onMounted, onUnmounted, ref, watch } from 'vue'
import { useQuasar } from 'quasar'
import L from 'leaflet'
import 'leaflet/dist/leaflet.css'
import { callGo } from '../../bridge/wails'
import { TabItem, useAppStore } from '../../stores/appStore'

interface Place {
  id: string
  name: string
  lat: number
  lng: number
}

const props = defineProps<{ tab: TabItem }>()
const store = useAppStore()
const $q = useQuasar()
const query = ref(props.tab.query || '')
const lastQuery = ref('')
const places = ref<Place[]>([])
const loading = ref(false)
const fromId = ref('')
const toId = ref('')
const catalog = ref<Place[]>([])
const fromOptions = ref<{ label: string; value: string }[]>([])
const toOptions = ref<{ label: string; value: string }[]>([])
const unit = ref<'km' | 'mi'>('km')
const mapEl = ref<HTMLElement | null>(null)
let map: L.Map | null = null
let layer: L.LayerGroup | null = null
let route: L.Polyline | null = null

function catalogOptions(needle: string, selected: string) {
  const q = needle.trim().toLowerCase()
  let rows = catalog.value
  if (q) rows = rows.filter((p) => p.name.toLowerCase().includes(q) || p.id.toLowerCase().includes(q))
  const opts = rows.map((p) => ({ label: p.name, value: p.id }))
  if (selected && !opts.some((o) => o.value === selected)) {
    const place = catalog.value.find((p) => p.id === selected)
    if (place) opts.unshift({ label: place.name, value: place.id })
  }
  return opts
}

function filterFrom(val: string, update: (fn: () => void) => void) {
  update(() => {
    fromOptions.value = catalogOptions(val, fromId.value)
  })
}

function filterTo(val: string, update: (fn: () => void) => void) {
  update(() => {
    toOptions.value = catalogOptions(val, toId.value)
  })
}

function ensureOnMap(id: string) {
  if (!id || places.value.some((p) => p.id === id)) return
  const place = catalog.value.find((p) => p.id === id)
  if (place) places.value = [...places.value, place]
}

function placeById(id: string) {
  return places.value.find((p) => p.id === id) || catalog.value.find((p) => p.id === id)
}

const distanceLabel = computed(() => {
  if ((fromId.value && !toId.value) || (!fromId.value && toId.value)) return store.t('Select one more')
  const a = placeById(fromId.value)
  const b = placeById(toId.value)
  if (!a || !b) return store.t('Distance')
  const km = haversine(a.lat, a.lng, b.lat, b.lng)
  return unit.value === 'mi' ? `${(km * 0.621371).toFixed(2)} ${store.t('miles')}` : `${km.toFixed(2)} ${store.t('km')}`
})

function haversine(lat1: number, lon1: number, lat2: number, lon2: number) {
  const r = 6371
  const dLat = ((lat2 - lat1) * Math.PI) / 180
  const dLon = ((lon2 - lon1) * Math.PI) / 180
  const s1 = Math.sin(dLat / 2)
  const s2 = Math.sin(dLon / 2)
  const h = s1 * s1 + Math.cos((lat1 * Math.PI) / 180) * Math.cos((lat2 * Math.PI) / 180) * s2 * s2
  return 2 * r * Math.asin(Math.min(1, Math.sqrt(h)))
}

function pin() {
  return L.divIcon({
    className: 'bm-map-pin',
    html: '<span></span>',
    iconSize: [14, 14],
    iconAnchor: [7, 7],
  })
}

function restoreLast() {
  if (!query.value.trim() && lastQuery.value) query.value = lastQuery.value
}

async function search(replace = false) {
  const q = query.value.trim()
  if (!q) return
  lastQuery.value = q
  loading.value = true
  try {
    const found = (await callGo<Place[]>('SearchMapLocations', q)) || []
    if (!found.length) {
      $q.notify({ message: store.t('Location not found'), type: 'warning' })
      return
    }
    if (replace) {
      places.value = found
    } else {
      const seen = new Set(places.value.map((p) => p.id))
      const added = found.filter((p) => !seen.has(p.id))
      if (!added.length) {
        $q.notify({ message: store.t('Those places are already on the map'), type: 'info' })
      } else {
        places.value = [...places.value, ...added]
        $q.notify({ message: `${added.length} ${store.t('locations found')}`, type: 'positive' })
      }
    }
    const parts = q.split(/[,;]/).map((part) => part.trim()).filter(Boolean)
    if (/^BL\d/i.test(q) && parts.length === 2 && found.length === 2) {
      fromId.value = found[0].id
      toId.value = found[1].id
    } else if (replace) {
      fromId.value = ''
      toId.value = ''
    }
    await nextTick()
    draw()
  } finally {
    loading.value = false
  }
}

function showAll() {
  if (!catalog.value.length) return
  places.value = [...catalog.value]
  draw()
}

function clearPlaces() {
  places.value = []
  fromId.value = ''
  toId.value = ''
  draw()
}

function draw() {
  if (!map || !layer) return
  layer.clearLayers()
  route?.remove()
  route = null
  const icon = pin()
  for (const p of places.value) {
    const marker = L.marker([p.lat, p.lng], { icon })
    marker.bindTooltip(p.name)
    marker.on('click', () => openArticle(p))
    marker.addTo(layer)
  }
  const from = places.value.find((p) => p.id === fromId.value)
  const to = places.value.find((p) => p.id === toId.value)
  if (from && to && from.id !== to.id) {
    route = L.polyline([[from.lat, from.lng], [to.lat, to.lng]], { color: '#1d4ed8', weight: 3 }).addTo(map)
  }
  fit()
}

function fit() {
  if (!map) return
  if (places.value.length === 0) {
    map.setView([31.777, 35.235], 8)
    return
  }
  if (places.value.length === 1) {
    map.setView([places.value[0].lat, places.value[0].lng], 9)
    return
  }
  const bounds = L.latLngBounds(places.value.map((p) => [p.lat, p.lng] as [number, number]))
  map.fitBounds(bounds.pad(0.2), { maxZoom: 10 })
}

function focus(p: Place) {
  map?.setView([p.lat, p.lng], 10)
  if (!fromId.value) fromId.value = p.id
  else if (fromId.value !== p.id) toId.value = p.id
}

function openJourney() {
  const ids = places.value.map((p) => p.id)
  const query = ids.length ? JSON.stringify({ title: '', ids }) : ''
  store.openInArea2('Journey', { query, label: store.t('Journey Map') }, true)
}

function openArticle(place: Place | string) {
  const id = typeof place === 'string' ? place : place.id
  const name = typeof place === 'string' ? (placeById(place)?.name || place) : (place.name || place.id)
  store.openInArea2('Locations', { query: id, label: name }, true)
}

onMounted(async () => {
  catalog.value = (await callGo<Place[]>('ListMapPlaces')) || []
  fromOptions.value = catalogOptions('', '')
  toOptions.value = catalogOptions('', '')
  await nextTick()
  if (!mapEl.value) return
  map = L.map(mapEl.value, { center: [31.777, 35.235], zoom: 8 })
  L.tileLayer('https://{s}.tile.openstreetmap.org/{z}/{x}/{y}.png', {
    attribution: '&copy; OpenStreetMap',
    maxZoom: 18,
  }).addTo(map)
  layer = L.layerGroup().addTo(map)
  if (query.value) await search(true)
  setTimeout(() => map?.invalidateSize(), 200)
})

onUnmounted(() => {
  map?.remove()
  map = null
})

watch(() => props.tab.query, (q) => {
  if (q && q !== query.value) {
    query.value = q
    search(true)
  }
})
watch([fromId, toId], () => {
  fromOptions.value = catalogOptions('', fromId.value)
  toOptions.value = catalogOptions('', toId.value)
  ensureOnMap(fromId.value)
  ensureOnMap(toId.value)
  draw()
})
</script>

<style scoped>
.bm-leaflet {
  min-height: 240px;
  z-index: 0;
}
:global(.bm-map-pin span) {
  display: block;
  width: 14px;
  height: 14px;
  border-radius: 50%;
  background: #c0392b;
  border: 2px solid #fff;
  box-shadow: 0 1px 4px rgba(0, 0, 0, 0.45);
}
</style>
