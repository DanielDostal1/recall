<script setup lang="ts">
import { computed, ref, useId } from 'vue'

import { useLanguage } from './language'

const props = defineProps<{ language?: string }>()
const lang = useLanguage(props)
const copy = {
  en: {
    prompt: 'Predict: from B to C, can the rider use more oxygen with the same delivery?',
    map: 'Front view. Select a body part.',
    labels: ['Brain', 'Lungs', 'Heart', 'Vessels', 'Leg muscles'],
    notes: [
      'As the brain signals muscles to work, it also helps speed up breathing and heart rate.',
      'Breathing renews the air in the alveoli. O₂ diffuses into blood and binds to haemoglobin, replacing what tissues used.',
      'Count the volume pumped by one ventricle. Both pump the same blood in sequence, so adding their outputs would count it twice.',
      'Arteries supply tissues. Mixed venous blood combines returns from across the body in proportion to flow. A calf vein reflects local use.',
      'Working muscles use O₂ to make ATP. This keeps O₂ diffusing into the fibres as haemoglobin releases more.',
    ],
    rides: 'Steady rides', cases: ['Easy', 'More flow', 'More extraction'],
    rate: 'Heart rate', stroke: 'Stroke volume', beat: 'beat', beats: 'beats',
    flow: 'Cardiac output', arterial: 'Arterial blood', venous: 'Mixed venous blood',
    balance: 'Whole body · Fick principle', delivery: 'Delivered', back: 'Returned', used: 'Used',
    insight: [
      'Each litre gives up 65 mL of O₂. Try B: what changes when more litres circulate each minute?',
      'Each litre still gives up 65 mL of O₂. More litres pass through the tissues each minute.',
      'Delivery stays the same as in B. Each litre returns with 52 mL less O₂, so tissues use 624 mL more per minute.',
    ],
  },
  cs: {
    prompt: 'Odhadni: může cyklista při přechodu z B na C spotřebovat víc kyslíku při stejné dodávce?',
    map: 'Pohled zepředu. Vyber část těla.',
    labels: ['Mozek', 'Plíce', 'Srdce', 'Cévy', 'Svaly nohou'],
    notes: [
      'Když mozek vysílá svalům pokyny k pohybu, pomáhá zároveň zrychlit dýchání a srdeční tep.',
      'Dýchání obnovuje vzduch v plicních sklípcích. O₂ difunduje do krve a váže se na hemoglobin. Tím se doplní kyslík spotřebovaný tkáněmi.',
      'Počítej objem krve vypuzený jednou komorou. Oběma prochází postupně tatáž krev, takže součtem by se započítala dvakrát.',
      'Tepny zásobují tkáně. Ve smíšené žilní krvi se spojuje krev z celého těla v poměru k průtokům. Krev z lýtkové žíly odráží místní spotřebu.',
      'Pracující svaly využívají O₂ k tvorbě ATP. Díky tomu O₂ dál difunduje do svalových vláken a hemoglobin uvolňuje další kyslík.',
    ],
    rides: 'Jízda při ustálené zátěži', cases: ['Lehká jízda', 'Vyšší průtok', 'Vyšší extrakce'],
    rate: 'Tepová frekvence', stroke: 'Tepový objem', beat: 'tep', beats: 'tepů',
    flow: 'Minutový srdeční výdej', arterial: 'Tepenná krev', venous: 'Smíšená žilní krev',
    balance: 'Celé tělo · Fickův princip', delivery: 'Dodávka', back: 'Návrat', used: 'Spotřeba',
    insight: [
      'Každý litr krve odevzdá 65 mL O₂. Zkus B: co se změní, když za minutu proteče více krve?',
      'Každý litr krve stále odevzdá 65 mL O₂. Tkáněmi ale za minutu proteče více krve.',
      'Dodávka je stejná jako v B. V každém litru se vrací o 52 mL O₂ méně, takže tkáně za minutu spotřebují o 624 mL O₂ více.',
    ],
  },
  sk: {
    prompt: 'Odhadni: môže cyklista pri prechode z B na C spotrebovať viac kyslíka pri rovnakej dodávke?',
    map: 'Pohľad spredu. Vyber časť tela.',
    labels: ['Mozog', 'Pľúca', 'Srdce', 'Cievy', 'Svaly nôh'],
    notes: [
      'Keď mozog vysiela svalom pokyny na pohyb, pomáha zároveň zrýchliť dýchanie a srdcový tep.',
      'Dýchanie obnovuje vzduch v pľúcnych mechúrikoch. O₂ difunduje do krvi a viaže sa na hemoglobín. Tak sa doplní kyslík spotrebovaný tkanivami.',
      'Počítaj objem krvi vypudený jednou komorou. Oboma prechádza postupne tá istá krv, takže súčtom by sa započítala dvakrát.',
      'Tepny zásobujú tkanivá. V zmiešanej žilovej krvi sa spája krv z celého tela v pomere k prietokom. Krv zo žily lýtka odráža miestnu spotrebu.',
      'Pracujúce svaly využívajú O₂ na tvorbu ATP. Vďaka tomu O₂ ďalej difunduje do svalových vláken a hemoglobín uvoľňuje ďalší kyslík.',
    ],
    rides: 'Jazda pri ustálenej záťaži', cases: ['Ľahká jazda', 'Vyšší prietok', 'Vyššia extrakcia'],
    rate: 'Tepová frekvencia', stroke: 'Tepový objem', beat: 'tep', beats: 'tepov',
    flow: 'Minútový výdaj srdca', arterial: 'Tepnová krv', venous: 'Zmiešaná žilová krv',
    balance: 'Celé telo · Fickov princíp', delivery: 'Dodávka', back: 'Návrat', used: 'Spotreba',
    insight: [
      'Každý liter krvi odovzdá 65 mL O₂. Skús B: čo sa zmení, keď za minútu pretečie viac krvi?',
      'Každý liter krvi stále odovzdá 65 mL O₂. Tkanivami však za minútu pretečie viac krvi.',
      'Dodávka je rovnaká ako v B. V každom litri sa vracia o 52 mL O₂ menej, takže tkanivá za minútu spotrebujú o 624 mL O₂ viac.',
    ],
  },
}
const t = computed(() => copy[lang.value])
const rides = [
  { id: 'A', rate: 100, stroke: 90, venous: 130 },
  { id: 'B', rate: 125, stroke: 96, venous: 130 },
  { id: 'C', rate: 125, stroke: 96, venous: 78 },
]
const stage = ref(0)
const ride = computed(() => rides[stage.value]!)
const flow = computed(() => ride.value.rate * ride.value.stroke / 1000)
const arterial = 195
const extracted = computed(() => arterial - ride.value.venous)
const part = ref(4)
const shade = useId()
const pins = [
  { x: 171, y: 19, end: 30, right: true },
  { x: 137, y: 84, end: 74, right: false },
  { x: 171, y: 101, end: 113, right: true },
  { x: 156, y: 148, end: 158, right: false },
  { x: 183, y: 215, end: 234, right: true },
]
</script>

