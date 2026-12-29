<script setup lang="ts">
import { computed, ref, useId } from 'vue'

import { useLanguage } from './language'

const props = defineProps<{ language?: string }>()
const lang = useLanguage(props)
const copy = {
  en: {
    prompt: 'How many times will the heart pump this red blood cell on one trip from calf to calf?',
    map: 'Blood flow after birth, front view. Select a stop.',
    labels: ['Calf muscle', 'Vena cava', 'Right atrium', 'Right ventricle', 'Pulmonary artery',
      'Lungs', 'Pulmonary vein', 'Left atrium', 'Left ventricle', 'Aorta'],
    notes: [
      'In the calf capillaries, the cell releases oxygen to the muscle. It still carries some oxygen.',
      'Leg veins drain into the inferior vena cava. This large vein carries blood towards the heart.',
      'The right atrium receives blood from the body. The tricuspid valve keeps it moving one way.',
      'First push: the right ventricle pumps blood through the pulmonary trunk towards the lungs.',
      'This artery carries oxygen-poor blood. It is an artery because blood flows away from the heart.',
      'In the lung capillaries, oxygen enters the blood from the air sacs and carbon dioxide leaves it.',
      'This vein carries oxygen-rich blood. It is a vein because blood flows towards the heart.',
      'The left atrium receives blood from the lungs. The cell passes through the mitral valve.',
      'Second push: the thick muscular wall of the left ventricle squeezes blood out to the body.',
      'The aorta carries blood away from the heart. On this route, its branches supply the calf muscle.',
    ],
    low: 'Less oxygen', high: 'More oxygen', gain: 'O₂ enters blood', loss: 'O₂ leaves blood',
    back: 'Previous', next: 'Next', test: 'Predict the next stop', reveal: 'Show next',
    choose: 'Where next? Choose on the diagram.', retry: 'Try again from the ringed cell.',
    yes: 'Correct.', rule: 'Arteries lead away from the heart. Veins lead back. The colours show oxygen levels.',
    answer: 'How many pushes?', why: 'Two. Both ventricles pump together, but the cell passes through the right one before the lungs and the left one afterwards.',
  },
  cs: {
    prompt: 'Kolikrát srdce vypudí tuto červenou krvinku, než se z lýtka dostane zase zpět do lýtka?',
    map: 'Krevní oběh po narození, pohled zepředu. Vyber místo.',
    labels: ['Lýtkový sval', 'Dutá žíla', 'Pravá síň', 'Pravá komora', 'Plicní tepna',
      'Plíce', 'Plicní žíla', 'Levá síň', 'Levá komora', 'Aorta'],
    notes: [
      'Ve vlásečnicích lýtka předává krvinka kyslík svalu. Část kyslíku jí zůstává.',
      'Krev ze žil dolních končetin se sbírá do dolní duté žíly. Ta vede krev směrem k srdci.',
      'Pravá síň přijímá krev z těla. Trojcípá chlopeň brání zpětnému toku.',
      'První vypuzení: pravá komora pumpuje krev přes plicní kmen do plic.',
      'Plicní tepna vede krev chudou na kyslík. Je to tepna, protože krev proudí od srdce.',
      'V plicních vlásečnicích přechází kyslík ze sklípků do krve a oxid uhličitý proudí opačným směrem.',
      'Plicní žíla vede krev bohatou na kyslík. Je to žíla, protože krev proudí k srdci.',
      'Levá síň přijímá krev z plic. Krvinka prochází přes dvojcípou chlopeň.',
      'Druhé vypuzení: silná svalová stěna levé komory vytlačí krev do těla.',
      'Aorta vede krev od srdce. Na této trase se krvinka jejími větvemi dostane až do lýtkového svalu.',
    ],
    low: 'Méně kyslíku', high: 'Více kyslíku', gain: 'O₂ vstupuje do krve', loss: 'O₂ opouští krev',
    back: 'Zpět', next: 'Dále', test: 'Předpovědět další krok', reveal: 'Ukázat další krok',
    choose: 'Kam dál? Vyber místo na obrázku.', retry: 'Zkus to znovu od zakroužkované krvinky.',
    yes: 'Správně.', rule: 'Tepny vedou krev od srdce, žíly k srdci. Barvy ukazují množství kyslíku.',
    answer: 'Kolikrát srdce krvinku vypudí?', why: 'Dvakrát. Obě komory se stahují současně, ale krvinka projde pravou před cestou do plic a levou po návratu z plic.',
  },
  sk: {
    prompt: 'Koľkokrát srdce vypudí túto červenú krvinku, kým sa z lýtka dostane opäť do lýtka?',
    map: 'Krvný obeh po narodení, pohľad spredu. Vyber miesto.',
    labels: ['Lýtkový sval', 'Dutá žila', 'Pravá predsieň', 'Pravá komora', 'Pľúcna tepna',
      'Pľúca', 'Pľúcna žila', 'Ľavá predsieň', 'Ľavá komora', 'Aorta'],
    notes: [
      'Vo vlásočniciach lýtka odovzdáva krvinka kyslík svalu. Časť kyslíka jej zostáva.',
      'Krv zo žíl dolných končatín sa zbiera do dolnej dutej žily. Tá vedie krv smerom k srdcu.',
      'Pravá predsieň prijíma krv z tela. Trojcípa chlopňa bráni spätnému toku.',
      'Prvé vypudenie: pravá komora pumpuje krv cez pľúcny kmeň do pľúc.',
      'Pľúcna tepna vedie krv chudobnú na kyslík. Je to tepna, pretože krv prúdi od srdca.',
      'V pľúcnych vlásočniciach prechádza kyslík z mechúrikov do krvi a oxid uhličitý prúdi opačným smerom.',
      'Pľúcna žila vedie krv bohatú na kyslík. Je to žila, pretože krv prúdi k srdcu.',
      'Ľavá predsieň prijíma krv z pľúc. Krvinka prechádza cez dvojcípu chlopňu.',
      'Druhé vypudenie: hrubá svalová stena ľavej komory vytlačí krv do tela.',
      'Aorta vedie krv od srdca. Na tejto trase sa krvinka jej vetvami dostane až do lýtkového svalu.',
    ],
    low: 'Menej kyslíka', high: 'Viac kyslíka', gain: 'O₂ vstupuje do krvi', loss: 'O₂ opúšťa krv',
    back: 'Späť', next: 'Ďalej', test: 'Predpovedať ďalší krok', reveal: 'Ukázať ďalší krok',
    choose: 'Kam ďalej? Vyber miesto na obrázku.', retry: 'Skús to znova od zakrúžkovanej krvinky.',
    yes: 'Správne.', rule: 'Tepny vedú krv od srdca, žily k srdcu. Farby ukazujú množstvo kyslíka.',
    answer: 'Koľkokrát srdce krvinku vypudí?', why: 'Dvakrát. Obe komory sa sťahujú súčasne, ale krvinka prejde pravou pred cestou do pľúc a ľavou po návrate z pľúc.',
  },
}
const t = computed(() => copy[lang.value])
const id = useId()
const stops = [
  [200, 348], [74, 287], [148, 151], [153, 229], [50, 103],
  [200, 52], [350, 103], [252, 151], [247, 229], [326, 287],
]
// Keep keyboard navigation spatial so Tab doesn't give away the next stop.
const mapOrder = [5, 4, 6, 2, 7, 3, 8, 1, 9, 0]
const step = ref(0)
const recall = ref(false)
const guess = ref<number>()
const next = computed(() => (step.value + 1) % stops.length)
const oxygen = computed(() => {
  if (step.value === 0) return t.value.loss
  if (step.value === 5) return t.value.gain
  return step.value < 5 ? t.value.low : t.value.high
})

