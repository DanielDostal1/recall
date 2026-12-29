<script setup lang="ts">
import { computed, ref } from 'vue'
import { ArrowLeft, ArrowRight, BookOpen, Check, ChevronDown, CopyCheck, Layers, MessagesSquare, MousePointer2, Users } from '@lucide/vue'
import { busy, labels, lesson, lessonURL, mode, path, post, reviewing, run, sourceOpen, tutor, vault } from '../store'
import Activity from '../activities/Activity.vue'
import { activityTitle } from '../activities/language'
import Avatar from '../components/Avatar.vue'
import Dialog from '../components/Dialog.vue'
import Markdown from '../components/Markdown.vue'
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
    <div :lang="path.language" dir="auto"><h1>{{ lesson.title }}</h1><p>{{ lesson.objective }}</p></div>
    <button class="btn" @click="sourceOpen = true"><BookOpen />View source</button>
  </div>
  <nav class="tabs row study-tabs" aria-label="Practice mode">
    <a v-if="lesson.reading" class="row" :href="lessonURL(lesson.id, 'read')"
      :aria-current="mode === 'read' ? 'page' : undefined"><BookOpen />Read</a>
    <a v-if="lesson.activity" class="row" :href="lessonURL(lesson.id, 'activity')"
      :aria-current="mode === 'activity' ? 'page' : undefined"><MousePointer2 />Activity</a>
    <a v-for="(icon, id) in modes" :key="id" :href="lessonURL(lesson.id, id)"
      class="row" :aria-current="id === mode ? 'page' : undefined">
      <component :is="icon" />{{ labels[id] }}
    </a>
  </nav>
  <article v-if="mode === 'read'" class="lesson-reading stack">
    <Markdown class="chapter" :text="lesson.reading" :lang="path.language" dir="auto" />
    <button v-if="path.sources.length" class="btn" @click="sourceOpen = true"><BookOpen />Open attached sources</button>
    <div class="row wrap">
      <a v-if="lesson.activity" class="btn primary lab-btn" :href="lessonURL(lesson.id, 'activity')">
        <MousePointer2 />{{ activityTitle(lesson.activity, path.language) }}<ArrowRight />
      </a>
      <a class="btn" :class="{ primary: !lesson.activity }" :href="lessonURL(lesson.id, 'teach')">Teach it back <ArrowRight /></a>
    </div>
  </article>
  <section v-else-if="mode === 'activity' && lesson.activity" class="lab stack"
    :aria-label="activityTitle(lesson.activity, path.language)">
    <Activity :key="lesson.activity" :id="lesson.activity" :language="path.language" />
    <a class="btn primary" :href="lessonURL(lesson.id, 'teach')">Teach it back <ArrowRight /></a>
  </section>
  <section v-else class="practice">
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
