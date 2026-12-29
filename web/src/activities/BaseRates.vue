<script setup lang="ts">
import { computed, ref } from 'vue'
import { tiles } from './models'
import { useLanguage } from './language'

const props = defineProps<{ language?: string }>()
const lang = useLanguage(props)
const text = {
  en: {
    predict: 'If cracks rise from 1% to 10%, will most flagged tiles be cracked? Change only the shipment to check.',
    base: 'Cracked in shipment', hit: 'Flagged if cracked', falseAlarm: 'Flagged if intact',
    shipment: 'Expected counts for 10,000 tiles', reset: 'Reset',
    cracked: 'Cracked', intact: 'Intact', total: 'Total', flagged: 'Flagged', passed: 'Passed',
    share: 'Cracked among flagged tiles',
    none: 'No tiles are flagged. With a denominator of zero, the share is undefined.',
    insight: 'How well does the machine detect cracks? Start with all cracked tiles. How reliable is an alert? Start with all flagged tiles, including false alarms.',
  },
  cs: {
    predict: 'Když podíl prasklých dlaždic vzroste z 1 % na 10 %, bude většina označených dlaždic prasklá? Změň jen složení zásilky.',
    base: 'Podíl prasklých v zásilce', hit: 'Označené z prasklých', falseAlarm: 'Označené z neporušených',
    shipment: 'Očekávané počty pro 10 000 dlaždic', reset: 'Obnovit',
    cracked: 'Prasklé', intact: 'Neporušené', total: 'Celkem', flagged: 'Označené', passed: 'Prošly',
    share: 'Podíl prasklých mezi označenými',
    none: 'Stroj neoznačí žádnou dlaždici. Jmenovatel je nulový, takže podíl není definován.',
    insight: 'Kolik prasklin stroj odhalí? Základem jsou všechny prasklé dlaždice. Jak věřit výstraze? Základem jsou všechny označené dlaždice, i ty neporušené.',
  },
  sk: {
    predict: 'Keď podiel prasknutých dlaždíc stúpne z 1 % na 10 %, bude väčšina označených dlaždíc prasknutá? Zmeň iba zloženie zásielky.',
    base: 'Podiel prasknutých v zásielke', hit: 'Označené z prasknutých', falseAlarm: 'Označené z neporušených',
    shipment: 'Očakávané počty pre 10 000 dlaždíc', reset: 'Obnoviť',
    cracked: 'Prasknuté', intact: 'Neporušené', total: 'Spolu', flagged: 'Označené', passed: 'Prešli',
    share: 'Podiel prasknutých medzi označenými',
    none: 'Stroj neoznačí žiadnu dlaždicu. Menovateľ je nulový, takže podiel nie je definovaný.',
    insight: 'Koľko prasklín stroj odhalí? Základom sú všetky prasknuté dlaždice. Nakoľko veriť výstrahe? Základom sú všetky označené dlaždice, aj tie neporušené.',
  },
}
const t = computed(() => text[lang.value])
const defaults = { base: 1, hit: 90, falseAlarm: 2 }
const rates = ref({ ...defaults })
const batch = computed(() => tiles(rates.value))

// Each row represents 1% of the shipment; each column represents 1% of either group.
const grid = Array.from({ length: 101 }, (_, i) => `M${i} 0v100M0 ${i}h100`).join('')

function count(n: number) {
  return n.toLocaleString(lang.value)
}

function percent(fraction: number) {
  return fraction.toLocaleString(lang.value, { style: 'percent', maximumFractionDigits: 2 })
}
</script>

<template>
  <div class="stack" :lang="lang">
    <div class="spread wrap">
      <strong class="grow">{{ t.predict }}</strong>
      <button class="btn" type="button" @click="rates = { ...defaults }">{{ t.reset }}</button>
    </div>
    <div class="controls">
      <label v-for="(_, key) in defaults" :key="key">
        <span class="spread">{{ t[key] }} <b aria-hidden="true">{{ percent(rates[key] / 100) }}</b></span>
        <input v-model.number="rates[key]" type="range" min="0" max="100" step="1"
          :aria-valuetext="percent(rates[key] / 100)">
      </label>
    </div>
    <div class="box spread wrap shipment">
      <svg viewBox="0 0 100 100" aria-hidden="true">
        <rect width="100" height="100" fill="#525461" />
        <rect width="100" :height="rates.base" fill="var(--accent)" />
        <rect :width="rates.hit" :height="rates.base" fill="var(--teal)" />
        <rect :y="rates.base" :width="rates.falseAlarm" :height="100 - rates.base" fill="var(--red)" />
        <path :d="grid" stroke="var(--bg)" stroke-width=".27" />
      </svg>
      <div class="stack results">
        <table>
          <caption>{{ t.shipment }}</caption>
          <thead>
            <tr><td></td><th scope="col">{{ t.total }}</th><th scope="col">{{ t.flagged }}</th><th scope="col">{{ t.passed }}</th></tr>
          </thead>
          <tbody>
            <tr>
              <th scope="row">{{ t.cracked }}</th>
              <td>{{ count(batch.cracked) }}</td><td class="true">{{ count(batch.trueFlags) }}</td>
              <td class="missed">{{ count(batch.cracked - batch.trueFlags) }}</td>
            </tr>
            <tr>
              <th scope="row">{{ t.intact }}</th>
              <td>{{ count(10000 - batch.cracked) }}</td><td class="false">{{ count(batch.falseFlags) }}</td>
              <td>{{ count(10000 - batch.cracked - batch.falseFlags) }}</td>
            </tr>
          </tbody>
        </table>
        <div role="status" aria-atomic="true">
          <div class="spread wrap">
            <strong>{{ t.share }}</strong>
            <b v-if="batch.share !== null" class="answer">{{ percent(batch.share) }}</b>
          </div>
          <template v-if="batch.share !== null">
            <div class="bar" aria-hidden="true"><div :style="{ width: `${batch.share * 100}%` }"></div></div>
            <div class="formula">
              {{ count(batch.trueFlags) }} / (<span class="true">{{ count(batch.trueFlags) }}</span> +
              <span class="false">{{ count(batch.falseFlags) }}</span>) = {{ count(batch.trueFlags) }} / {{ count(batch.flags) }}
            </div>
          </template>
          <p v-else>{{ t.none }}</p>
        </div>
        <p>{{ t.insight }}</p>
      </div>
    </div>
  </div>
</template>

<style scoped>
.controls { display: grid; grid-template-columns: repeat(auto-fit, minmax(min(100%, 220px), 1fr)); gap: 4px 22px }
label { align-self: end }
label b { color: var(--accent); white-space: nowrap }
label input { display: block; height: 32px; margin-top: 0 }
.shipment { gap: 22px; font-variant-numeric: tabular-nums }
svg { width: min(100%, 300px); margin: auto }
.results { flex: 1 1 340px; gap: 12px }
table { border-collapse: collapse; text-align: right }
caption, tbody th { text-align: left }
caption { font-weight: 580; padding-bottom: 5px }
th, td { padding: 5px 0; border-bottom: 1px solid var(--line) }
thead th { font-size: 13px; font-weight: 450; color: var(--muted) }
.true, .answer { color: var(--teal) }
.false { color: var(--red) }
.missed { color: var(--accent) }
.answer { font-size: 24px }
.bar { margin: 6px 0 10px; background: var(--red); border-radius: 3px; overflow: hidden }
.bar div { height: 14px; background: var(--teal) }
.formula { font: 14px var(--mono) }
@media (max-width: 420px) {
  table, thead th { font-size: 12px }
  .formula { font-size: 12px }
}
</style>
