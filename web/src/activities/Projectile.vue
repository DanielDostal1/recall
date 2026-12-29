<script setup lang="ts">
import { computed, onUnmounted, ref, watch } from 'vue'
import { g, trajectory } from './models'
import { useLanguage } from './language'

const props = defineProps<{ language?: string }>()
const lang = useLanguage(props)
const text = computed(() => ({
  en: {
    predict: 'At the same speed, which throw lands first? Which travels farther?',
    model: 'Level ground · No air resistance', angle: 'Angle', speed: 'Speed',
    forward: 'Forward at launch', up: 'Up at launch', flight: 'Flight time', peak: 'Max height', range: 'Range',
    time: 'Elapsed time', play: 'Play', pause: 'Pause', resume: 'Resume', replay: 'Replay', step: 'Step',
    why: 'Why try 30° and 60°?',
    insight: 'At equal speed, angles that add to 90° swap the forward and upward velocities. The steeper throw stays aloft longer but moves forward more slowly. Both cover the same distance. Try 35° and 55°.',
  },
  cs: {
    predict: 'Který míč při stejné počáteční rychlosti dopadne dřív? Který doletí dál?',
    model: 'Rovný terén · Bez odporu vzduchu', angle: 'Úhel', speed: 'Rychlost',
    forward: 'Vodorovně při hodu', up: 'Vzhůru při hodu', flight: 'Doba letu', peak: 'Max. výška', range: 'Dolet',
    time: 'Uplynulý čas', play: 'Spustit', pause: 'Pozastavit', resume: 'Pokračovat', replay: 'Znovu', step: 'Krok',
    why: 'Proč zkusit 30° a 60°?',
    insight: 'Při stejné počáteční rychlosti se u úhlů se součtem 90° prohodí vodorovná a svislá složka rychlosti. Při strmějším hodu letí míč déle, ale vpřed se pohybuje pomaleji. Oba míče doletí stejně daleko. Zkus 35° a 55°.',
  },
  sk: {
    predict: 'Ktorá lopta pri rovnakej počiatočnej rýchlosti dopadne skôr? Ktorá doletí ďalej?',
    model: 'Rovný terén · Bez odporu vzduchu', angle: 'Uhol', speed: 'Rýchlosť',
    forward: 'Vodorovne pri hode', up: 'Nahor pri hode', flight: 'Čas letu', peak: 'Max. výška', range: 'Dolet',
    time: 'Uplynutý čas', play: 'Spustiť', pause: 'Pozastaviť', resume: 'Pokračovať', replay: 'Znova', step: 'Krok',
    why: 'Prečo skúsiť 30° a 60°?',
    insight: 'Pri rovnakej počiatočnej rýchlosti sa pri uhloch so súčtom 90° vymenia vodorovná a zvislá zložka rýchlosti. Pri strmšom hode letí lopta dlhšie, ale vpred sa pohybuje pomalšie. Obe lopty doletia rovnako ďaleko. Skús 35° a 55°.',
  },
})[lang.value])
const format = (n: number) => lang.value === 'en' ? n.toFixed(2) : n.toFixed(2).replace('.', ',')

const launches = ref([{ id: 'A', angle: 30, speed: 20 }, { id: 'B', angle: 60, speed: 20 }])
const flights = computed(() => launches.value.map(trajectory))
const metrics = ['forward', 'up', 'flight', 'peak', 'range'] as const
const units = { forward: 'm/s', up: 'm/s', flight: 's', peak: 'm', range: 'm' }
const duration = computed(() => Math.max(...flights.value.map(f => f.flight)))
const scale = computed(() => Math.min(...flights.value.flatMap(f => [420 / f.range, 200 / f.peak])))
const grid = computed(() => [0.5, 1, 2, 5, 10, 20, 50].find(m => m * scale.value >= 66) ?? 100)
const spacing = computed(() => grid.value * scale.value)
const tickLabel = (i: number) => (i * grid.value).toLocaleString(lang.value) + ' m'

const time = ref(0)
const positions = computed(() => flights.value.map(f => {
  const t = Math.min(time.value, f.flight)
  return { x: f.forward * t, y: g * t * (f.flight - t) / 2 }
}))
const playing = ref(false)
const motion = window.matchMedia('(prefers-reduced-motion: reduce)')
const reduced = ref(motion.matches)
let frame = 0
function pause() {
  cancelAnimationFrame(frame)
  playing.value = false
}
function play() {
  if (playing.value) return pause()
  if (time.value >= duration.value) time.value = 0
  if (reduced.value) {
    time.value = Math.min(duration.value, time.value + 0.1)
    return
  }
  const start = performance.now() - time.value * 1000
  playing.value = true
  function tick(now: number) {
    time.value = Math.min(duration.value, Math.max(time.value, (now - start) / 1000))
    if (time.value < duration.value) frame = requestAnimationFrame(tick)
    else pause()
  }
  frame = requestAnimationFrame(tick)
}
function seek(event: Event) {
  pause()
  time.value = (event.target as HTMLInputElement).valueAsNumber / 1000 * duration.value
}
function motionChanged() {
  pause()
  reduced.value = motion.matches
}
watch(flights, () => {
  pause()
  time.value = 0
})
motion.addEventListener('change', motionChanged)
document.addEventListener('visibilitychange', pause)
onUnmounted(() => {
  pause()
  motion.removeEventListener('change', motionChanged)
  document.removeEventListener('visibilitychange', pause)
})
</script>

