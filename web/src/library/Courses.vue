<script setup lang="ts">
import { computed, onMounted, ref, shallowRef, watch } from 'vue'
import { ArrowLeft, ArrowRight, Atom, Brain, Check, ChevronRight, CodeXml, Database, Earth, HeartPulse,
  Landmark, Languages, Library, Mountain, Network, Orbit, Plus, Search, Server, Telescope, Waypoints } from '@lucide/vue'
import { busy, get, lessonURL, post, route, run, searchable, vault, visited } from '../store'
import type { Path } from '../types'
import activities from '../activities/registry.json'
import { activityTitle } from '../activities/language'
import LanguagePicker from './LanguagePicker.vue'
import Markdown from '../components/Markdown.vue'

const subjects = {
  zeme: ['Geologie · CORE187', Mountain], lidem: ['Astronomie · CORE125', Telescope],
  physics: ['Physics', Atom], biology: ['Biology', HeartPulse], astronomy: ['Astronomy', Orbit],
  geography: ['Geography', Earth], psychology: ['Psychology', Brain], history: ['History', Landmark],
  statistics: ['Statistics', Waypoints], networking: ['Networking', Network], databases: ['Databases', Database],
  'go-deeper': ['Go', CodeXml], distributed: ['Distributed systems', Server], design: ['System design', Library],
} as const
const groups = [
  { title: 'Česky', ids: ['zeme', 'lidem'] },
  { title: 'Natural sciences', ids: ['physics', 'biology', 'astronomy'] },
  { title: 'People, places & evidence', ids: ['geography', 'history', 'psychology', 'statistics'] },
  { title: 'Computing', ids: ['go-deeper', 'networking', 'databases', 'distributed', 'design'] },
]
const courses = shallowRef<Path[]>([])
const query = ref('')
const failure = ref('')
const language = ref('')
const course = computed(() => courses.value.find(c => c.id === route.value[1]))
const draft = ref<Path>()
const translated = computed(() => draft.value && draft.value.lessons.length === course.value?.lessons.length)
const names = new Intl.DisplayNames('en', { type: 'language' })
const byLesson = computed(() => new Map(vault.value.paths.flatMap(p => p.lessons.map(l => [l.id, p] as const))))
const matches = computed(() => {
  const c = course.value
  if (!c || !language.value) return []
  const suffix = language.value === c.language ? '' : '-' + language.value
  return c.lessons.map(l => byLesson.value.get(l.id + suffix))
})
function completeEdition(owners: (Path | undefined)[]) {
  return owners.every(p => p === owners[0]) ? owners[0] : undefined
}
const installed = computed(() => completeEdition(matches.value))
const conflict = computed(() => matches.value.find(Boolean))
const edition = computed(() => installed.value ?? (translated.value ? draft.value! : course.value!))
const next = computed(() => installed.value?.lessons.find(l => !visited.value.has(l.id)) ?? installed.value?.lessons[0])
const term = computed(() => searchable(query.value.trim()))
const sections = computed(() => groups.map(group => ({
  ...group,
  items: courses.value.filter(c => {
    if (!group.ids.includes(c.id)) return false
    const [subject] = subjects[c.id as keyof typeof subjects]
    return searchable([subject, c.title, c.goal, ...c.lessons.flatMap(l =>
      [l.title, ...l.tags, l.activity && activities[l.activity].title, l.activity && activityTitle(l.activity, c.language)])]
      .join(' ')).includes(term.value)
  }).map(c => {
    const [subject, icon] = subjects[c.id as keyof typeof subjects]
    return { ...c, subject, icon, installed: completeEdition(c.lessons.map(l => byLesson.value.get(l.id))) }
  }),
})).filter(g => g.items.length))

async function load() {
  failure.value = ''
  try { courses.value = await get<Path[]>('courses') }
  catch { failure.value = 'Could not open the course library.' }
}
onMounted(load)
watch(course, c => { language.value = c?.language || ''; draft.value = undefined })
watch(language, () => { draft.value = undefined })

function translate() {
  const original = course.value!
  const languageCode = language.value
  if (!languageCode || languageCode === original.language || translated.value || conflict.value) return
  run('Translating course…', async () => {
    let offset = draft.value?.lessons.length ?? 0
    while (offset < original.lessons.length && course.value === original) {
      busy.value = `Translating course · ${offset} of ${original.lessons.length} lessons ready…`
      const batch = await post<Path>('translate', { id: original.id, language: languageCode, offset }, false)
      if (course.value !== original || language.value !== languageCode) return
      if (!draft.value) draft.value = batch
      else draft.value.lessons.push(...batch.lessons)
      offset = draft.value.lessons.length
    }
  })
}
function add() {
  const selected = edition.value
  run('Adding course…', async () => {
    await post('path', { ...selected, id: '' })
    location.hash = lessonURL(selected.lessons[0].id, 'read')
  })
}
</script>

