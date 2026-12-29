<script lang="ts">
import { defineAsyncComponent, onErrorCaptured, ref, type Component } from 'vue'
import type { ActivityID } from './language'

const atlas = defineAsyncComponent(() => import('./Atlas.vue'))
const components = {
  projectile: defineAsyncComponent(() => import('./Projectile.vue')),
  'moon-phases': defineAsyncComponent(() => import('./MoonPhases.vue')),
  circulation: defineAsyncComponent(() => import('./Circulation.vue')),
  'oxygen-body': defineAsyncComponent(() => import('./OxygenBody.vue')),
  'base-rates': defineAsyncComponent(() => import('./BaseRates.vue')),
  europe: atlas,
  'world-atlas': atlas,
  'manila-1734': defineAsyncComponent(() => import('./Manila.vue')),
  'saint-domingue': defineAsyncComponent(() => import('./SaintDomingue.vue')),
  'half-life': defineAsyncComponent(() => import('./HalfLife.vue')),
  'earth-interior': defineAsyncComponent(() => import('./EarthInterior.vue')),
  telescope: defineAsyncComponent(() => import('./Telescope.vue')),
} satisfies Record<ActivityID, Component>
</script>

<script setup lang="ts">
defineProps<{ id: ActivityID; language?: string }>()
const failed = ref(false)
onErrorCaptured(() => {
  failed.value = true
  return false
})
</script>

<template>
  <p v-if="failed" role="alert">Could not open this activity. Refresh the page to retry, or continue with the lesson.</p>
  <component v-else :is="components[id]" :language="language" v-bind="id === 'europe' ? { europe: true } : {}" />
</template>