function move(index: number) {
  step.value = index
  guess.value = undefined
}

function select(index: number) {
  if (!recall.value) return move(index)
  if (index === next.value) step.value = index
  else if (index === step.value) return
  guess.value = index
}
</script>

<template>
  <div class="stack circuit" :lang="lang">
    <strong>{{ t.prompt }}</strong>
    <div class="box exhibit">
      <div class="map" role="group" :aria-label="t.map">
        <svg viewBox="0 0 400 400" aria-hidden="true">
          <defs>
            <linearGradient :id="id" gradientUnits="userSpaceOnUse" x1="147" x2="253">
              <stop stop-color="var(--poor)" />
              <stop offset="1" stop-color="var(--rich)" />
            </linearGradient>
          </defs>
          <!-- Paired lungs, bronchi and calf muscle fibres -->
          <g v-for="flip in [1, -1]" :key="flip" :transform="`translate(200 0) scale(${flip} 1)`">
            <path class="tissue" d="M12 42C18 2 44 1 61 19Q86 46 84 85C81 105 53 83 28 86Q7 89 12 42Z" />
            <path class="detail" d="M3 4V26L39 49L63 76M19 36L40 32L52 22M40 32L60 37M36 47L31 69M47 58L70 56" />
          </g>
          <path class="tissue" d="M97 349Q124 344 145 327C184 298 221 326 296 342Q257 345 231 365C184 395 150 358 97 349Z" />
          <path v-for="n in 7" :key="n" class="detail" :d="`M116 349Q169 ${283+n*15} 269 345`" />
          <!-- The two crossing vessels are separate. -->
          <g class="pipes">
            <path stroke="var(--poor)" d="M120 348Q74 348 74 302V180Q74 151 110 151H148V229" />
            <path stroke="var(--bg)" stroke-width="24" d="M57 229H91" />
            <path stroke="var(--poor)" d="M153 229H68Q42 229 42 195V83Q42 52 82 52H120" />
            <path stroke="var(--rich)" d="M280 52H318Q358 52 358 83V117Q358 151 323 151H252V229H297Q326 229 326 261V304Q326 348 280 348" />
          </g>
          <g :stroke="`url(#${id})`" fill="none" stroke-width="3">
            <template v-for="y in [52, 348]" :key="y">
              <path v-for="n in 5" :key="n" :d="`M116 ${y} C158 ${y+n*14-42} 242 ${y+n*14-42} 284 ${y}`" />
            </template>
          </g>
          <!-- Frontal cutaway: anatomical right appears on the viewer's left. -->
          <path class="tissue" d="M102 164C91 122 149 92 197 124C236 93 305 116 303 175C324 217 287 291 246 302C208 303 112 264 100 219Q92 196 102 164Z" />
          <g class="chamber" stroke="var(--poor)">
            <path d="M109 151C107 119 188 106 192 151L190 174Q150 184 112 174Z" />
            <path d="M109 199Q148 190 190 198Q193 241 217 281Q119 258 109 217Z" />
          </g>
          <g class="chamber" stroke="var(--rich)">
            <path d="M208 149C207 112 290 112 291 151L288 174Q247 185 209 174Z" />
            <path d="M211 199Q247 190 286 199C299 224 261 279 243 282Q219 256 211 199Z" />
          </g>
          <g v-if="!recall" class="arrows">
            <path d="M67 264L74 255L81 264M67 199L74 190L81 199M35 175L42 166L49 175M87 45L96 52L87 59" />
            <path d="M87 222L78 229L87 236M103 340L94 347L102 354M296 222L305 230L295 236" />
            <path d="M141 183L148 191L155 183M245 183L252 191L259 183" />
            <path d="M304 45L313 52L304 59M325 144L316 151L325 158M319 256L326 265L333 256M304 337L297 346L307 351" />
          </g>
        </svg>
        <button v-for="i in mapOrder" :key="i" type="button" class="stop" :class="{ exchange: i === 0 || i === 5 }"
          :style="{ left: `${stops[i][0] / 4}%`, top: `${stops[i][1] / 4}%` }"
          :aria-current="i === step ? 'step' : undefined" @click="select(i)">
          {{ t.labels[i] }}
        </button>
      </div>
      <div class="stack panel">
        <div class="stack reading" aria-live="polite" aria-atomic="true">
          <div class="spread wrap">
            <small v-if="!recall">{{ step + 1 }} / {{ stops.length }}</small>
            <strong :class="step < 5 ? 'poor' : 'rich'">{{ oxygen }}</strong>
          </div>
          <h2>{{ t.labels[step] }}</h2>
          <p>{{ t.notes[step] }}</p>
        </div>
        <div class="row wrap">
          <button type="button" class="btn" @click="move((step + stops.length - 1) % stops.length)">{{ t.back }}</button>
          <button type="button" class="btn primary" @click="move(next)">{{ recall ? t.reveal : t.next }}</button>
        </div>
        <label class="row">
          <input v-model="recall" type="checkbox" @change="guess = undefined" />
          {{ t.test }}
        </label>
        <div v-if="recall" role="status">
          <span v-if="guess === step">{{ t.yes }} </span>
          {{ guess === undefined || guess === step ? t.choose : `${t.labels[guess]}? ${t.retry}` }}
        </div>
        <div class="key">
          <div class="row wrap">
            <strong class="poor">{{ t.low }}</strong>
            <strong class="rich">{{ t.high }}</strong>
          </div>
          <small>{{ t.rule }}</small>
        </div>
      </div>
    </div>
    <details>
      <summary>{{ t.answer }}</summary>
      <p>{{ t.why }}</p>
    </details>
  </div>
