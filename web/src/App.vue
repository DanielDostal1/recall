<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { ChevronLeft, ChevronRight, History, Menu, PanelLeft, Route, Plus } from '@lucide/vue'
import { allLessons, busy, editPath, error, historyOpen, lesson, lessonURL, mode, page, path, pathEditor,
  refresh, run, searchOpen, sidebarOpen, sourceOpen, vault } from './store'
import Sidebar from './components/Sidebar.vue'
import Notice from './components/Notice.vue'
import Search from './components/Search.vue'
import Study from './study/Study.vue'
import HistoryPanel from './study/HistoryPanel.vue'
import Review from './study/Review.vue'
import Sources from './library/Sources.vue'
import Reading from './library/Reading.vue'
import Tutors from './library/Tutors.vue'
import PathEditor from './library/PathEditor.vue'
import Courses from './library/Courses.vue'
import Knowledge from './knowledge/Knowledge.vue'

const collapsed = ref(false)
const pages = { courses: 'Course library', review: 'Review queue', sources: 'Sources', tutors: 'Tutors', map: 'Knowledge map' }
const section = computed(() => pages[page.value as keyof typeof pages])
const index = computed(() => path.value?.lessons.findIndex(l => l.id === lesson.value?.id))
const previous = computed(() => path.value?.lessons[index.value - 1])
const next = computed(() => path.value?.lessons[index.value + 1])

onMounted(() => {
  run('Opening vault…', refresh)
  window.addEventListener('keydown', e => {
    if (e.key === 'Escape') sidebarOpen.value = false
    if ((e.ctrlKey || e.metaKey) && e.key.toLowerCase() === 'k' && !document.querySelector('dialog')) {
      e.preventDefault()
      searchOpen.value = true
    }
  })
})
</script>

<template>
  <div class="shell" :class="{ collapsed, 'nav-open': sidebarOpen }">
    <button v-if="sidebarOpen" class="shade" aria-label="Close navigation" @click="sidebarOpen = false"></button>
    <Sidebar @collapse="collapsed = true" />
    <div class="workspace">
      <header class="topbar spread">
        <div class="row crumbs">
          <button class="icon mobile" aria-label="Open navigation" @click="sidebarOpen = true"><Menu /></button>
          <button v-if="collapsed" class="icon desktop" aria-label="Show sidebar" @click="collapsed = false"><PanelLeft /></button>
          <template v-if="page === 'study' && path">
            <button class="text-btn" title="View and edit path" @click="editPath(path)">
              <Route class="desktop" /><span class="truncate">{{ path.title }}</span>
            </button>
            <ChevronRight class="separator" />
            <span class="lesson-count">Lesson {{ index + 1 }} of {{ path.lessons.length }}</span>
          </template>
          <span v-else>Workspace</span>
          <template v-if="section"><ChevronRight class="separator" />{{ section }}</template>
        </div>
        <div class="bar-actions row">
          <button class="text-btn" aria-label="History" title="Practice history" @click="historyOpen = true">
            <History /><span class="desktop">History</span>
          </button>
          <template v-if="page === 'study' && path">
            <span class="vline"></span>
            <a v-if="previous" class="icon" aria-label="Previous lesson" :href="lessonURL(previous.id, mode)"><ChevronLeft /></a>
            <button v-else disabled class="icon" aria-label="Previous lesson"><ChevronLeft /></button>
            <a v-if="next" class="icon" aria-label="Next lesson" :href="lessonURL(next.id, mode)"><ChevronRight /></a>
            <button v-else disabled class="icon" aria-label="Next lesson"><ChevronRight /></button>
          </template>
        </div>
      </header>
      <main>
        <Notice />
        <div v-if="!vault.revision">
          <button v-if="error && !busy" class="btn" @click="run('Opening vault…', refresh)">Retry</button>
        </div>
        <Courses v-else-if="page === 'courses'" />
        <Review v-else-if="page === 'review'" />
        <Sources v-else-if="page === 'sources'" />
        <Tutors v-else-if="page === 'tutors'" />
        <Knowledge v-else-if="page === 'map'" />
        <Study v-else-if="lesson" :key="lesson.id" />
        <section v-else class="empty">
          <Route /><h1>What do you want to learn?</h1>
          <p>Choose a course or create a path from your own material.</p>
          <a class="btn primary" href="#/courses">Browse courses</a>
          <button class="btn" @click="editPath()"><Plus /> New learning path</button>
          <a class="btn" href="#/sources">Add sources</a>
        </section>
      </main>
    </div>
    <PathEditor v-if="pathEditor" :draft="pathEditor" @close="pathEditor = undefined" />
    <Reading v-if="sourceOpen && lesson" />
    <HistoryPanel v-if="historyOpen" />
    <Search v-if="searchOpen" :lessons="allLessons" />
  </div>
</template>
