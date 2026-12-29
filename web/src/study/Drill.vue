<script setup lang="ts">
import { computed, ref } from 'vue'
import { ArrowRight, Check, Plus, RotateCcw, X } from '@lucide/vue'
import { attempts, busy, lesson, mode, path, post, reviewing, route, run } from '../store'
import Markdown from '../components/Markdown.vue'

const cards = mode.value === 'cards'
const id = lesson.value.id
const items = computed(() => cards ? lesson.value.cards ?? [] : lesson.value.quiz ?? [])
const prior = attempts.value.filter(a => a.lesson === id && a.mode === mode.value && !a.review)
const resume = (prior.at(-1)?.index ?? -1) + 1
const index = ref(reviewing.value ? Number(route.value[4]) : resume < items.value.length ? resume : 0)
const question = computed(() => items.value[index.value])
const quiz = computed(() => lesson.value.quiz?.[index.value])
const revealed = ref(false)
const choice = ref<number>()
const score = ref(index.value ? prior.slice(-index.value).filter(a => a.rating === 'good').length : 0)
const finished = ref(false)
const ratings = ['again', 'hard', 'good', 'easy']
function generate() {
  run('Creating cards and quiz questions…', async () => {
    await post('exercises', { id })
    if (finished.value) {
      finished.value = false
      revealed.value = false
      choice.value = undefined
    }
  })
}
function advance() {
  if (reviewing.value) {
    location.hash = '#/review'
    return
  }
  index.value++
  finished.value = index.value >= items.value.length
  revealed.value = false
  choice.value = undefined
}
function save(rating?: string) {
  run('Saving practice…', async () => {
    await post('answer', { mode: cards ? 'cards' : 'quiz', lesson: id, index: index.value,
      choice: choice.value, rating, review: reviewing.value })
    if (cards) advance()
    else {
      revealed.value = true
      if (choice.value === quiz.value?.correct) score.value++
    }
  })
}
</script>

<template>
  <button class="text-btn practice-action" :disabled="!!busy" @click="generate"><Plus />Generate exercises</button>
  <div v-if="!items.length" class="empty">
    <h2>Practice this lesson</h2>
    <p>Create a set of flashcards and a quiz from the lesson and its sources.</p>
    <button class="btn primary" :disabled="!!busy" @click="generate">Create practice set</button>
  </div>
  <div v-else-if="finished || !question" class="empty">
    <h2>{{ cards ? 'Deck complete' : `${score} of ${items.length} correct` }}</h2>
    <p>Your responses are saved. Find upcoming practice in the review queue.</p>
    <button class="btn" @click="index = 0; score = 0; finished = false"><RotateCcw />Practice again</button>
    <a class="btn primary" href="#/review">Review queue</a>
  </div>
  <div v-else class="drill stack">
    <span class="eyebrow">{{ cards ? 'Card' : 'Question' }} {{ index + 1 }} / {{ items.length }}</span>
    <Markdown class="question" :text="question.question" :lang="path.language" dir="auto" />
    <template v-if="cards">
      <button v-if="!revealed" class="btn primary" @click="revealed = true">Reveal answer</button>
      <template v-else>
        <Markdown class="box" :text="lesson.cards![index].answer" :lang="path.language" dir="auto" />
        <h3>How well did you remember it?</h3>
        <div class="row wrap">
          <button v-for="r in ratings" :key="r" class="btn rating" :disabled="!!busy" @click="save(r)">{{ r }}</button>
        </div>
      </template>
    </template>
    <template v-else-if="quiz">
      <button v-for="(option, i) in quiz.choices" :key="i" :disabled="revealed || !!busy"
        class="option row" :aria-pressed="choice === i"
        :class="{ correct: revealed && i === quiz.correct, wrong: revealed && choice === i && i !== quiz.correct }"
        @click="choice = i">
        <kbd>{{ String.fromCharCode(65 + i) }}</kbd><span :lang="path.language" dir="auto">{{ option }}</span>
        <Check v-if="revealed && i === quiz.correct" class="end" />
        <X v-else-if="revealed && choice === i" class="end" />
      </button>
      <button v-if="!revealed" class="btn primary" :disabled="choice === undefined || !!busy" @click="save()">Check answer</button>
      <template v-else>
        <h3>{{ choice === quiz.correct ? 'Correct' : 'Not quite' }}</h3>
        <Markdown :text="quiz.explanation" :lang="path.language" dir="auto" />
        <button class="btn primary" @click="advance">
          {{ reviewing ? 'Review queue' : index + 1 === items.length ? 'See results' : 'Next question' }} <ArrowRight />
        </button>
      </template>
    </template>
  </div>
</template>

<style scoped>
.drill { margin-top: 24px }
.drill .question { margin: 0 0 8px; font-size: 19px }
.option { width: 100%; padding: 14px; border: 1px solid var(--border); border-radius: 8px; text-align: left; gap: 14px }
.option:hover:not(:disabled), .option[aria-pressed="true"] { border-color: var(--accent); background: var(--tint) }
.option:disabled { opacity: 1 }
.option.correct { color: var(--teal); border-color: currentColor }
.option.wrong { color: var(--red); border-color: currentColor }
</style>
