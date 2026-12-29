<script setup lang="ts">
import { computed, ref, useId } from 'vue'
import { telescope } from './models'
import { useLanguage } from './language'

const props = defineProps<{ language?: string }>()
const lang = useLanguage(props)
const text = {
  cs: {
    predict: 'Rozlišíš obě hvězdy, když zvětšíš průměr objektivu z 10 na 20 cm? Odhadni, kolikrát víc světla zachytíš.',
    diameter: 'Průměr objektivu', wavelength: 'Vlnová délka', seeing: 'Rozmazání atmosférou', space: 'Bez atmosféry',
    pair: 'Dvě stejně jasné hvězdy', sketch: 'Schéma', area: 'Sběrná plocha', angle: 'Rayleighova mez',
    limit: 'Odhad meze rozlišení', split: 'Hvězdy lze rozlišit', merged: 'Hvězdy splývají',
    air: 'Rozlišení teď omezuje atmosféra. Větší objektiv dál sbírá víc světla.',
    optics: 'Rozlišení teď omezuje ohyb světla. Zkus kratší vlnovou délku. Co se změní při seeingu 1,5″?',
    model: 'Jak číst výsledky',
    explanation: 'Pro ideální kruhový objektiv bez centrálního zastínění platí A = πD²/4 a θ ≈ 1,22 λ/D v radiánech (λ a D ve stejných jednotkách). Čím menší úhel, tím jemnější detail rozlišíš.',
    estimate: 'Bez adaptivní optiky bereme za mez větší z hodnot θ a seeingu. Seeing při změně vlnové délky držíme stálý. Odstup hvězd 1″ musí této mezi alespoň odpovídat. Schéma ukazuje rozmazání, jas je upravený.',
  },
  sk: {
    predict: 'Rozlíšiš obe hviezdy, keď zväčšíš priemer objektívu z 10 na 20 cm? Odhadni, koľkokrát viac svetla zachytíš.',
    diameter: 'Priemer objektívu', wavelength: 'Vlnová dĺžka', seeing: 'Rozmazanie atmosférou', space: 'Bez atmosféry',
    pair: 'Dve rovnako jasné hviezdy', sketch: 'Schéma', area: 'Zberná plocha', angle: 'Rayleighova medza',
    limit: 'Odhad medze rozlíšenia', split: 'Hviezdy možno rozlíšiť', merged: 'Hviezdy splývajú',
    air: 'Rozlíšenie teraz obmedzuje atmosféra. Väčší objektív naďalej zbiera viac svetla.',
    optics: 'Rozlíšenie teraz obmedzuje ohyb svetla. Skús kratšiu vlnovú dĺžku. Čo sa zmení pri seeingu 1,5″?',
    model: 'Ako čítať výsledky',
    explanation: 'Pre ideálny kruhový objektív bez centrálneho zatienenia platí A = πD²/4 a θ ≈ 1,22 λ/D v radiánoch (λ a D v rovnakých jednotkách). Čím menší uhol, tým jemnejší detail rozlíšiš.',
    estimate: 'Bez adaptívnej optiky berieme za medzu väčšiu z hodnôt θ a seeingu. Seeing pri zmene vlnovej dĺžky držíme stály. Odstup hviezd 1″ musí dosiahnuť aspoň túto medzu. Schéma ukazuje rozmazanie, jas je upravený.',
  },
  en: {
    predict: 'Will doubling the aperture from 10 to 20 cm separate the stars? Predict how much more light you’ll collect.',
    diameter: 'Aperture diameter', wavelength: 'Wavelength', seeing: 'Atmospheric seeing', space: 'No atmosphere',
    pair: 'Two equally bright stars', sketch: 'Schematic', area: 'Collecting area', angle: 'Rayleigh limit',
    limit: 'Estimated resolution limit', split: 'Stars resolved', merged: 'Stars blend together',
    air: 'Seeing now limits resolution. A larger aperture still gathers more light.',
    optics: 'Diffraction now limits resolution. Try a shorter wavelength. What changes with 1.5″ seeing?',
    model: 'How to read the results',
    explanation: 'For an ideal unobstructed circular aperture, A = πD²/4 and θ ≈ 1.22 λ/D in radians (λ and D in the same units). A smaller angle means finer detail.',
    estimate: 'Without adaptive optics we approximate the limit by the larger of θ and seeing. We hold seeing fixed as wavelength changes. The 1″ separation must meet or exceed this limit. The sketch shows blur with brightness adjusted.',
  },
}
const t = computed(() => text[lang.value])
const diameter = ref(10)
const wavelength = ref(550)
const seeing = ref(0)
const optics = computed(() => telescope(diameter.value, wavelength.value, seeing.value))
const limit = computed(() => optics.value.limit)
const glow = useId()