<template>
  <div v-if="failure" class="stack"><p>{{ failure }}</p><button class="btn" @click="load">Retry</button></div>
  <p v-else-if="!courses.length" role="status">Opening library…</p>
  <template v-else-if="course">
    <a class="text-btn back" href="#/courses"><ArrowLeft />All courses</a>
    <div class="page-head" :lang="edition.language" dir="auto">
      <h1>{{ edition.title }}</h1><p>{{ edition.goal }}</p>
    </div>
    <form class="enroll box" @submit.prevent="translate">
      <LanguagePicker :key="course.id" v-model="language" required :disabled="!!busy" />
      <div v-if="installed && next">
        <a class="btn primary" :href="lessonURL(next.id, 'read')">Open course <ArrowRight /></a>
        <p>In your vault · {{ installed.lessons.filter(l => visited.has(l.id)).length }} of {{ installed.lessons.length }} lessons practiced</p>
      </div>
      <div v-else-if="conflict">
        <p>Some lesson IDs are already in use. Your existing work is safe.</p>
        <a class="link" :href="lessonURL(conflict.lessons[0].id)">Open {{ conflict.title }}</a>
      </div>
      <div v-else-if="language === course.language || translated">
        <button type="button" class="btn primary" :disabled="!!busy" @click="add"><Plus />Add course</button>
        <p>{{ translated ? 'Review the translated lessons and answers below before adding.' : 'Adds an editable copy to this vault. No AI needed.' }}</p>
      </div>
      <div v-else>
        <button class="btn primary" :disabled="!!busy || !language"><Languages />
          {{ draft ? 'Resume translation' : 'Translate draft' }}
        </button>
        <p>Uses Codex in batches. Only course text is sent. Review before adding.
          Activities support English, Czech and Slovak, with English for other languages.</p>
      </div>
    </form>
    <h2 class="eyebrow">{{ translated && !installed ? 'Translated draft' : 'Course outline' }} · {{ edition.lessons.length }} lessons</h2>
    <section v-if="installed" class="outline">
      <a v-for="(l, i) in installed.lessons" :key="l.id" class="row list-row" :href="lessonURL(l.id, 'read')">
        <Check v-if="visited.has(l.id)" /><span v-else class="number">{{ i + 1 }}</span>
        <div class="grow" :lang="installed.language" dir="auto">
          <strong>{{ l.title }}</strong><p>{{ l.objective }}</p>
          <small v-if="l.activity"><span lang="en">Activity · </span>{{ activityTitle(l.activity, installed.language) }}</small>
        </div><ChevronRight />
      </a>
    </section>
    <section v-else :key="edition.language" class="outline">
      <details v-for="(l, i) in edition.lessons" :key="l.id">
        <summary :lang="edition.language"><span class="number">{{ i + 1 }}</span>{{ l.title }}
          <small v-if="l.activity"><span lang="en">Activity · </span>{{ activityTitle(l.activity, edition.language) }}</small>
        </summary>
        <div class="stack" :lang="edition.language" dir="auto">
          <p>{{ l.objective }}</p><Markdown class="chapter" :text="l.reading" />
          <details v-if="translated">
            <summary lang="en">Review exercises and answer keys</summary>
            <Markdown :text="l.question" /><Markdown :text="l.check!" />
            <div v-for="card in l.cards" :key="card.question" class="box">
              <Markdown :text="card.question" /><Markdown :text="card.answer" />
            </div>
            <div v-for="q in l.quiz" :key="q.question" class="box">
              <Markdown :text="q.question" />
              <ol><li v-for="(choice, j) in q.choices" :key="j">{{ choice }} {{ j === q.correct ? '✓' : '' }}</li></ol>
              <Markdown :text="q.explanation" />
            </div>
          </details>
        </div>
      </details>
    </section>
  </template>
  <template v-else>
    <div class="page-head spread">
      <div><h1>Course library</h1><p>Preview a lesson, then add a course in your language.</p></div>
      <label class="filter"><Search /><input v-model="query" type="search" aria-label="Find a subject or lesson" placeholder="Find a topic…" /></label>
    </div>
    <section v-for="section in sections" :key="section.title" class="group">
      <h2>{{ section.title }}</h2>
      <div class="shelf">
        <a v-for="c in section.items" :key="c.id" :href="'#/courses/' + c.id" class="course box">
          <div class="row"><component :is="c.icon" /><span class="eyebrow">{{ c.subject }}</span>
            <Check v-if="c.installed" class="end" aria-label="In vault" />
          </div>
          <h3 :lang="c.language">{{ c.title }}</h3>
          <p :lang="c.language">{{ c.goal }}</p>
          <div class="spread">
            <small>{{ c.lessons.length }} lessons · {{ names.of(c.language!) }}</small>
            <ArrowRight />
          </div>
        </a>
      </div>
    </section>
    <p v-if="!sections.length" class="empty">No course or lesson found. Try a broader topic.</p>
  </template>
</template>

<style scoped>
.filter { position: relative; flex: none; width: min(100%, 210px) }
.filter .lucide { position: absolute; top: 19px; left: 12px; color: var(--muted) }
.filter input[type=search] { padding-left: 38px }
.group { margin-top: 32px }
.group h2 { font-size: 16px; margin-bottom: 12px }
.shelf { display: grid; grid-template-columns: repeat(auto-fit, minmax(min(100%, 300px), 1fr)); gap: 14px }
.course { display: flex; flex-direction: column; background: var(--sidebar); padding: 20px; border-radius: 12px }
.course:hover { background: var(--surface); border-color: var(--line) }
.course .row { color: var(--accent) }
.group:nth-of-type(even) .course .row { color: var(--teal) }
.course .eyebrow { color: inherit }
.course .end, .outline svg:first-child { color: var(--teal) }
.course h3 { font-size: 19px; margin: 14px 0 6px; letter-spacing: -.02em }
.course p { flex: 1; margin-bottom: 20px }
.course .spread { color: var(--muted) }
.course:hover .spread { color: var(--accent) }
.enroll { display: grid; grid-template-columns: minmax(160px, .7fr) 1fr; gap: 22px; margin: 26px 0 36px }
.enroll p { font-size: 13px; margin-top: 7px }
.outline { margin-top: 12px }
.number { display: inline-block; font: 13px var(--mono); color: var(--accent); min-width: 24px }
summary { font-size: 16px }
summary small { padding-left: 42px }
.outline small { color: var(--teal); white-space: normal }
@media (max-width: 650px) {
  .filter { width: 100% }
  .enroll { grid-template-columns: 1fr; gap: 16px }
}
</style>
