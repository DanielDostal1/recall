<script setup lang="ts">
import { AlertCircle, LoaderCircle, X } from '@lucide/vue'
import { busy, cancel, error } from '../store'
</script>

<template>
  <div v-if="busy || error" class="notice row" :class="{ problem: error }" role="status">
    <AlertCircle v-if="error" /><LoaderCircle v-else class="spin" />
    <span>{{ error || busy }}</span>
    <button v-if="error" class="icon" aria-label="Dismiss error" @click="error = ''"><X /></button>
    <button v-else class="text-btn" @click="cancel">Cancel</button>
  </div>
</template>
