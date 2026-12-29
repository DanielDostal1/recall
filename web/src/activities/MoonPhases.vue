<script setup lang="ts">
import { computed, ref, useId } from 'vue'
import { lunarPhase } from './models'
import { useLanguage } from './language'

const props = defineProps<{ language?: string }>()
const lang = useLanguage(props)
const copy = {
  en: {
    prompt: 'Which half Moon is highest near sunrise? Predict, then compare the two quarters.',
    orbit: 'Above the North Pole', sky: 'From Earth · north up', sun: 'Sunlight',
    geometry: 'Sunlight comes from the right. The Moon moves counterclockwise from the right, with its right half always lit.',
    angle: 'Angle from new Moon', day: 'Day', lit: 'of disk lit', right: 'right', left: 'left',
    phases: ['New Moon', 'Waxing crescent', 'First quarter', 'Waxing gibbous', 'Full Moon', 'Waning gibbous', 'Last quarter', 'Waning crescent'],
    times: ['Rises', 'Highest', 'Sets'],
    insight: 'Sunlight reaches half the globe. As the Moon moves, how much of that half faces us?',
    model: 'Idealized circular orbit, sizes exaggerated, no eclipses. Local solar times are approximate. The disk can appear tilted in your sky.',
  },
  cs: {
    prompt: 'Ve které čtvrti je Měsíc nejvýš za svítání? Nejprve si tipni, pak porovnej obě čtvrti.',
    orbit: 'Nad severním pólem', sky: 'Ze Země · sever nahoře', sun: 'Světlo Slunce',
    geometry: 'Světlo přichází zprava. Měsíc začíná vpravo a obíhá proti směru hodinových ručiček. Osvětlená je vždy pravá polovina.',
    angle: 'Úhel od novu', day: 'Den', lit: 'kotouče ve světle', right: 'vpravo', left: 'vlevo',
    phases: ['Nov', 'Dorůstající srpek', 'První čtvrť', 'Dorůstá do úplňku', 'Úplněk', 'Ubývá po úplňku', 'Poslední čtvrť', 'Ubývající srpek'],
    times: ['Vychází', 'Nejvýš', 'Zapadá'],
    insight: 'Slunce osvětluje polovinu Měsíce. Jak velkou část této poloviny vidíme během oběhu ze Země?',
    model: 'Zjednodušená kruhová dráha, zvětšená tělesa, bez zatmění. Místní sluneční časy jsou přibližné. Na obloze může být kotouč pootočený.',
  },
  sk: {
    prompt: 'V ktorej štvrti je Mesiac najvyššie na úsvite? Najprv si tipni, potom porovnaj obe štvrte.',
    orbit: 'Nad severným pólom', sky: 'Zo Zeme · sever hore', sun: 'Svetlo Slnka',
    geometry: 'Svetlo prichádza sprava. Mesiac začína vpravo a obieha proti smeru hodinových ručičiek. Osvetlená je vždy pravá polovica.',
    angle: 'Uhol od novu', day: 'Deň', lit: 'kotúča vo svetle', right: 'vpravo', left: 'vľavo',
    phases: ['Nov', 'Dorastajúci kosáčik', 'Prvá štvrť', 'Dorastá do splnu', 'Spln', 'Ubúda po splne', 'Posledná štvrť', 'Ubúdajúci kosáčik'],
    times: ['Vychádza', 'Najvyššie', 'Zapadá'],
    insight: 'Slnko osvetľuje polovicu Mesiaca. Akú časť tejto polovice vidíme počas obehu zo Zeme?',
    model: 'Zjednodušená kruhová dráha, zväčšené telesá, bez zatmení. Miestne slnečné časy sú približné. Na oblohe môže byť kotúč pootočený.',
  },
}
const t = computed(() => copy[lang.value])
const id = useId()
const angle = ref(135)
const phase = computed(() => {
  const { a, index, cos, percent, times } = lunarPhase(angle.value)
  // The projected day/night boundary is a half ellipse, straight at either quarter.
  const radius = a % 180 === 90 ? 0 : 80 * Math.abs(cos)
  const side = a % 180 ? ` · ${a < 180 ? t.value.right : t.value.left}` : ''
  return {
    name: t.value.phases[index],
    fraction: `${percent} % ${t.value.lit}${side}`,
    day: (angle.value * 29.5 / 360).toLocaleString(lang.value, { maximumFractionDigits: 1 }),
    path: `M0 -80 A80 80 0 0 1 0 80 A${radius} 80 0 0 ${cos < 0 ? 1 : 0} 0 -80Z`,
    times,
  }
})
</script>

