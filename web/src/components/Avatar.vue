<script setup lang="ts">
defineProps<{ id?: string }>()
</script>

<template>
  <svg class="avatar" :class="id" aria-hidden="true" viewBox="0 0 28 28" fill="currentColor">
    <path d="M12 2h4v4h-4zM5 7h18v2h2v4h2v7h-3v3h-4v3h-3v-3h-6v3H8v-3H4v-3H1v-7h2V9h2z"/>
    <rect x="6" y="11" width="16" height="9" rx="3" fill="#181722"/>
    <path d="M9 13h3v4H9zm7 0h3v4h-3z" fill="#f3f2ff"/>
  </svg>
</template>

<style scoped>
.avatar { width: 28px; height: 28px; color: var(--accent) }
.trace { color: var(--teal) }
.wren { color: #ffb87d }
</style>
