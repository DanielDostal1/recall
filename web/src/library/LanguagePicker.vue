<script setup lang="ts">
import { ref } from 'vue'

const props = defineProps<{ modelValue?: string; required?: boolean; disabled?: boolean }>()
const emit = defineEmits<{ 'update:modelValue': [value: string] }>()
const names = new Intl.DisplayNames('en', { type: 'language' })
const choices = ['cs', 'sk', 'en', 'de', 'es', 'fr', 'it', 'pl', 'pt', 'uk', 'hu', 'nl', 'sv', 'fi',
  'el', 'ro', 'ru', 'tr', 'ar', 'he', 'hi', 'id', 'ja', 'ko', 'zh']
const other = ref(!!props.modelValue && !choices.includes(props.modelValue))
const custom = ref<HTMLInputElement>()
defineExpose({ reportValidity: () => custom.value?.reportValidity() ?? true })

function choose(event: Event) {
  const code = (event.target as HTMLSelectElement).value
  other.value = code === 'other'
  emit('update:modelValue', other.value ? '' : code)
}
</script>

<template>
  <div>
    <label>Course language
      <select :value="other ? 'other' : modelValue || ''" :disabled="disabled" @change="choose">
        <option v-if="!required" value="">Match my prompt</option>
        <option v-for="code in choices" :key="code" :value="code">
          {{ code === 'cs' ? 'Čeština · Czech' : code === 'sk' ? 'Slovenčina · Slovak' : names.of(code) }}
        </option>
        <option value="other">Other language…</option>
      </select>
    </label>
    <label v-if="other" class="custom">Language code
      <input ref="custom" :value="modelValue" required pattern="[a-z]{2,3}(-[A-Z]{2})?" maxlength="6" placeholder="e.g. pt-BR"
        :disabled="disabled" title="Two or three lowercase letters, optionally followed by a region such as -BR"
        @input="emit('update:modelValue', ($event.target as HTMLInputElement).value)" />
    </label>
  </div>
</template>

<style scoped>
.custom { display: block; margin-top: 10px }
</style>
