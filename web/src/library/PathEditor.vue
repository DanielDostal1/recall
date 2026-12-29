<script setup lang="ts">
import { ref } from 'vue'
import { ArrowDown, ArrowUp, Plus, Trash2, WandSparkles } from '@lucide/vue'
import type { Lesson, Path } from '../types'
import activities from '../activities/registry.json'
import { activityTitle } from '../activities/language'
import { attempts, busy, lessonURL, post, run, tutor, vault } from '../store'
import Dialog from '../components/Dialog.vue'
import LanguagePicker from './LanguagePicker.vue'

const props = defineProps<{ draft: Path }>()
const emit = defineEmits<{ close: [] }>()
const form = ref(props.draft)
const language = ref<InstanceType<typeof LanguagePicker>>()
const instructions = ref('')
const previous = ref<Path>()
function addLesson() {
  form.value.lessons.push({ id: '', title: '', objective: '', reading: '', question: '', tags: [] })
}
function move(index: number, by: number) {
  const steps = form.value.lessons
  steps.splice(index + by, 0, ...steps.splice(index, 1))
}
function studied(l: Lesson) {
  return attempts.value.some(a => a.lesson === l.id) || vault.value.record.discussions?.some(d => d.lesson === l.id)
}
function draftPlan() {
  if (!language.value?.reportValidity()) return
  run('Planning with ' + tutor.value.title + '…', async () => {
    const result = await post<Path>('plan', { path: form.value, instructions: instructions.value }, false)
    previous.value = form.value
    form.value = result
    instructions.value = ''
  })
}
function save() {
  run('Saving path…', async () => {
    const id = await post('path', form.value)
    if (!props.draft.id) location.hash = lessonURL(vault.value.paths.find(p => p.id === id)!.lessons[0].id)
    emit('close')
  })
}
</script>

<template>
  <Dialog :title="draft.id ? 'Edit learning path' : 'New learning path'" wide @close="$emit('close')">
    <form class="stack" @submit.prevent="save">
      <label>Path name<input v-model="form.title" autofocus placeholder="e.g. Databases from scratch" required /></label>
      <LanguagePicker :key="previous ? 'draft' : 'original'" ref="language" v-model="form.language" :disabled="!!busy" />
      <small>Applies to new drafts, exercises and tutor replies. Existing material and history stay as written.</small>
      <label>Learning goal<textarea v-model="form.goal" rows="2" placeholder="What do you want to understand?" required /></label>
      <fieldset>
        <legend>Sources</legend>
        <label v-for="s in vault.sources" :key="s.id" class="row choice">
          <input v-model="form.sources" type="checkbox" :value="s.id" /> {{ s.title }}
        </label>
        <a v-if="!vault.sources.length" href="#/sources" class="text-btn" @click="$emit('close')">Add sources first</a>
      </fieldset>
      <div class="box stack">
        <label>Plan with {{ tutor.title }}
          <input v-model="instructions" placeholder="Optional instructions, e.g. start with a practical example" />
        </label>
        <div class="row wrap">
          <button type="button" class="btn" :disabled="!!busy" @click="draftPlan"><WandSparkles />
            {{ form.lessons.length ? 'Revise draft' : 'Draft path' }}</button>
          <button v-if="previous" type="button" class="text-btn" @click="form = previous; previous = undefined">Undo draft</button>
        </div>
      </div>
      <div class="spread">
        <h3>Lessons</h3><button type="button" class="text-btn" @click="addLesson"><Plus />Add lesson</button>
      </div>
      <div v-for="(l, i) in form.lessons" :key="l.id || i" class="lesson-edit box stack">
        <div class="row">
          <span class="eyebrow">{{ i + 1 }}</span>
          <input v-model="l.title" :aria-label="`Lesson ${i + 1} title`" placeholder="Lesson title" required />
          <button type="button" class="icon" aria-label="Move up" :disabled="!i" @click="move(i, -1)"><ArrowUp /></button>
          <button type="button" class="icon" aria-label="Move down" :disabled="i === form.lessons.length - 1" @click="move(i, 1)"><ArrowDown /></button>
          <button type="button" class="icon" aria-label="Remove lesson" :disabled="studied(l)"
            :title="studied(l) ? 'This lesson has practice history' : 'Remove lesson'" @click="form.lessons.splice(i, 1)"><Trash2 /></button>
        </div>
        <input v-model="l.objective" :aria-label="`Lesson ${i + 1} objective`" placeholder="What should you be able to do?" required />
        <details>
          <summary>Reading, question, activity and tags</summary>
          <div class="stack">
            <label>Reading or source section<textarea v-model="l.reading" rows="4" placeholder="Markdown supported" /></label>
            <label>Teach-back question<textarea v-model="l.question" rows="3" placeholder="Leave blank for a general teach-back" /></label>
            <label>Model answer for self-check
              <textarea v-model="l.check" rows="3" placeholder="Optional · Explain how to solve this question" />
            </label>
            <label>Activity
              <select v-model="l.activity">
                <option :value="undefined">None</option>
                <option v-for="(_, id) in activities" :key="id" :value="id">{{ activityTitle(id, form.language) }}</option>
              </select>
              <small>{{ l.activity ? activities[l.activity].use : 'Only add one if it helps test a prediction or locate a place.' }}</small>
            </label>
            <label>Related topics<input :value="l.tags.join(', ')" placeholder="Comma-separated tags"
              @change="l.tags = ($event.target as HTMLInputElement).value.split(',').map(s => s.trim()).filter(Boolean)" /></label>
          </div>
        </details>
      </div>
      <div class="actions">
        <button type="button" class="btn" @click="$emit('close')">Cancel</button>
        <button class="btn primary" :disabled="!!busy || !form.lessons.length">Save path</button>
      </div>
    </form>
  </Dialog>
</template>

<style scoped>
small { font-weight: normal }
</style>
