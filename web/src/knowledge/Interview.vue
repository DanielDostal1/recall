<script setup lang="ts">
import { computed, nextTick, ref } from 'vue'
import { busy, post, run, tutor, vault } from '../store'
import Dialog from '../components/Dialog.vue'
import Markdown from '../components/Markdown.vue'

const props = defineProps<{ id: string }>()
const emit = defineEmits<{ close: []; created: [id: string] }>()
const id = ref(props.id)
const subject = ref('')
const answer = ref('')
const input = ref<HTMLTextAreaElement>()
const chat = computed(() => vault.value.record.interviews.find(c => c.id === id.value))
const pending = computed(() => !!chat.value?.turns.at(-1)?.answer)
function send() {
  run('Preparing a question…', async () => {
    if (!id.value) {
      id.value = await post('interview', { subject: subject.value })
      emit('created', id.value)
    } else {
      if (!pending.value) {
        await post('interview', { id: id.value, answer: answer.value })
        answer.value = ''
      }
      await post('interview', { id: id.value })
    }
    await nextTick()
    input.value?.focus()
  })
}
</script>

<template>
  <Dialog :title="chat?.subject || 'Map prior knowledge'" @close="$emit('close')">
    <form v-if="!chat" class="stack" @submit.prevent="send">
      <p>{{ tutor.title }} will ask about your experience and record examples separately from what you report.</p>
      <label>What are you familiar with?<input v-model="subject" required autofocus placeholder="e.g. Python lists" /></label>
      <button class="btn primary" :disabled="!!busy">Start interview</button>
    </form>
    <div v-else class="stack">
      <section v-for="(turn, index) in chat.turns" :key="index" class="stack">
        <Markdown :text="turn.question" />
        <div v-if="turn.answer" class="box verbatim">{{ turn.answer }}</div>
        <small v-if="turn.reported">Reported: {{ turn.reported }}</small>
        <small v-if="turn.evidence">Demonstrated: {{ turn.evidence }}</small>
        <template v-if="turn.gap">
          <p>Gap saved: {{ turn.gap }}</p>
          <Markdown v-if="turn.explanation" class="box" :text="turn.explanation" />
          <button v-else class="btn" :disabled="!!busy"
            @click="run('Explaining…', () => post('explain', { id, index }))">Pause for an explanation</button>
        </template>
      </section>
      <form class="stack" @submit.prevent="send">
        <textarea v-if="!pending" ref="input" v-model="answer" aria-label="Your response" rows="4" required placeholder="Your response…" />
        <div class="row wrap">
          <button class="btn primary" :disabled="!!busy">{{ pending ? 'Retry follow-up' : 'Continue interview' }}</button>
          <button type="button" class="btn" @click="$emit('close')">Finish for now</button>
        </div>
      </form>
    </div>
  </Dialog>
</template>
