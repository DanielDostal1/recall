<script setup lang="ts">
import { onMounted, onUnmounted, ref } from 'vue'
import { X } from '@lucide/vue'
import { error } from '../store'
import Notice from './Notice.vue'

defineProps<{ title: string; wide?: boolean; drawer?: boolean }>()
defineEmits<{ close: [] }>()
const element = ref<HTMLDialogElement>()
onMounted(() => { error.value = ''; element.value?.showModal() })
onUnmounted(() => { error.value = '' })
</script>

<template>
  <dialog ref="element" :aria-label="title" :class="{ wide, drawer }"
    @cancel.prevent="$emit('close')" @click.self="$emit('close')">
    <div class="dialog-body">
      <header class="spread">
        <h2>{{ title }}</h2>
        <button class="icon" aria-label="Close dialog" @click="$emit('close')"><X /></button>
      </header>
      <Notice />
      <slot />
    </div>
  </dialog>
</template>