<template>
  <div class="stack" :lang="lang">
    <strong>{{ t.prompt }}</strong>
    <div class="box">
      <div class="views">
        <div>
          <strong>{{ t.orbit }}</strong>
          <svg viewBox="0 0 340 226" role="img" :aria-label="`${t.geometry} ${t.angle}: ${angle}°`">
            <g transform="translate(137 113)">
              <circle r="91" fill="none" stroke="#787990" stroke-width="1.5" />
              <g v-for="i in 8" :key="i" :transform="`rotate(${45*i})`">
                <circle cx="91" r="3" fill="#aaaec5" />
              </g>
              <path d="M91 0H0" stroke="#ffd28a" stroke-dasharray="3 4" />
              <path d="M-65 -64l11 -2 -3 -9Z M65 64l-11 2 3 9Z" fill="#ccc4ff" />
              <g :transform="`rotate(${-angle})`">
                <path d="M0 0H91" stroke="var(--accent)" stroke-width="2" />
                <g :transform="`translate(91 0) rotate(${angle})`">
                  <circle r="16" fill="#313647" stroke="#b6abc9" />
                  <path d="M0 -16A16 16 0 0 1 0 16Z" fill="#fff2d6" />
                  <path d="M7 -9a3 3 0 1 0 .1 0M5 5a2 2 0 1 0 .1 0" fill="#c5bcae" />
                </g>
              </g>
              <circle r="23" fill="#233357" stroke="#8bd3ff" />
              <path d="M0 -23A23 23 0 0 1 0 23Z" fill="#508cc8" />
              <path d="M0 -20l7 3 3 6 -4 5 5 5 6 -3 4 5 -4 8 -8 3 -5 -5 1 -6 -5 -4Z M0 12l6 3 -6 7Z" fill="#81dbbe" />
              <path d="M-6 -5l5 -3 5 6 -5 5 -6 -2Z M3 -17q9 1 13 10" fill="#d2ebff" />
            </g>
            <g fill="#ffd28a">
              <text x="286" y="46" font-size="13" text-anchor="middle">{{ t.sun }}</text>
              <path v-for="y in [65, 89, 113, 137, 161]" :key="y" :transform="`translate(259 ${y})`"
                d="M65 0H0m7 -5L0 0l7 5" fill="none" stroke="currentColor" color="#ffd28a" stroke-width="1.6" />
            </g>
          </svg>
        </div>
        <div>
          <strong>{{ t.sky }}</strong>
          <svg viewBox="-110 -90 220 180" aria-hidden="true">
            <defs>
              <clipPath :id="id"><path :d="phase.path" :transform="`scale(${angle > 180 ? -1 : 1} 1)`" /></clipPath>
              <radialGradient :id="`${id}-rock`">
                <stop stop-color="#fff5df" />
                <stop offset=".85" stop-color="#e1dcd3" />
                <stop offset="1" stop-color="#b5b3bb" />
              </radialGradient>
            </defs>
            <circle r="80" fill="#202333" stroke="#505469" />
            <g :clip-path="`url(#${id})`">
              <circle r="80" :fill="`url(#${id}-rock)`" />
              <g fill="#646372" opacity=".42">
                <path d="M-71 -19Q-67 -43 -50 -38L-43 -34Q-26 -63 -7 -42T-13 -9L-25 -14 -35 -6 -45 -9 -43 4 -58 18 -66 9 -61 -5Z" />
                <path d="M9 -29Q16 -52 35 -37L38 -24Q55 -22 51 -4L62 8 52 15 43 8 35 17 26 10 29 -1 17 -8 20 -17Z" />
                <ellipse cx="57" cy="-28" rx="8" ry="10" />
                <ellipse cx="-38" cy="27" rx="14" ry="10" />
                <path d="M-43 -54Q-20 -71 15 -59L4 -54 -21 -56Z" />
              </g>
              <path d="M-15 51L-54 4 -17 46 -20 11 -14 46 21 5 -11 49 53 33 -10 52 21 70 -14 54 -28 74Z" fill="#fff" opacity=".6" />
              <circle v-for="([x,y,r], i) in [[-15,51,5],[-31,-2,5],[6,22,4],[33,35,7],[37,48,3],[-57,35,3],[4,-50,3],[65,22,4],[-28,47,2],[13,40,2],[21,56,4],[-4,65,3]]"
                :key="i" :cx="x" :cy="y" :r="r" fill="#a5a1a0" stroke="#fff9ed" stroke-width="1.6" />
            </g>
          </svg>
          <div aria-live="polite" aria-atomic="true">
            <strong>{{ phase.name }}</strong>
            <div class="fraction">{{ phase.fraction }}</div>
          </div>
        </div>
      </div>
      <div class="times">
        <div v-for="(label, i) in t.times" :key="label">
          <small>{{ label }}</small> <span>≈ {{ phase.times[i] }}</span>
        </div>
      </div>
      <div class="controls">
        <label>
          <span class="spread wrap">{{ t.angle }} <span>{{ angle }}° · {{ t.day }} {{ phase.day }}</span></span>
          <input v-model.number="angle" type="range" min="0" max="360" step="15" :aria-label="t.angle"
            :aria-valuetext="`${angle}°, ${phase.name}, ${phase.fraction}`" />
        </label>
        <div class="presets">
          <button v-for="a in [0, 90, 180, 270]" :key="a" type="button" class="btn"
            :aria-pressed="angle % 360 === a" @click="angle = a">
            {{ t.phases[a / 45] }}
          </button>
        </div>
      </div>
    </div>
    <div>{{ t.insight }}<br /><small>{{ t.model }}</small></div>
  </div>
