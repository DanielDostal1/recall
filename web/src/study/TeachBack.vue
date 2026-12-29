<script lang="ts">
const drafts = new Map<string, string>()
</script>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { ArrowRight, ArrowUp, CheckCircle2, Lightbulb, Maximize2, Minimize2, RefreshCw, RotateCcw } from '@lucide/vue'
import { attempts, busy, date, lesson, path, post, reviewing, run, vault } from '../store'
import Markdown from '../components/Markdown.vue'

const id = lesson.value.id
const last = computed(() => attempts.value.findLast(a => a.lesson === id && a.mode === 'teach'))
const retry = ref(reviewing.value && !!last.value?.feedback)
const current = computed(() => retry.value ? undefined : last.value)
const question = computed(() => current.value?.question || (reviewing.value && last.value?.question) || lesson.value.question)
const check = computed(() => question.value === lesson.value.question && lesson.value.check)
const draft = ref(drafts.get(id) || '')
const words = computed(() => draft.value.trim().split(/\s+/).filter(Boolean).length)
const shortcut = /Mac/.test(navigator.platform) ? '⌘' : 'Ctrl'
const expanded = ref(false)
const hint = ref('')
const showHint = ref(false)
const editor = ref<HTMLTextAreaElement>()
watch(draft, value => drafts.set(id, value))

function getHint() {
  if (hint.value) {
    showHint.value = !showHint.value
    return
  }
  run('Thinking of a hint…', async () => {
    hint.value = await post('hint', { id }, false)
    showHint.value = true
  })
}

function submit(askTutor = !check.value) {
  if (!words.value || busy.value) return
  run(askTutor ? 'Getting feedback…' : 'Saving explanation…', async () => {
    const saved = await post('answer', { lesson: id, mode: 'teach', answer: draft.value, review: reviewing.value })
    draft.value = ''
    retry.value = expanded.value = showHint.value = false
    if (askTutor) await post('feedback', { id: saved })
  })
}

function followUp() {
  run('Preparing your follow-up…', async () => {
    await post('follow-up', { id })
    hint.value = ''
    showHint.value = false
  })
}
</script>

<template>
  <button v-if="!current?.answer" class="text-btn practice-action" :disabled="!!busy" @click="getHint">
    <Lightbulb />{{ showHint ? 'Hide hint' : 'Get a hint' }}
  </button>
  <Markdown class="question" :text="question" :lang="path.language" dir="auto" />
  <Markdown v-if="showHint" class="box hint" :text="hint" :lang="path.language" dir="auto" />
  <template v-if="!current?.answer">
    <div class="answer" :class="{ expanded }" @keydown.esc="expanded = false">
      <div class="spread">
        <label for="explanation">Your explanation</label>
        <button class="icon" :aria-label="expanded ? 'Exit full screen' : 'Expand editor'"
          @click="expanded = !expanded; editor?.focus()">
          <Minimize2 v-if="expanded" /><Maximize2 v-else />
        </button>
      </div>
      <form class="composer" @submit.prevent="submit()">
        <textarea id="explanation" ref="editor" v-model="draft" :lang="path.language" dir="auto" placeholder="Explain it in your own words…"
          :readonly="!!busy" @keydown.ctrl.enter.prevent="submit()" @keydown.meta.enter.prevent="submit()"></textarea>
        <div class="spread">
          <small>{{ words }} {{ words === 1 ? 'word' : 'words' }}</small>
          <div class="row">
            <button v-if="check" type="button" class="text-btn" :disabled="!words || !!busy" @click="submit(true)">
              Ask tutor
            </button>
            <span class="shortcut">{{ shortcut }} ↵</span>
            <button type="submit" class="btn primary" :disabled="!words || !!busy">
              {{ check ? 'Self-check' : 'Get feedback' }} <ArrowUp />
            </button>
          </div>
        </div>
      </form>
    </div>
  </template>
  <section v-else class="stack response">
    <div class="spread"><h3>Your explanation</h3><span class="row saved"><CheckCircle2 />Saved</span></div>
    <div class="box verbatim" dir="auto">{{ current.answer }}</div>
    <template v-if="current.feedback">
      <h3 v-if="current.tutor">Feedback from {{ vault.tutors.find(t => t.id === current?.tutor)?.title }}</h3>
      <h3 v-else>Model answer · Self-rated {{ current.rating }}</h3>
      <Markdown :text="current.feedback" :lang="path.language" dir="auto" />
      <small v-if="current.due">Next review · {{ date(current.due) }}</small>
      <div class="row wrap">
        <button class="btn primary" :disabled="!!busy" @click="followUp">Ask a follow-up <ArrowRight /></button>
        <button class="btn" :disabled="!!busy" @click="retry = true; hint = ''"><RotateCcw />Try again</button>
        <a v-if="reviewing" href="#/review" class="btn">Review queue</a>
      </div>
    </template>
    <template v-else>
      <template v-if="check">
        <h3>Model answer</h3>
        <Markdown :text="check" :lang="path.language" dir="auto" />
        <h3>How close was your reasoning?</h3>
        <p>Compare the key steps. Choose Again if you missed the main idea, Hard for partial recall,
          Good for a sound explanation or Easy if you could apply it effortlessly.</p>
        <div class="row wrap">
          <button v-for="rating in ['again', 'hard', 'good', 'easy']" :key="rating" class="btn rating" :disabled="!!busy"
            @click="run('Saving rating…', () => post('self-check', { id: current!.id, rating }))">{{ rating }}</button>
        </div>
      </template>
      <template v-else>
        <h3>Feedback pending</h3>
        <p>Your explanation is saved. You can retry without submitting it again.</p>
      </template>
      <button class="btn" :disabled="!!busy"
        @click="run('Getting feedback…', () => post('feedback', { id: current!.id }))">
        <RefreshCw />{{ check ? 'Ask tutor instead' : 'Retry feedback' }}
      </button>
    </template>
  </section>
</template>