function format(value: number, digits: number) {
  return value.toLocaleString(lang.value, { minimumFractionDigits: digits, maximumFractionDigits: digits })
}
const atmosphere = computed(() => seeing.value ? `${format(seeing.value, 1)}″` : t.value.space)
</script>

<template>
  <div class="stack" :lang="lang">
    <strong>{{ t.predict }}</strong>
    <div class="experiment">
      <div class="sky">
        <div class="spread wrap">{{ t.pair }} <small>{{ t.sketch }}</small></div>
        <svg viewBox="0 0 400 180" aria-hidden="true">
          <defs>
            <radialGradient :id="glow">
              <stop stop-color="#fff" />
              <stop offset=".25" stop-color="#dce8ff" stop-opacity=".73" />
              <stop offset=".5" stop-color="#9dbaff" stop-opacity=".29" />
              <stop offset=".75" stop-color="#829aff" stop-opacity=".06" />
              <stop offset="1" stop-color="#829aff" stop-opacity="0" />
            </radialGradient>
          </defs>
          <g v-if="limit <= 1">
            <circle v-for="x in [164, 236]" :key="x" :cx="x" cy="100" :r="78 * limit"
              :fill="`url(#${glow})`" style="mix-blend-mode: screen" />
          </g>
          <ellipse v-else cx="200" cy="100" :rx="78 * limit + 36" :ry="78 * limit" :fill="`url(#${glow})`" />
          <path d="M164 32V20H236V32" fill="none" stroke="currentColor" />
          <text x="200" y="15" fill="currentColor" text-anchor="middle" font-size="16">1″</text>
        </svg>
        <strong role="status">{{ limit <= 1 ? t.split : t.merged }} · 1″ {{ limit <= 1 ? '≥' : '&lt;' }} {{ format(limit, 3) }}″</strong>
      </div>
      <div class="box stack">
        <label>
          <span class="spread wrap">{{ t.diameter }} D <b>{{ diameter }} cm</b></span>
          <input v-model.number="diameter" type="range" min="10" max="50" :aria-valuetext="`${diameter} cm`">
        </label>
        <label>
          <span class="spread wrap">{{ t.wavelength }} λ <b>{{ wavelength }} nm</b></span>
          <input v-model.number="wavelength" type="range" min="400" max="800" step="10" :aria-valuetext="`${wavelength} nm`">
        </label>
        <label>
          <span class="spread wrap">{{ t.seeing }} <b>{{ atmosphere }}</b></span>
          <input v-model.number="seeing" type="range" min="0" max="2.5" step="0.1" :aria-valuetext="atmosphere">
        </label>
      </div>
    </div>
    <div class="spread wrap readings">
      <div><small>{{ t.area }}</small><b>{{ format(optics.area, 1) }} cm²</b></div>
      <div><small>{{ t.angle }}</small><b>{{ format(optics.rayleigh, 3) }}″</b></div>
      <div><small>{{ t.limit }}</small><b>{{ format(limit, 3) }}″</b></div>
    </div>
    <p>{{ seeing > optics.rayleigh ? t.air : t.optics }}</p>
    <details>
      <summary>{{ t.model }}</summary>
      <p>{{ t.explanation }}</p>
      <p>{{ t.estimate }}</p>
    </details>
  </div>
</template>

<style scoped>
.experiment { display: grid; grid-template-columns: repeat(auto-fit, minmax(min(100%, 310px), 1fr)); gap: 16px }
.sky {
  display: flex; flex-direction: column; justify-content: space-between; text-align: center;
  background: #080c18; border: 1px solid var(--border); border-radius: 9px; padding: 14px;
}
svg { display: block; width: 100%; max-height: 180px }
.sky strong { color: var(--teal) }
label .spread { gap: 4px }
input[type=range] { display: block; height: 40px }
b { color: var(--accent); font-variant-numeric: tabular-nums }
.readings b { display: block; color: var(--ink); font-size: 19px }
details p { margin-top: 10px }
</style>
