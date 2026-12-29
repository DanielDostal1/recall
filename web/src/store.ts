import { computed, ref, shallowRef } from 'vue'
import type { Attempt, Path, Vault } from './types'

export const vault = shallowRef<Vault>({
  name: '', revision: '', paths: [], sources: [], tutors: [],
  record: { tutor: '', attempts: [], interviews: [] },
})
export const busy = ref('')
export const error = ref('')
let controller: AbortController | undefined

export async function get<T>(route: string): Promise<T> {
  const res = await fetch('/api/' + route)
  if (!res.ok) throw new Error(await res.text())
  return res.json()
}

export async function refresh() {
  vault.value = await get<Vault>('state')
}

// Each successful write returns only its result. Reload the canonical snapshot before the next action.
export async function post<T = string>(route: string, input: unknown, writes = true): Promise<T> {
  const res = await fetch('/api/' + route, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json', 'If-Match': vault.value.revision },
    body: JSON.stringify(input),
    signal: controller?.signal,
  })
  if (!res.ok) throw new Error(await res.text())
  const result = await res.json()
  if (writes) await refresh()
  return result
}

export async function run(label: string, action: () => Promise<unknown>) {
  if (busy.value) return
  error.value = ''
  busy.value = label
  controller = new AbortController()
  try {
    await action()
  } catch (e) {
    if (controller.signal.aborted) {
      await refresh().catch(() => { error.value = 'Reconnect and refresh to check your saved work.' })
    } else {
      error.value = e instanceof Error ? e.message : 'Something went wrong. Try again.'
    }
  } finally {
    busy.value = ''
    controller = undefined
  }
}

export function cancel() { controller?.abort() }

export const labels = { read: 'Read', activity: 'Activity', teach: 'Teach back', cards: 'Flashcards', quiz: 'Quiz' }
export const route = ref(location.hash.slice(2).split('/'))
export const page = computed(() => route.value[0] || 'study')
export const attempts = computed(() => vault.value.record.attempts)
export const allLessons = computed(() => vault.value.paths.flatMap(p => p.lessons))
export const tutor = computed(() => vault.value.tutors.find(t => t.id === vault.value.record.tutor) ?? vault.value.tutors[0])
const selectedLesson = ref(page.value === 'study' ? route.value[1] : '')
const currentID = computed(() => selectedLesson.value || attempts.value.at(-1)?.lesson)
export const path = computed(() => vault.value.paths.find(p => p.lessons.some(l => l.id === currentID.value)) ?? vault.value.paths[0])
export const lesson = computed(() => path.value?.lessons.find(l => l.id === currentID.value) ?? path.value?.lessons[0])
export const mode = computed<keyof typeof labels>(() => {
  const value = route.value[2] || (!route.value[1] && attempts.value.at(-1)?.mode)
  if (value === 'activity' && lesson.value?.activity) return 'activity'
  if ((value === 'read' || value === 'activity') && lesson.value?.reading) return 'read'
  return value === 'cards' || value === 'quiz' ? value : 'teach'
})
export const reviewing = computed(() => route.value[3] === 'review')
export const historyOpen = ref(false)
export const pathEditor = ref<Path>()
export const sourceOpen = ref(false)
export const searchOpen = ref(false)
export const sidebarOpen = ref(false)
export const visited = computed(() => new Set(attempts.value.filter(a => a.feedback).map(a => a.lesson)))

export function searchable(text: string) {
  return text.toLowerCase().normalize('NFD').replace(/\p{M}/gu, '')
}

export function pathURL(p: Path) {
  return lessonURL(attempts.value.findLast(a => a.path === p.id)?.lesson || p.lessons[0].id)
}

export function lessonURL(id: string, tab?: keyof typeof labels) {
  if (!tab) {
    const target = allLessons.value.find(l => l.id === id)
    tab = target?.reading && target.check && !attempts.value.some(a => a.lesson === id) ? 'read' : 'teach'
  }
  return `#/study/${id}/${tab}`
}

export function editPath(p?: Path) {
  pathEditor.value = p ? JSON.parse(JSON.stringify(p)) : {
    id: '', title: '', goal: '', sources: [], lessons: [],
  }
}

export function date(text: string) {
  return new Date(text).toLocaleString(undefined, { month: 'short', day: 'numeric', hour: 'numeric', minute: '2-digit' })
}

const now = ref(Date.now())
setInterval(() => { now.value = Date.now() }, 30000)
export const reviews = computed(() => {
  const items = new Map<string, Attempt>()
  for (const a of attempts.value) {
    const id = `${a.lesson}/${a.mode}/${a.index}`
    if (a.due) items.set(id, a)
    else items.delete(id)
  }
  return [...items.values()].sort((a, b) => Date.parse(a.due!) - Date.parse(b.due!))
})
export const due = computed(() => reviews.value.filter(a => Date.parse(a.due!) <= now.value))

window.addEventListener('hashchange', () => {
  route.value = location.hash.slice(2).split('/')
  if (page.value === 'study') selectedLesson.value = route.value[1]
  sidebarOpen.value = searchOpen.value = historyOpen.value = sourceOpen.value = false
  error.value = ''
  window.scrollTo(0, 0)
})
