<script setup lang="ts">
import { allLessons, attempts, date, historyOpen, labels, lessonURL } from '../store'
import Dialog from '../components/Dialog.vue'
import Markdown from '../components/Markdown.vue'
</script>

<template>
  <Dialog drawer title="Practice history" @close="historyOpen = false">
    <p v-if="!attempts.length">Your explanations, quiz results and card ratings will appear here after you practice.</p>
    <details v-for="a in [...attempts].reverse()" :key="a.id">
      <summary>{{ allLessons.find(l => l.id === a.lesson)?.title }}
          <small>{{ date(a.date) }} · {{ labels[a.mode] }} ·
            {{ a.mode === 'teach' && !a.tutor ? 'Self-rated ' : '' }}{{ a.rating || (a.answer ? 'Feedback pending' : 'Follow-up') }}
          </small>
      </summary>
      <div class="stack">
        <Markdown :text="a.question" />
        <div v-if="a.answer" class="box verbatim">{{ a.answer }}</div>
        <h3 v-if="a.mode === 'teach' && !a.tutor">Model answer</h3>
        <Markdown v-if="a.feedback" :text="a.feedback" />
        <a :href="lessonURL(a.lesson, a.mode)" class="btn" @click="historyOpen = false">Open lesson</a>
      </div>
    </details>
  </Dialog>
</template>
