<script setup lang="ts">
import { ref, watch } from 'vue'
import { ArrowDownToLine, ExternalLink, FileText, Globe, Plus, Search, Upload } from '@lucide/vue'
import { busy, error, get, post, route, run, vault } from '../store'
import type { Note } from '../types'
import Dialog from '../components/Dialog.vue'
import Markdown from '../components/Markdown.vue'

type Link = { title: string; url: string }
const tabs = { Note: FileText, File: Upload, URL: Globe, Find: Search }
const tab = ref<keyof typeof tabs>('Note')
const form = ref<Note>()
const preview = ref(false)
const file = ref<File>()
const url = ref('')
const query = ref('')
const results = ref<Link[]>([])
function start() {
  file.value = undefined
  url.value = ''
  preview.value = false
  tab.value = 'Note'
  form.value = { id: '', title: '', body: '' }
}
async function open(id: string) {
  await run('Reading source…', async () => {
    start()
    form.value = await get<Note>('source/' + id)
    preview.value = true
  })
}
watch(route, ([,id]) => { if (id) open(id) }, { immediate: true })

function chooseFile(e: Event) {
  file.value = (e.target as HTMLInputElement).files?.[0]
  if (file.value && form.value) form.value.title = file.value.name.replace(/\.[^.]+$/, '')
}
function readPDF(f: File) {
  return new Promise<string>((resolve, reject) => {
    const reader = new FileReader()
    reader.onload = () => resolve(String(reader.result).split(',')[1])
    reader.onerror = () => reject(new Error('Could not read the file.'))
    reader.readAsDataURL(f)
  })
}
function save(link?: Link) {
  run('Saving source…', async () => {
    const item = { ...form.value, url: '', pdf: undefined as string | undefined }
    if (link) {
      item.title = link.title
      item.url = link.url
    } else if (tab.value === 'URL') item.url = url.value
    else if (tab.value === 'File' && file.value) {
      const f = file.value
      if (f.size > 16 * 1024 * 1024) throw new Error('Choose a file under 16 MB.')
      if (f.name.toLowerCase().endsWith('.pdf')) item.pdf = await readPDF(f)
      else item.body = await f.text()
    }
    await post('source', item)
    form.value = undefined
  })
}
function find() {
  run('Searching the web…', async () => {
    results.value = await post('search', { query: query.value }, false)
  })
}
</script>

<template>
  <div class="page-head spread">
    <div><h1>Sources</h1><p>Keep material here, then select it when creating or editing a path.</p></div>
    <button class="btn primary" @click="start"><Plus />Add source</button>
  </div>
  <div class="list">
    <button v-for="n in vault.sources" :key="n.id" class="list-row row" @click="open(n.id)">
      <FileText />{{ n.title }}<small class="end">{{ n.pdf ? 'PDF' : 'Markdown' }}</small>
    </button>
    <p v-if="!vault.sources.length">Add a PDF, a link, or your own notes to start your library.</p>
  </div>
  <Dialog v-if="form" :title="preview ? form.title : form.id ? 'Edit source' : 'Add source'" wide @close="form = undefined">
    <div v-if="preview" class="stack">
      <div class="row">
        <button class="btn" @click="preview = false">Edit notes</button>
        <a v-if="vault.sources.find(n => n.id === form?.id)?.pdf" class="btn" :href="'/api/pdf/' + form.id" target="_blank">
          <ExternalLink />Open PDF
        </a>
      </div>
      <Markdown :text="form.body" />
    </div>
    <template v-else>
      <div v-if="!form.id" class="tabs row">
        <button v-for="(icon, name) in tabs" :key="name" class="row" :aria-current="tab === name ? 'page' : undefined"
          @click="tab = name; error = ''"><component :is="icon" />{{ name }}</button>
      </div>
      <form v-if="tab === 'Find'" class="stack" @submit.prevent="find">
        <label>Search the web with Codex<input v-model="query" required placeholder="e.g. an introduction to Go concurrency" /></label>
        <button class="btn primary" :disabled="!!busy">Find sources</button>
        <div v-for="item in results" :key="item.url" class="spread">
          <a class="link" :href="item.url" target="_blank" rel="noreferrer">{{ item.title }}</a>
          <button type="button" class="btn" :disabled="!!busy" @click="save(item)"><ArrowDownToLine />Import</button>
        </div>
      </form>
      <form v-else class="stack" @submit.prevent="save()">
        <label v-if="tab === 'File'">Markdown, plain text or PDF
          <input type="file" accept=".md,.txt,.pdf" required @change="chooseFile" /></label>
        <label v-if="tab === 'URL'">Web address<input v-model="url" type="url" placeholder="https://…" required /></label>
        <label>Title<input v-model="form.title" :required="tab !== 'URL'" :placeholder="tab === 'URL' ? 'Use page title' : ''" /></label>
        <label v-if="tab === 'Note'">Notes<textarea v-model="form.body" rows="10" placeholder="Write or paste Markdown…" required /></label>
        <button class="btn primary" :disabled="!!busy">Save source</button>
      </form>
    </template>
  </Dialog>
</template>
