<script setup lang="ts">
import { computed, ref, useId } from 'vue'

import { useLanguage } from './language'

const props = defineProps<{ language?: string }>()
const lang = useLanguage(props)
const copy = {
  cs: {
    prompt: 'Za první poločas se ze 128 mateřských jader rozpadne v průměru 64. Kolik se jich rozpadne za druhý?',
    time: 'Počet uplynulých poločasů', expected: 'Očekávané počty jader',
    parent: 'Mateřská', daughter: 'Dceřiná', lost: 'Rozpady za poslední poločas', start: 'Uzavření minerálu',
    why: 'Každé zbývající mateřské jádro se během dalšího poločasu rozpadne s pravděpodobností 50 %. Mateřských jader ubývá, takže i rozpadů je v průměru méně.',
    model: 'Minerál je uzavřený systém. Na začátku neobsahuje žádná dceřiná jádra. Každým rozpadem vzniká jedno stabilní dceřiné jádro.',
    question: 'Kdy připadá na jedno mateřské jádro sedm dceřiných?',
    answer: 'Po třech poločasech. Zbývá osmina mateřských jader: 128 → 64 → 32 → 16. Zbylých 112 jader je dceřiných. Jde o průměry, v konkrétním vzorku se počty mohou lišit.',
  },
  sk: {
    prompt: 'Za prvý polčas sa zo 128 materských jadier rozpadne v priemere 64. Koľko sa ich rozpadne za druhý?',
    time: 'Počet uplynutých polčasov', expected: 'Očakávané počty jadier',
    parent: 'Materské', daughter: 'Dcérske', lost: 'Rozpady za posledný polčas', start: 'Uzavretie minerálu',
    why: 'Každé zostávajúce materské jadro sa počas ďalšieho polčasu rozpadne s pravdepodobnosťou 50 %. Materských jadier ubúda, takže aj rozpadov je v priemere menej.',
    model: 'Minerál je uzavretý systém. Na začiatku neobsahuje žiadne dcérske jadrá. Každým rozpadom vzniká jedno stabilné dcérske jadro.',
    question: 'Kedy pripadá na jedno materské jadro sedem dcérskych?',
    answer: 'Po troch polčasoch. Zostáva osmina materských jadier: 128 → 64 → 32 → 16. Zvyšných 112 jadier je dcérskych. Ide o priemery, v konkrétnej vzorke sa počty môžu líšiť.',
  },
  en: {
    prompt: 'Of 128 parent nuclei, 64 decay on average in the first half-life. How many decay in the second?',
    time: 'Half-lives elapsed', expected: 'Expected numbers of nuclei',
    parent: 'Parent', daughter: 'Daughter', lost: 'Decays in the last half-life', start: 'Mineral closes',
    why: 'Each remaining parent nucleus has a 50% chance of decaying over the next half-life. With fewer parents left, we expect fewer decays.',
    model: 'The mineral is a closed system. It starts with no daughter nuclei. Each decay produces one stable daughter nucleus.',
    question: 'When are there seven daughters for every parent?',
    answer: 'After three half-lives. One eighth of the parents remain: 128 → 64 → 32 → 16. The other 112 are daughters. These are averages; counts in an individual sample can vary.',
  },
}
const t = computed(() => copy[lang.value])
const id = useId()
const elapsed = ref(1)
const total = 128
const parents = computed(() => total / 2 ** elapsed.value)
</script>

<template>
  <div class="stack" :lang="lang">
    <strong>{{ t.prompt }}</strong>
    <div class="box stack">
      <div class="row wrap sample">
        <svg viewBox="0 0 320 160" aria-hidden="true">
          <g v-for="i in total" :key="i"
            :transform="`translate(${10 + 20 * Math.floor((i - 1) / 8)} ${10 + 20 * ((i - 1) % 8)})`">
            <circle v-if="i <= parents" r="6.5" fill="var(--accent)" />
            <path v-else d="M0 -7 7 0 0 7 -7 0Z" fill="none" stroke="var(--teal)" stroke-width="2" />
          </g>
        </svg>
        <div class="counts" role="status" aria-atomic="true">
          <small>{{ t.expected }}</small>
          <div class="spread parent"><span class="row">{{ t.parent }}</span><strong>{{ parents }}</strong></div>
          <div class="spread daughter"><span class="row">{{ t.daughter }}</span><strong>{{ total - parents }}</strong></div>
          <div v-if="elapsed" class="spread change">
            {{ t.lost }} <b>{{ parents * 2 }} − {{ parents }} = {{ parents }}</b>
          </div>
          <div v-else class="change">{{ t.start }}</div>
        </div>
      </div>
      <div>
        <label :for="id" class="spread">{{ t.time }} <b aria-hidden="true">{{ elapsed }}</b></label>
        <input :id="id" v-model.number="elapsed" type="range" min="0" max="7" step="1" />
        <div class="spread ticks" aria-hidden="true">
          <span v-for="n in 8" :key="n" :class="{ current: elapsed === n - 1 }">{{ n - 1 }}</span>
        </div>
      </div>
    </div>
    <p><strong>{{ t.why }}</strong> {{ t.model }}</p>
    <details>
      <summary>{{ t.question }}</summary>
      <p>{{ t.answer }}</p>
    </details>
  </div>
</template>

<style scoped>
.sample { gap: 20px }
svg { flex: 1 1 320px; min-width: 0; max-height: 200px; background: var(--bg); border-radius: 6px; padding: 8px }
.counts { flex: 1 1 270px; font-variant-numeric: tabular-nums }
.counts strong { font-size: 30px }
.parent, .current, label b { color: var(--accent) }
.daughter { color: var(--teal) }
.counts span::before { content: ''; width: 12px; height: 12px; background: currentColor; border-radius: 50% }
.daughter span::before { background: none; border: 2px solid; border-radius: 0; transform: rotate(45deg); box-sizing: border-box }
.change { flex-wrap: wrap; border-top: 1px solid var(--line); padding-top: 12px; margin-top: 10px; gap: 4px }
b, .ticks { font: 500 14px var(--mono) }
b { white-space: nowrap }
input[type=range] { height: 44px; display: block }
.ticks { color: var(--muted); padding: 0 4px }
.current { font-weight: 750 }
p strong { color: var(--ink); font-weight: 450 }
summary { padding: 12px 0 }
details { padding: 0 }
</style>