</template>

<style scoped>
.circuit {
  --poor: #80caff;
  --rich: var(--red);
  --muscle: #61313e;
  --cell: #e44349;
  container-type: inline-size;
}
.exhibit { display: grid; grid-template-columns: minmax(0, 1.15fr) minmax(0, 1fr); align-items: center; gap: 20px; padding: 10px }
.map { position: relative; width: min(100%, 400px); margin: auto; container-type: inline-size }
svg { display: block; width: 100% }
.tissue { fill: var(--muscle); stroke: var(--rich); stroke-width: 1.5 }
.detail { fill: none; stroke: var(--red); stroke-width: 3; opacity: .46; stroke-linecap: round }
.pipes { fill: none; stroke-width: 15 }
.chamber { fill: var(--bg); stroke-width: 3 }
.arrows { fill: none; stroke: var(--bg); stroke-width: 3.5; stroke-linecap: round; stroke-linejoin: round }
.stop {
  position: absolute; transform: translate(-50%, -50%); width: 21%; min-height: 40px;
  background: var(--bg); color: var(--ink); font-size: clamp(11px, 3.6cqi, 14px);
  line-height: 1.18; font-weight: 580; border-radius: 9px; text-wrap: balance; overflow-wrap: normal;
}
.stop.exchange { width: 26% }
.stop:hover, .stop:focus-visible { background: var(--tint) }
.stop[aria-current] { box-shadow: 0 0 0 2px var(--ink); background: var(--tint) }
.stop[aria-current]::after {
  content: ''; position: absolute; top: -9px; right: -5px; width: 20px; height: 14px;
  transform: rotate(-24deg); border: 2px solid var(--ink); border-radius: 50%;
  background: radial-gradient(ellipse, var(--muscle), var(--cell) 48%, var(--red));
}
.panel { padding: 10px 12px 10px 0 }
.reading { gap: 7px; min-height: 136px }
.reading p { color: var(--ink) }
.btn { min-height: 42px }
label { min-height: 32px; cursor: pointer }
.key { border-top: 1px solid var(--line); padding-top: 12px }
.key .row { margin-bottom: 5px; gap: 5px 16px }
.poor { color: var(--poor) }
.rich { color: var(--rich) }
details { padding: 6px 0; border: 0 }
details p { margin-top: 8px }
@container (max-width: 640px) {
  .exhibit { grid-template-columns: minmax(0, 1fr); gap: 8px; padding: 6px }
  .panel { padding: 10px; gap: 10px }
  .reading { min-height: 0 }
}
</style>
