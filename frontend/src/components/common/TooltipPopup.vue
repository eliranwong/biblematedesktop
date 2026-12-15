<template>
  <div
    v-if="tooltipState.visible"
    class="tooltip-content bm-word-tooltip"
    :style="{ top: tooltipState.top + 'px', left: tooltipState.left + 'px', visibility: tooltipState.placed ? 'visible' : 'hidden' }"
    @mouseenter="keepTooltipOpen"
    @mouseleave="scheduleTooltipHide"
  >
    <div v-html="tooltipState.html" />
  </div>
</template>

<script setup lang="ts">
import { nextTick, watch } from 'vue'
import { attachAudioRateMenus, savedAudioRate } from '../../composables/audioRate'
import { tooltipState, keepTooltipOpen, scheduleTooltipHide } from '../../composables/useTooltip'
import { useAppStore } from '../../stores/appStore'

const store = useAppStore()

function rememberRate(rate: number) {
  store.settings.media_rate = rate
  store.saveSettings()
}

watch(
  () => [tooltipState.value.visible, tooltipState.value.html] as const,
  async ([visible]) => {
    if (!visible) return
    await nextTick()
    const root = document.querySelector('.bm-word-tooltip')
    attachAudioRateMenus(root, savedAudioRate(store.settings.media_rate), rememberRate, store.t('Playback Speed'))
  },
)
</script>
