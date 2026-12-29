<script setup lang="ts">
import { computed } from 'vue'
import { ArrowRight, CheckCircle2 } from '@lucide/vue'
import { allLessons, date, due, labels, lessonURL, reviews } from '../store'

const groups = computed(() => [
  { title: 'Due now', items: due.value },
  { title: 'Upcoming', items: reviews.value.slice(due.value.length) },
])
</script>

<template>
  <div class="page-head"><h1>Review queue</h1><p>Practice harder items sooner and revisit familiar ones later.</p></div>
  <section v-for="group in groups" :key="group.title" class="list">
    <h2 class="eyebrow">{{ group.title }} · {{ group.items.length }}</h2>
    <a v-for="a in group.items" :key="a.id" class="list-row row" :href="`${lessonURL(a.lesson, a.mode)}/review/${a.index}`">
      <div class="grow">
        <small class="truncate">{{ labels[a.mode] }} · {{ allLessons.find(l => l.id === a.lesson)?.title }}</small>
        <div class="truncate" dir="auto">{{ a.question.split('\n')[0] }}</div>
      </div>
      <small>{{ date(a.due!) }}</small><ArrowRight />
    </a>
    <p v-if="!group.items.length" class="row"><CheckCircle2 />
      {{ group.title === 'Due now' ? 'Nothing due right now.' : 'Complete practice to schedule a review.' }}</p>
  </section>
  <a class="btn" href="#/study">Return to study</a>
</template>