<template>
  <div class="stack experiment" :lang="lang">
    <strong>{{ text.predict }}</strong>
    <div class="box bench">
      <div class="stack plot">
        <small>{{ text.model }} · g = {{ format(g) }} m/s²</small>
        <svg viewBox="-12 0 526 258" role="img" :aria-label="positions.map((p, i) =>
          `${launches[i].id}: x = ${format(p.x)} m, y = ${format(p.y)} m`).join('; ')">
          <g transform="translate(52 222)">
            <g v-for="i in Math.floor(424 / spacing)" :key="`x${i}`" :transform="`translate(${i * spacing} 0)`">
              <path d="M0 0V-208" />
              <text y="25" text-anchor="middle">{{ tickLabel(i) }}</text>
            </g>
            <g v-for="i in Math.floor(206 / spacing)" :key="`y${i}`" :transform="`translate(0 ${-i * spacing})`">
              <path d="M0 0H426" />
              <text x="-9" y="5" text-anchor="end">{{ tickLabel(i) }}</text>
            </g>
            <path d="M0 -209V0H428" stroke="var(--muted)" />
            <text y="25" text-anchor="middle">0</text>
            <g v-for="f in flights" :key="f.id" :class="f.id" stroke="currentColor">
              <path :d="`M0 0 Q${f.range * scale / 2} ${-2 * f.peak * scale} ${f.range * scale} 0`"
                stroke-width="3" :stroke-dasharray="f.id === 'B' ? '8 6' : undefined" />
              <circle :cx="f.range * scale / 2" :cy="-f.peak * scale" r="4" fill="var(--surface)" stroke-width="2" />
              <path :d="`M${f.range * scale} -6v12`" stroke-width="3" />
            </g>
            <g v-for="(p, i) in positions" :key="i" :transform="`translate(${p.x * scale} ${-p.y * scale})`">
              <circle v-if="i === 0" r="7" fill="var(--accent)" stroke="var(--bg)" stroke-width="2" />
              <rect v-else x="-10" y="-10" width="20" height="20" stroke="var(--teal)" stroke-width="3" />
            </g>
          </g>
        </svg>
        <div class="row">
          <button type="button" class="btn primary" @click="play">
            {{ playing ? text.pause : time >= duration ? text.replay : reduced ? text.step : time ? text.resume : text.play }}
          </button>
          <input class="grow" type="range" min="0" max="1000" :value="1000 * time / duration"
            :aria-label="text.time" :aria-valuetext="`${format(time)} s`" @pointerdown="pause" @input="seek">
          <span>{{ format(time) }} s</span>
        </div>
      </div>
      <div class="stack settings">
        <fieldset v-for="launch in launches" :key="launch.id" :class="launch.id" :aria-label="launch.id">
          <strong>{{ launch.id }}</strong>
          <label>
            <span class="spread">{{ text.angle }} <b>{{ launch.angle }}°</b></span>
            <input v-model.number="launch.angle" type="range" min="5" max="85" :aria-valuetext="`${launch.angle}°`">
          </label>
          <label>
            <span class="spread">{{ text.speed }} <b>{{ launch.speed }} m/s</b></span>
            <input v-model.number="launch.speed" type="range" min="5" max="40" :aria-valuetext="`${launch.speed} m/s`">
          </label>
        </fieldset>
        <table>
          <thead>
            <tr><td /><th scope="col" class="A">● A</th><th scope="col" class="B">□ B</th></tr>
          </thead>
          <tbody>
            <tr v-for="key in metrics" :key="key">
              <th scope="row">{{ text[key] }}</th>
              <td v-for="f in flights" :key="f.id">{{ format(f[key]) }} {{ units[key] }}</td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>
    <details>
      <summary>{{ text.why }}</summary>
      <p>{{ text.insight }}</p>
    </details>
  </div>
</template>

<style scoped>
.experiment { container-type: inline-size; font-variant-numeric: tabular-nums }
.bench { display: grid; grid-template-columns: minmax(0, 1fr) 308px; gap: 24px; align-items: center }
.plot { gap: 12px }
svg { width: 100%; fill: none; stroke: var(--line) }
text { fill: var(--muted); stroke: none; font-size: 16px }
.btn { min-width: 100px }
.settings { gap: 8px }
.A { color: var(--accent) }
.B { color: var(--teal) }
fieldset { display: grid; grid-template-columns: auto 1fr 1fr; gap: 14px; align-items: baseline }
fieldset strong::after { content: ''; display: block; width: 20px; margin-top: 6px; border-top: 3px solid }
.B strong::after { border-top-style: dashed }
label { min-width: 0; font-size: 13px }
label span { gap: 4px }
b { color: var(--ink); font-weight: 500; white-space: nowrap }
input[type=range] { height: 34px; display: block; margin: 0 }
.B input { accent-color: var(--teal) }
table { border-collapse: collapse; text-align: right; font-size: 13px }
th, td { padding: 5px 0; border-top: 1px solid var(--border) }
tbody th { text-align: left; font-weight: 450; color: var(--muted) }
td { white-space: nowrap; padding-left: 6px }
details { padding: 8px 0; border: 0 }
summary { min-height: 32px }
@container (max-width: 720px) {
  .bench { grid-template-columns: 1fr; gap: 16px; padding: 12px }
  svg { max-width: 480px; align-self: center }
}
@container (max-width: 355px) {
  fieldset { gap: 8px }
  label span { flex-direction: column; align-items: flex-start }
  text { font-size: 19px }
}
</style>
