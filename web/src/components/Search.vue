<script setup lang="ts">
import { computed, ref } from 'vue'
import { BookOpen, FileText, Search, Users } from '@lucide/vue'
import { lessonURL, searchOpen, vault } from '../store'
import type { Lesson } from '../types'
import Dialog from './Dialog.vue'

const props = defineProps<{ lessons: Lesson[] }>()
const query = ref('')
const results = computed(() => [
  ...props.lessons.map(l => ({ name: l.title, href: lessonURL(l.id), type: 'Lesson', icon: BookOpen, extra: l.tags.join(' ') })),
  ...vault.value.sources.map(n => ({ name: n.title, href: '#/sources/' + n.id, type: 'Source', icon: FileText, extra: '' })),
  ...vault.value.tutors.map(n => ({ name: n.title, href: '#/tutors/' + n.id, type: 'Tutor', icon: Users, extra: '' })),
].filter(item => (item.name + ' ' + item.extra).toLowerCase().includes(query.value.toLowerCase().trim())))
</script>

<template>
  <Dialog title="Search vault" @close="searchOpen = false">
    <div class="row">
      <Search /><input v-model="query" autofocus aria-label="Search vault" placeholder="Lessons, tags, sources, tutors…"
        @keydown.enter="results[0] && ($refs.first as HTMLAnchorElement[])?.[0]?.click()" />
    </div>
    <div class="list">
      <a v-for="item in results" :key="item.href" ref="first" class="list-row row"
        :href="item.href" @click="searchOpen = false">
        <component :is="item.icon" />{{ item.name }} <small class="end">{{ item.type }}</small>
      </a>
      <p v-if="!results.length">No matches. Try another name or tag.</p>
    </div>
  </Dialog>
</template>
