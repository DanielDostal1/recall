<script lang="ts">
import MarkdownIt from 'markdown-it'
import hljs from 'highlight.js/lib/core'
import go from 'highlight.js/lib/languages/go'
import sql from 'highlight.js/lib/languages/sql'

hljs.registerLanguage('go', go)
hljs.registerLanguage('sql', sql)
const md = new MarkdownIt({ html: false, breaks: false }).disable('image')
md.renderer.rules.link_open = (tokens, i, options, env, self) => {
  tokens[i].attrSet('target', '_blank')
  tokens[i].attrSet('rel', 'noreferrer')
  return self.renderToken(tokens, i, options)
}
md.renderer.rules.fence = (tokens, i) => {
  const token = tokens[i]
  const language = token.info.trim().split(/\s/)[0].toLowerCase()
  const label = language === 'go' ? 'Go' : language.toUpperCase() || 'Code'
  const code = token.content.replace(/\n$/, '')
  const content = hljs.getLanguage(language)
    ? hljs.highlight(code, { language }).value : md.utils.escapeHtml(code)
  const lines = code.split('\n').map((_, i) => i + 1).join('\n')
  return `<section class="snippet"><header class="spread">
    <span>${md.utils.escapeHtml(label)}</span>
    <button class="copy text-btn" aria-label="Copy code">
      <svg width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7">
        <rect x="8" y="8" width="13" height="13" rx="2"/><path d="M15 5V4Q15 2 13 2H4Q2 2 2 4V13Q2 15 5 15"/>
      </svg><span>Copy</span>
    </button></header>
    <pre><span class="lines" aria-hidden="true">${lines}</span><code>${content}</code></pre></section>`
}
</script>

<script setup lang="ts">
import { computed } from 'vue'
const props = defineProps<{ text: string }>()
const content = computed(() => md.render(props.text || ''))
async function copy(event: MouseEvent) {
  const btn = (event.target as Element).closest('.copy')
  if (!btn) return
  const label = btn.querySelector('span')!
  try {
    await navigator.clipboard.writeText(btn.closest('.snippet')!.querySelector('code')!.textContent!)
    label.textContent = 'Copied'
  } catch { label.textContent = 'Copy failed' }
  setTimeout(() => { label.textContent = 'Copy' }, 1600)
}
</script>

<template>
  <div class="prose" v-html="content" @click="copy" />
</template>