<template>
  <div class="stack" :lang="lang">
    <strong>{{ t.prompt }}</strong>
    <div class="exhibit">
      <div class="anatomy">
        <div class="map" role="group" :aria-label="t.map">
          <svg viewBox="0 0 320 360" aria-hidden="true" stroke-linecap="round" stroke-linejoin="round">
            <defs>
              <linearGradient :id="shade" x2="0" y2="1">
                <stop stop-color="#424665" />
                <stop offset="1" stop-color="#232736" />
              </linearGradient>
            </defs>
            <g v-for="side in [1, -1]" :key="side" :transform="`translate(160 0) scale(${side} 1)`">
              <path :fill="`url(#${shade})`" stroke="#8288a6"
                d="M0 5 Q19 5 17 26 Q21 25 17 35 L14 36 10 44 Q8 54 14 56 L39 63
                Q51 66 51 84 Q56 99 57 118 C64 134 64 147 70 164 L78 178 Q78 184 72 176
                L76 195 Q75 200 71 195 L65 186 61 167 Q47 141 44 123 L34 96
                C34 116 25 124 30 147 Q38 173 35 201 L28 253 C34 282 25 299 25 329
                Q26 337 36 346 Q39 353 23 352 Q12 352 12 345 L13 330
                C12 310 5 293 8 274 L7 254 Q1 220 1 190 L0 187" />
              <path d="M0 49 Q6 49 10 44 M13 60 L4 65 M12 250 Q18 255 24 250" fill="none" stroke="#858bab" />
              <g class="organ" :class="{ lit: part === 4 }" @click="part = 4">
                <path fill="#cd794f" stroke="#ffbf82"
                  d="M26 176 C36 192 32 223 24 242 Q15 249 10 239 C4 216 12 184 26 176Z" />
                <path fill="#f3a965" stroke="#904734" d="M24 181 Q29 207 18 242 Q10 208 24 181Z" />
                <path fill="none" stroke="#ffcf96" d="M22 193 L18 230 M29 195 Q29 220 23 232 M12 211 L13 234" />
              </g>
            </g>
            <g class="organ" :class="{ lit: part === 3 }" fill="none" @click="part = 3">
              <path stroke="transparent" stroke-width="26" d="M160 111 V168" />
              <path stroke="#70baff" stroke-width="4" d="M154 65 V165 L146 181 M154 165 L174 181" />
              <path stroke="#70baff" stroke-width="2" d="M154 69 L170 57 M154 69 L150 57" />
              <path stroke="#ff8189" stroke-width="4" d="M159 95 C152 72 167 72 166 87 L164 159 L179 181 M164 159 L141 181" />
              <g v-for="side in [1, -1]" :key="side" :transform="`translate(160 0) scale(${side} 1)`" stroke-width="2">
                <path stroke="#70baff" d="M11 28 L10 57 Q45 65 45 84 L51 122 65 162 M14 181 Q8 209 16 243 L17 269 16 307" />
                <path stroke="#ff8189" d="M2 80 L6 60 7 28 M6 62 Q41 69 41 85 L48 122 62 162 M19 181 Q11 208 20 243 L21 269 20 307" />
              </g>
            </g>
            <g class="organ" :class="{ lit: part === 0 }" @click="part = 0">
              <g v-for="side in [1, -1]" :key="side" :transform="`translate(160 0) scale(${side} 1)`">
                <path fill="#bc9cf8" stroke="#ead6ff" d="M1 12 Q3 7 8 11 Q14 11 14 17 Q18 22 13 26 Q9 31 5 27 Q1 28 1 24Z" />
                <path stroke="#7657ad" fill="none" d="M8 11 Q5 16 9 18 M14 17 Q11 18 12 22 M2 20 Q7 18 6 24 L9 23" />
              </g>
            </g>
            <g class="organ" :class="{ lit: part === 1 }" @click="part = 1">
              <path fill="#378f94" stroke="#80e4d7"
                d="M153 73 C151 55 130 79 131 108 Q132 116 139 111 Q155 106 154 101Z
                M167 73 C169 55 190 79 189 108 Q188 116 181 111 Q178 95 166 94Z" />
              <path stroke="#bce6e2" fill="none" stroke-width="3" d="M160 51 V81 L145 93 M160 81 L175 93" />
              <path stroke="#a3e6dc" fill="none" d="M148 91 L145 79 M145 93 L137 102 M145 93 V102 M172 91 L175 79 M175 93 L183 102 M175 93 L182 90" />
            </g>
            <g class="organ" :class="{ lit: part === 2 }" @click="part = 2">
              <path fill="#df5268" stroke="#ffb2b4" d="M154 93 Q159 87 164 92 C175 89 179 103 176 112 Q175 116 163 110 Q150 104 154 93Z" />
              <path fill="none" stroke="#ffc2be" d="M155 99 Q164 93 173 96 M164 96 Q163 102 172 110 M166 103 L163 106" />
            </g>
            <g v-for="(pin, i) in pins" :key="i" pointer-events="none" :stroke="i === part ? 'white' : '#aaaec6'">
              <path fill="none" :d="`M${pin.x} ${pin.y} L${pin.right ? 208 : 112} ${pin.end} H${pin.right ? 229 : 91}`" />
              <circle :cx="pin.x" :cy="pin.y" :r="part === i ? 4 : 2.5" fill="#141624" />
            </g>
          </svg>
          <button v-for="(pin, i) in pins" :key="i" type="button" class="btn"
            :class="{ right: pin.right, primary: part === i }" :style="{ top: `${pin.end / 3.6}%` }"
            :aria-pressed="part === i" @click="part = i">{{ t.labels[i] }}</button>
        </div>
        <p aria-live="polite"><strong>{{ t.labels[part] }}.</strong> {{ t.notes[part] }}</p>
      </div>
      <div class="box stack panel">
        <fieldset>
          <legend>{{ t.rides }}</legend>
          <div class="row">
            <button v-for="(item, i) in rides" :key="item.id" type="button" class="btn"
              :aria-pressed="stage === i" :class="{ primary: stage === i }" @click="stage = i">
              <strong>{{ item.id }}</strong> {{ t.cases[i] }}
            </button>
          </div>
        </fieldset>
        <div class="stack results" aria-live="polite" aria-atomic="true">
          <div class="spread wrap">{{ t.rate }} <b>{{ ride.rate }} {{ t.beats }}/min</b></div>
          <div class="spread wrap">{{ t.stroke }} <b>{{ ride.stroke }} mL/{{ t.beat }}</b></div>
          <div class="spread wrap">{{ t.flow }} <b>{{ ride.rate }} × {{ ride.stroke }} ÷ 1000 = {{ flow }} L/min</b></div>
          <div class="spread wrap">{{ t.arterial }} <b>{{ arterial }} mL O₂/L</b></div>
          <div class="spread wrap">{{ t.venous }} <b>{{ ride.venous }} mL O₂/L</b></div>
          <div class="spread wrap balance"><strong>{{ t.balance }}</strong> mL O₂/min</div>
          <div class="spread wrap">{{ t.delivery }} <b>{{ flow }} × {{ arterial }} = {{ flow * arterial }}</b></div>
          <div class="spread wrap returned">{{ t.back }} <b>{{ flow }} × {{ ride.venous }} = {{ flow * ride.venous }}</b></div>
          <div class="spread wrap used">{{ t.used }} <b>{{ flow }} × ({{ arterial }} − {{ ride.venous }}) = {{ flow * extracted }}</b></div>
          <div class="bar" aria-hidden="true" :style="{ width: `${100 * flow / 12}%` }">
            <div :style="{ width: `${100 * extracted / arterial}%` }" />
          </div>
          <p>{{ t.insight[stage] }}</p>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.exhibit { display: flex; flex-wrap: wrap; gap: 20px; align-items: center }
