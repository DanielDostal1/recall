<script setup lang="ts">
import { ref, watch } from 'vue'
import { Check, Pencil, Plus } from '@lucide/vue'
import type { Note } from '../types'
import { busy, post, route, run, tutor, vault } from '../store'
import Dialog from '../components/Dialog.vue'
import Avatar from '../components/Avatar.vue'

const form = ref<Note>()
function edit(n?: Note) {
  form.value = n ? { ...n } : { id: '', title: '', body: '' }
}
watch(route, ([,id]) => {
  const t = vault.value.tutors.find(t => t.id === id)
  if (t) edit(t)
}, { immediate: true })
function save() {
  run('Saving profile…', async () => {
    await post('tutor', form.value)
    form.value = undefined
  })
}
</script>

<template>
  <div class="page-head spread">
    <div><h1>Tutors</h1><p>Change your tutor’s teaching style. Your learning history is shared.</p></div>
    <button class="btn primary" @click="edit()"><Plus />New tutor</button>
  </div>
  <div class="list">
    <div v-for="n in vault.tutors" :key="n.id" class="list-row row">
      <Avatar :id="n.id" />
      <div class="grow">
        <strong>{{ n.title }}</strong>
        <p>{{ n.body }}</p>
        <div class="row wrap">
          <span v-if="n.id === tutor.id" class="saved row"><Check />Active tutor</span>
          <button v-else class="btn" :disabled="!!busy" @click="run('Selecting tutor…', () => post('select-tutor', { id: n.id }))">Select</button>
          <button class="text-btn" @click="edit(n)"><Pencil />Edit</button>
        </div>
      </div>
    </div>
  </div>
  <Dialog v-if="form" :title="form.id ? 'Edit tutor' : 'New tutor'" @close="form = undefined">
    <form class="stack" @submit.prevent="save">
      <label>Name<input v-model="form.title" autofocus required /></label>
      <label>Teaching style<textarea v-model="form.body" rows="7" placeholder="How should this tutor help you?" required /></label>
      <button class="btn primary" :disabled="!!busy">Save tutor</button>
    </form>
  </Dialog>
</template>

<style scoped>
.list-row { align-items: start; padding: 22px 4px }
.list-row p { margin: 8px 0 16px }
</style>
