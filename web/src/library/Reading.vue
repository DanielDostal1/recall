<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { ArrowUp, BookOpen, ExternalLink, MessagesSquare, Pencil } from '@lucide/vue'
import { busy, editPath, get, lesson, path, post, run, sourceOpen, tutor, vault } from '../store'
import type { Note } from '../types'
import Dialog from '../components/Dialog.vue'
import Markdown from '../components/Markdown.vue'

const notes = ref<Note[]>([])
const discussing = ref(false)
const question = ref('')
const messages = computed(() => vault.value.record.discussions?.filter(d => d.lesson === lesson.value.id) ?? [])
function ask() {
  run('Asking ' + tutor.value.title + '…', async () => {
    await post('discuss', { id: lesson.value.id, question: question.value })
    question.value = ''
  })
}
onMounted(() => {
  if (!path.value.sources.length) return
  run('Reading sources…', async () => {
    notes.value = await Promise.all(path.value.sources.map(id => get<Note>('source/' + id)))
  })
})
</script>

<template>
  <Dialog drawer title="Lesson sources" @close="sourceOpen = false">
    <nav class="tabs row" aria-label="Lesson help">
      <button class="row" :aria-current="!discussing ? 'page' : undefined" @click="discussing = false"><BookOpen />Reading</button>
      <button class="row" :aria-current="discussing ? 'page' : undefined" @click="discussing = true"><MessagesSquare />Ask {{ tutor.title }}</button>
    </nav>
    <div v-if="discussing" class="stack">
      <form class="stack" @submit.prevent="ask">
        <label>Question about {{ lesson.title }}
          <textarea v-model="question" :lang="path.language" dir="auto" placeholder="What would you like to understand better?" rows="3" required />
        </label>
        <button class="btn primary" :disabled="!!busy || !question.trim()">Ask tutor <ArrowUp /></button>
      </form>
      <section v-for="(message, index) in [...messages].reverse()" :key="index" class="stack">
        <div class="box verbatim" dir="auto">{{ message.question }}</div>
        <strong>{{ vault.tutors.find(t => t.id === message.tutor)?.title }}</strong>
        <Markdown :text="message.reply" :lang="path.language" dir="auto" />
      </section>
    </div>
    <section v-else class="stack">
      <h2 :lang="path.language" dir="auto">{{ lesson.title }}</h2>
      <Markdown :text="lesson.reading || lesson.objective" :lang="path.language" dir="auto" />
      <p v-if="!path.sources.length && !lesson.reading">Add notes or a document in Sources and attach it to this path.</p>
      <button class="text-btn" @click="sourceOpen = false; editPath(path)"><Pencil />Edit path</button>
      <section v-for="n in notes" :key="n.id" class="reading">
        <h2>{{ n.title }}</h2>
        <a v-if="vault.sources.find(s => s.id === n.id)?.pdf" class="btn" :href="'/api/pdf/' + n.id" target="_blank">
          <ExternalLink />Original PDF
        </a>
        <Markdown :text="n.body" />
      </section>
    </section>
  </Dialog>
</template>

<style scoped>
.reading { margin-top: 24px; padding-top: 24px; border-top: 1px solid var(--border) }
.reading h2, .reading .btn { margin-bottom: 16px }
</style>
