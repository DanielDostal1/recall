<script setup lang="ts">
import { computed, ref } from 'vue'
import { BookOpen, FileText, Route, Search, Users } from '@lucide/vue'
import { lessonURL, pathURL, searchable, searchOpen, vault } from '../store'
import type { Lesson } from '../types'
import Dialog from './Dialog.vue'

const props = defineProps<{ lessons: Lesson[] }>()
const query = ref('')
const items = computed(() => [
  ...vault.value.paths.map(p => ({ name: p.title, href: pathURL(p), type: 'Path', icon: Route, extra: '' })),
  ...props.lessons.map(l => ({ name: l.title, href: lessonURL(l.id), type: 'Lesson', icon: BookOpen, extra: l.tags.join(' ') })),
  ...vault.value.sources.map(n => ({ name: n.title, href: '#/sources/' + n.id, type: 'Source', icon: FileText, extra: '' })),
  ...vault.value.tutors.map(n => ({ name: n.title, href: '#/tutors/' + n.id, type: 'Tutor', icon: Users, extra: '' })),
])
const results = computed(() => {
  const term = searchable(query.value.trim())
  return items.value.filter(item => searchable(item.name + ' ' + item.extra).includes(term))
})
function openFirst() {
  if (!results.value.length) return
  location.hash = results.value[0].href
  searchOpen.value = false
}
</script>

<template>
  <Dialog title="Search vault" @close="searchOpen = false">
    <div class="row">
      <Search /><input v-model="query" autofocus aria-label="Search vault" placeholder="Paths, lessons, tags, sources, tutors…"
        @keydown.enter="openFirst" />
    </div>
    <div class="list">
      <a v-for="item in results" :key="item.type + item.href" class="list-row row"
        :href="item.href" @click="searchOpen = false">
        <component :is="item.icon" />{{ item.name }} <small class="end">{{ item.type }}</small>
      </a>
      <p v-if="!results.length">No matches. Try another name or tag.</p>
    </div>
  </Dialog>
</template>
