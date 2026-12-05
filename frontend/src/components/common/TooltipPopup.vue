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
import { tooltipState, keepTooltipOpen, scheduleTooltipHide } from '../../composables/useTooltip'
</script>