.anatomy { flex: 1 1 300px; min-width: 0 }
.map { position: relative; max-width: 320px; margin: auto }
svg { display: block; width: 100% }
.organ { cursor: pointer }
.organ:hover, .lit { filter: brightness(1.18) drop-shadow(0 0 4px #d1c6ff70) }
.map .btn { position: absolute; transform: translateY(-50%); width: 29%; padding-inline: 3px; min-height: 42px }
.right { right: 0 }
p { color: #c4c5d1; line-height: 1.5 }
p strong { color: var(--accent) }
.anatomy p { margin-top: 8px; min-height: 6em }
.panel { flex: 1.25 1 385px; font-variant-numeric: tabular-nums }
.panel .row { gap: 6px; align-items: stretch; flex-wrap: wrap }
.panel .btn { flex: 1 1 auto; min-width: 0; padding-inline: 5px; gap: 4px; min-height: 42px }
.results { gap: 8px }
.spread { row-gap: 1px }
b { font-weight: 530; margin-left: auto }
.balance { margin-top: 5px; border-top: 1px solid var(--line); padding-top: 12px }
.returned { color: #96caff }
.used { color: var(--teal); font-weight: 580 }
.bar { background: #96caff; border-radius: 4px; overflow: hidden; margin: 3px 0 }
.bar div { height: 9px; background: var(--teal); border-right: 2px solid var(--surface) }
</style>
