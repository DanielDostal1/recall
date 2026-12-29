<script setup lang="ts">
import { computed, ref } from 'vue'
import { ArrowRight, MessagesSquare, Network, WandSparkles } from '@lucide/vue'
import { attempts, busy, editPath, lessonURL, post, run, vault } from '../store'
import Interview from './Interview.vue'

const nearby = ref(false)
const interviewID = ref<string>()
const selected = ref('')
const discussed = computed(() => new Set(attempts.value.filter(a => a.answer).map(a => a.lesson)))
type Idea = { title: string; goal: string; reason: string }
const ideas = ref<Idea[]>([])
const origin = ref('')
function explore(id: string) {
  run('Looking for connections…', async () => {
    ideas.value = await post<Idea[]>('nearby', { id }, false)
    origin.value = id
    selected.value = 'idea:0'
  })
}

// Each lane is a path. Explicitly shared tags link it to other paths.
const graph = computed(() => {
  const rows = vault.value.paths.map(p => p.lessons.map(l => ({
    id: l.id, title: l.title, context: p.title, detail: l.objective, language: p.language,
    tags: l.tags.map(tag => tag.toLowerCase()), suggested: !discussed.value.has(l.id), interview: false, goal: '',
  })))
  const conversations = vault.value.record.interviews.map(c => ({
    id: c.id, title: c.subject, context: 'Prior knowledge', detail: 'Self-reported background', language: undefined,
    tags: c.subject.toLowerCase().split(/\s+/), suggested: false, interview: true, goal: '',
  }))
  const known = rows.flat().filter(n => !n.suggested).concat(conversations)
  const tags = new Set(known.flatMap(n => n.tags))
  const paths = rows.map(row => row.filter((n, i) => !n.suggested || (nearby.value && (
    (!known.length && i === 0) || n.tags.some(t => tags.has(t)) || row[i-1]?.suggested === false || row[i+1]?.suggested === false
  )))).filter(row => row.length)
  if (conversations.length) paths.push(conversations)
  if (nearby.value && ideas.value.length) paths.push(ideas.value.map((idea, i) => ({
    id: 'idea:' + i, title: idea.title, detail: idea.reason, goal: idea.goal, context: 'New idea',
    language: known.find(n => n.id === origin.value)?.language, tags: [], suggested: true, interview: false,
  })))
  const nodes = paths.flatMap((row, y) => row.map((n, x) => ({ ...n, x: x * 202 + 112, y: y * 112 + 62 })))
  const edges = nodes.flatMap((n, i) => nodes.slice(0, i).filter(other =>
    (n.goal && other.id === origin.value) ||
    (other.y === n.y && other.x + 202 === n.x && !n.interview && !n.goal) ||
    (other.y !== n.y && other.tags.some(t => n.tags.includes(t)))
  ).map(from => ({ from, to: n })))
  return { nodes, edges, width: Math.max(1, ...paths.map(r => r.length)) * 202 + 22, height: paths.length * 112 + 12 }
})
const active = computed(() => graph.value.nodes.find(n => n.id === selected.value) ?? graph.value.nodes[0])
</script>

<template>
  <div class="page-head spread">
    <div><h1>Knowledge map</h1><p>Explore what you’ve practiced and how it connects across paths.</p></div>
    <button class="btn primary" @click="interviewID = ''"><MessagesSquare />Map prior knowledge</button>
  </div>
  <div class="spread wrap legend">
    <small>Solid · studied or discussed<br />Dashed · suggestion</small>
    <label class="row choice"><input v-model="nearby" type="checkbox" />Show nearby ideas</label>
  </div>
  <div v-if="!graph.nodes.length" class="empty">
    <Network />
    <h2>Start with something you know</h2>
    <p>Practice a lesson or tell your tutor about a familiar subject to connect it here.</p>
    <a class="btn" href="#/study">Start studying</a>
  </div>
  <template v-else>
    <div class="canvas">
      <div :style="{ width: graph.width + 'px', height: graph.height + 'px' }">
        <svg :width="graph.width" :height="graph.height" aria-hidden="true">
          <line v-for="e in graph.edges" :key="e.from.id + e.to.id" :x1="e.from.x" :y1="e.from.y"
            :x2="e.to.x" :y2="e.to.y" :stroke-dasharray="e.from.suggested || e.to.suggested ? '5 4' : ''" />
        </svg>
        <button v-for="n in graph.nodes" :key="n.id" :class="{ suggested: n.suggested, selected: n.id === active.id }"
          :aria-description="n.suggested ? 'Suggestion' : undefined"
          :style="{ left: n.x + 'px', top: n.y + 'px' }" :aria-pressed="n.id === active.id" @click="selected = n.id">
          <small class="truncate" :lang="n.goal ? 'en' : n.language">{{ n.context }}</small>
          <span :lang="n.language" dir="auto">{{ n.title }}</span>
        </button>
      </div>
    </div>
    <section class="stack box">
      <div :lang="active.language" dir="auto">
        <small v-if="!active.goal && !active.interview">{{ active.context }}</small>
        <h2>{{ active.title }}</h2>
      </div>
      <p :lang="active.language" dir="auto">{{ active.detail }}</p>
      <small v-if="active.tags.length" :lang="active.language" dir="auto">{{ active.tags.join(' · ') }}</small>
      <template v-if="active.goal">
        <p :lang="active.language" dir="auto">{{ active.goal }}</p>
        <button class="btn" @click="editPath({ id: '', title: active.title, goal: active.goal,
          language: active.language, sources: [], lessons: [] })">
          Plan this topic <ArrowRight />
        </button>
      </template>
      <template v-else-if="active.interview">
        <template v-for="(t, i) in vault.record.interviews.find(c => c.id === active.id)?.turns" :key="i">
          <p v-if="t.reported">Reported: {{ t.reported }}</p>
          <p v-if="t.evidence">Demonstrated: {{ t.evidence }}</p>
          <p v-if="t.gap">Gap to explore: {{ t.gap }}</p>
        </template>
        <button class="btn" @click="interviewID = active.id">Continue interview <ArrowRight /></button>
      </template>
      <template v-else>
        <p v-if="!active.suggested">Responses recorded · {{ attempts.filter(a => a.lesson === active.id && a.answer).length }}</p>
        <a class="btn" :href="lessonURL(active.id)">{{ active.suggested ? 'Study this idea' : 'Open lesson' }} <ArrowRight /></a>
      </template>
      <button v-if="nearby && !active.suggested" class="text-btn" :disabled="!!busy" @click="explore(active.id)">
        <WandSparkles />Suggest new topics
      </button>
    </section>
  </template>
  <Interview v-if="interviewID !== undefined" :id="interviewID" @close="interviewID = undefined"
    @created="selected = $event" />
</template>

<style scoped>
.legend { margin: 32px 0 16px }
.canvas { overflow: auto; margin-bottom: 20px; border: 1px solid var(--border); border-radius: 10px;
  background: radial-gradient(var(--border) 1px, transparent 1px) 0 0 / 16px 16px }
.canvas > div { position: relative; margin: auto }
.canvas button { display: grid; width: 168px; background: var(--surface); position: absolute; transform: translate(-50%, -50%);
  gap: 5px; padding: 14px; text-align: left; border: 1px solid var(--line); border-radius: 8px }
.canvas button span { display: -webkit-box; -webkit-line-clamp: 2; -webkit-box-orient: vertical; overflow: hidden; line-height: 1.35 }
.canvas .suggested { border-style: dashed; color: var(--muted) }
.canvas .selected, .canvas button:hover { border-color: var(--accent) }
line { stroke: var(--accent); stroke-width: 1.5 }
</style>
