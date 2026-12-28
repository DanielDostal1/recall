<script setup lang="ts">
import { computed, ref } from 'vue'
import { ArrowLeft, BookOpen, Check, ChevronDown, CopyCheck, Layers, MessagesSquare, Users } from '@lucide/vue'
import { busy, labels, lesson, lessonURL, mode, post, reviewing, run, sourceOpen, tutor, vault } from '../store'
import Avatar from '../components/Avatar.vue'
import Dialog from '../components/Dialog.vue'
import TeachBack from './TeachBack.vue'
import Drill from './Drill.vue'

const choose = ref(false)
const modes = { teach: MessagesSquare, cards: Layers, quiz: CopyCheck }
const key = computed(() => mode.value + (reviewing.value ? '-review' : ''))
function changeTutor(id: string) {
  run('Selecting tutor…', async () => {
    await post('select-tutor', { id })
    choose.value = false
  })
}
</script>

<template>
  <a v-if="reviewing" href="#/review" class="text-btn back"><ArrowLeft />Back to review queue</a>
  <div class="page-head spread">
    <div><h1>{{ lesson.title }}</h1><p>{{ lesson.objective }}</p></div>
    <button class="btn" @click="sourceOpen = true"><BookOpen />View source</button>
  </div>
  <nav class="tabs row" aria-label="Practice mode">
    <a v-for="(icon, id) in modes" :key="id" :href="lessonURL(lesson.id, id)"
      class="row" :aria-current="id === mode ? 'page' : undefined">
      <component :is="icon" />{{ labels[id] }}
    </a>
  </nav>
  <section class="practice">
    <button class="row tutor" aria-label="Switch tutor" @click="choose = true">
      <Avatar :id="tutor.id" /> {{ tutor.title }} <ChevronDown />
    </button>
    <TeachBack v-if="mode === 'teach'" :key="key" />
    <Drill v-else :key="key" />
  </section>
  <Dialog v-if="choose" title="Choose a tutor" @close="choose = false">
    <button v-for="t in vault.tutors" :key="t.id" class="list-row row" :disabled="!!busy" @click="changeTutor(t.id)">
      <Avatar :id="t.id" /><div><strong>{{ t.title }}</strong><p>{{ t.body }}</p></div>
      <Check v-if="t.id === tutor.id" class="end" />
    </button>
    <a class="btn" href="#/tutors"><Users />Manage tutors</a>
  </Dialog>
</template>
