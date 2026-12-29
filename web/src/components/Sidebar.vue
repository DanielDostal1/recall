<script setup lang="ts">
import { ref, watch } from 'vue'
import { BookOpen, Check, ChevronDown, ChevronRight, CodeXml, Database, Files, FolderOpen, Layers3,
  GraduationCap, Network, PanelLeft, Pencil, Plus, RotateCcw, Route, Search, Settings2, Users, X } from '@lucide/vue'
import { attempts, due, editPath, lesson, lessonURL, page, path, searchOpen, sidebarOpen, vault, visited } from '../store'
import Dialog from './Dialog.vue'

defineEmits<{ collapse: [] }>()
const details = ref(false)
const expanded = ref('')
watch(() => path.value?.id, id => { expanded.value = id }, { immediate: true })
const nav = [
  { id: 'study', label: 'Study', icon: BookOpen },
  { id: 'courses', label: 'Course library', icon: GraduationCap },
  { id: 'review', label: 'Review queue', icon: RotateCcw },
  { id: 'map', label: 'Knowledge map', icon: Network },
  { id: 'sources', label: 'Sources', icon: Files },
  { id: 'tutors', label: 'Tutors', icon: Users },
]
const shortcut = /Mac/.test(navigator.platform) ? '⌘ K' : 'Ctrl K'
</script>

<template>
  <aside class="sidebar">
    <div class="brand spread">
      <a href="#/study" class="row"><img src="/recall.svg" alt="" width="29" height="29" />Recall</a>
      <button class="icon desktop" aria-label="Hide sidebar" @click="$emit('collapse')"><PanelLeft /></button>
      <button class="icon mobile" aria-label="Close menu" @click="sidebarOpen = false"><X /></button>
    </div>
    <button class="search-bar row" @click="searchOpen = true"><Search />Search vault<kbd>{{ shortcut }}</kbd></button>
    <nav aria-label="Workspace">
      <a v-for="item in nav" :key="item.id"
        :href="item.id === 'study' && lesson ? lessonURL(lesson.id) : '#/' + item.id"
        class="nav-link" :class="{ active: page === item.id }" @click="sidebarOpen = false">
        <component :is="item.icon" />{{ item.label }}
        <span v-if="item.id === 'review' && due.length" class="count">{{ due.length }}</span>
      </a>
    </nav>
    <div class="path-head spread">
      <h2 class="eyebrow">Learning paths</h2>
      <button class="icon" title="New learning path" aria-label="New learning path" @click="editPath()"><Plus /></button>
    </div>
    <nav class="paths" aria-label="Learning paths">
      <div v-for="p in vault.paths" :key="p.id">
        <div class="path-row row">
          <a class="row path-title" :title="p.title" :href="lessonURL(attempts.findLast(a => a.path === p.id)?.lesson || p.lessons[0].id)"
            @click="expanded = p.id; sidebarOpen = false">
            <CodeXml v-if="p.id === 'go'" class="cyan" /><Database v-else-if="p.id === 'sql'" class="amber" />
            <Layers3 v-else class="lavender" /><span class="truncate">{{ p.title }}</span>
          </a>
          <button class="icon edit" :aria-label="'Edit ' + p.title" title="Edit path" @click="editPath(p)"><Pencil /></button>
          <button class="icon" :aria-expanded="expanded === p.id" :aria-label="'Toggle ' + p.title"
            @click="expanded = expanded === p.id ? '' : p.id">
            <ChevronDown v-if="expanded === p.id" /><ChevronRight v-else />
          </button>
        </div>
        <div v-if="expanded === p.id" class="branches">
          <a v-for="l in p.lessons" :key="l.id" :href="lessonURL(l.id)" class="branch row"
            :class="{ current: page === 'study' && lesson?.id === l.id }" @click="sidebarOpen = false">
            <span class="node" :class="{ finished: visited.has(l.id) }"><Check v-if="visited.has(l.id)" /></span>
            <span class="truncate" :title="l.title">{{ l.title }}</span>
          </a>
        </div>
      </div>
      <button v-if="!vault.paths.length" class="nav-link" @click="editPath()"><Route />Create a path</button>
    </nav>
    <div class="sidebar-bottom">
      <button class="row" aria-label="Vault details" @click="details = true">
        <FolderOpen />Local vault<span class="dot"></span><Settings2 />
      </button>
    </div>
  </aside>
  <Dialog v-if="details" title="Local vault" @close="details = false">
    <div class="stack">
      <code class="box">{{ vault.name }}</code>
      <p>{{ vault.paths.length }} paths · {{ vault.sources.length }} sources · {{ attempts.length }} practice entries</p>
      <p>Copy this folder to move your workspace. After editing files outside Recall, refresh this page.</p>
      <h3>Tutor connection</h3>
      <p>AI actions use Codex with your existing login. Tutoring sends the selected materials, profile and relevant
        learning history to Codex. Cards, quizzes and review dates work locally.</p>
      <p>If Codex needs a login, run <code>codex login</code> in your terminal, then retry.</p>
    </div>
  </Dialog>
</template>