</template>

<style scoped>
.box { padding: 0; overflow: hidden; container-type: inline-size }
.views, .times, .presets { display: grid; text-align: center }
.views { grid-template-columns: 1.15fr 1fr; background: radial-gradient(ellipse at 70% 40%, #1c2033, #0d1019) }
.views > div { padding: 12px 4px }
.views > div + div { border-left: 1px solid var(--border) }
svg { display: block; width: 100%; height: 224px }
.views > div + div svg { height: 178px }
.fraction { color: var(--teal); font-size: 13px }
.times { grid-template-columns: repeat(3, 1fr); padding: 9px 0; border-block: 1px solid var(--border) }
.times span { display: inline-block; font: 13px var(--mono); white-space: nowrap }
.controls { padding: 12px 16px 16px }
.spread span { color: var(--accent); font-variant-numeric: tabular-nums }
label > input[type=range] { height: 38px; margin: 0 }
.presets { grid-template-columns: repeat(4, 1fr); gap: 8px }
.btn { padding: 4px; min-height: 40px; height: auto; white-space: normal }
.btn[aria-pressed=true] { border-color: var(--accent); color: var(--accent); background: var(--tint) }
@container (max-width: 570px) {
  .views { grid-template-columns: 1fr }
  .views > div + div { border-left: 0; border-top: 1px solid var(--border) }
  svg { height: 174px }
  .views > div + div svg { height: 140px }
  .times small { display: block }
  .presets { grid-template-columns: repeat(2, 1fr) }
}
</style>
