<script setup lang="ts">
import { computed, ref, useId } from 'vue'
import { seismicSpeeds } from './models'
import { useLanguage } from './language'

const props = defineProps<{ language?: string }>()
const lang = useLanguage(props)
const copy = {
  cs: {
    prompt: 'Která vlna se přestane šířit při přechodu z pláště do jádra? Porovnej hloubky těsně nad a pod 2 890 km.',
    depth: 'Hloubka pod povrchem', center: 'střed', surface: 'povrch',
    names: ['Kůra', 'Plášť', 'Vnější jádro', 'Vnitřní jádro'],
    speed: 'Rychlost vln v této hloubce', waves: ['P · podélné', 'S · příčné'], absent: 'nešíří se',
    notes: [
      'Při vstupu z kůry do pláště obě vlny skokově zrychlí. Podle časů jejich příchodu určujeme hloubku rozhraní zvaného Moho. Kůra je silná asi 5–70 km, zde 35 km.',
      'Kdyby byl plášť tekutý, příčné vlny by jím neprošly. Stanice je ale zaznamenávají. Horniny pláště jsou převážně pevné, i když se během milionů let pomalu deformují a proudí.',
      'Na Gutenbergově rozhraní se vlny P prudce zpomalí a při šikmém dopadu se lámou. Přímé vlny S za jádrem chybějí. Tekutá slitina železa přenáší stlačení, ale ne smyk.',
      'Slabé vlny P v oblasti seismického stínu prozradily další rozhraní. Pevné vnitřní jádro přenáší i vlny S. Ty tu mohou vzniknout přeměnou vln P, které prošly tekutým vnějším jádrem.',
    ],
    how: 'Jak z měření na povrchu poznáme, co je uvnitř?',
    model: 'Seismometry zaznamenávají pohyb půdy. Porovnáním časů příchodu vln na různě vzdálené stanice odhadujeme, kde se vlny odrážejí a lámou. Řez je v měřítku. Rychlosti v dané hloubce jsou odhady podle zjednodušeného modelu iasp91.',
  },
  sk: {
    prompt: 'Ktorá vlna sa prestane šíriť pri prechode z plášťa do jadra? Porovnaj hĺbky tesne nad a pod 2 890 km.',
    depth: 'Hĺbka pod povrchom', center: 'stred', surface: 'povrch',
    names: ['Kôra', 'Plášť', 'Vonkajšie jadro', 'Vnútorné jadro'],
    speed: 'Rýchlosť vĺn v tejto hĺbke', waves: ['P · pozdĺžne', 'S · priečne'], absent: 'nešíria sa',
    notes: [
      'Pri prechode z kôry do plášťa sa obe vlny skokovo zrýchlia. Podľa časov ich príchodu určujeme hĺbku rozhrania nazývaného Moho. Kôra má hrúbku asi 5–70 km, tu 35 km.',
      'Keby bol plášť tekutý, priečne vlny by ním neprešli. Stanice ich však zaznamenávajú. Horniny plášťa sú prevažne pevné, hoci sa počas miliónov rokov pomaly deformujú a prúdia.',
      'Na Gutenbergovom rozhraní sa vlny P prudko spomalia a pri šikmom dopade sa lámu. Priame vlny S za jadrom chýbajú. Tekutá zliatina železa prenáša stlačenie, ale nie šmyk.',
      'Slabé vlny P v oblasti seizmického tieňa prezradili ďalšie rozhranie. Pevné vnútorné jadro prenáša aj vlny S. Môžu tu vzniknúť premenou vĺn P, ktoré prešli tekutým vonkajším jadrom.',
    ],
    how: 'Ako z meraní na povrchu zistíme, čo je vnútri?',
    model: 'Seizmometre zaznamenávajú pohyb pôdy. Porovnaním časov príchodu vĺn na rôzne vzdialené stanice odhadujeme, kde sa vlny odrážajú a lámu. Rez je v mierke. Rýchlosti v danej hĺbke sú odhady podľa zjednodušeného modelu iasp91.',
  },
  en: {
    prompt: 'Which wave stops travelling as it enters the core? Compare depths just above and below 2,890 km.',
    depth: 'Depth below surface', center: 'centre', surface: 'surface',
    names: ['Crust', 'Mantle', 'Outer core', 'Inner core'],
    speed: 'Wave speeds at this depth', waves: ['P · pressure', 'S · shear'], absent: 'no travel',
    notes: [
      'Both waves speed up abruptly as they enter the mantle. Their arrival times reveal the depth of this boundary, the Moho. Crustal thickness varies from about 5 to 70 km. Here it is 35 km.',
      'If the mantle were liquid, shear waves could not cross it. Yet stations record them. Mantle rock is mostly solid, even though it slowly deforms and flows over millions of years.',
      'At the Gutenberg discontinuity P waves slow sharply and bend if they arrive at an angle. Direct S waves are missing beyond the core. Liquid iron alloy transmits compression but cannot sustain shear.',
      'Faint P waves in the seismic shadow revealed another boundary. The solid inner core also supports S waves. These can form here from P waves that crossed the liquid outer core.',
    ],
    how: 'How do surface measurements reveal the interior?',
    model: 'Seismometers record ground motion. Comparing arrival times at stations at different distances helps locate boundaries where waves reflect and bend. The section is to scale. Local speeds are estimates from a simplified iasp91 model.',
  },
}
const t = computed(() => copy[lang.value])
const id = useId()
const depth = ref(2800)
const center = 6371
const layers = [
  { top: 0, sample: 15, color: '#91ecd9' },
  { top: 35, sample: 2800, color: '#e27962' },
  { top: 2890, sample: 3000, color: '#ffb452' },
  { top: 5150, sample: 5500, color: '#fff2b3' },
]
const active = computed(() => layers.findLastIndex(layer => depth.value >= layer.top))
const radius = (km: number) => 158 * (1 - km / center)
const km = (value: number) => value.toLocaleString(lang.value) + ' km'

const speeds = computed(() => seismicSpeeds(depth.value))
</script>

<template>
  <div class="stack earth" :lang="lang">
    <strong>{{ t.prompt }}</strong>
    <div class="box exhibit">
      <svg viewBox="-175 -175 350 350" aria-hidden="true">
        <defs>
          <radialGradient :id="id + 'rock'">
            <stop offset=".54" stop-color="#ff995e" />
            <stop offset=".78" stop-color="#cb5549" />
            <stop offset="1" stop-color="#682e42" />
          </radialGradient>
          <radialGradient :id="id + 'metal'">
            <stop offset=".35" stop-color="#ffe484" />
            <stop offset="1" stop-color="#ee7b19" />
          </radialGradient>
          <pattern :id="id + 'flow'" width="28" height="10" patternUnits="userSpaceOnUse" patternTransform="rotate(-20)">
            <path d="M0 5 Q7 0 14 5 T28 5" fill="none" stroke="#873508" opacity=".28" />
          </pattern>
        </defs>
        <g v-for="(layer, i) in layers" :key="layer.top" class="shell-layer" @click="depth = layer.sample">
          <circle :r="radius(layer.top)" :fill="i === 1 ? `url(#${id}rock)` : i === 2 ? `url(#${id}metal)` : layer.color" />
          <circle v-if="i === 2" :r="radius(layer.top)" :fill="`url(#${id}flow)`" />
        </g>
        <circle r="164" fill="none" stroke="transparent" stroke-width="13" class="rim" @click="depth = layers[0].sample" />
        <g v-for="(layer, i) in layers" :key="i" class="pin" :transform="`translate(${[130, 96, 54, 13][i]} ${[90, 67, 38, 9][i]})`"
           @click="depth = layer.sample">
          <circle r="14" fill="#221824" :stroke="active === i ? 'white' : layer.color" :stroke-width="active === i ? 3 : 1" />
          <text y="5" text-anchor="middle" fill="white" font-weight="600">{{ i + 1 }}</text>
        </g>
        <g pointer-events="none">
          <circle :r="radius(depth)" fill="none" stroke="#241321" stroke-dasharray="3 4" stroke-width="1.5" />
          <path d="M0 0V-158" stroke="#291629" stroke-width="4" />
          <path :d="`M0 -158V${-radius(depth)}`" stroke="white" stroke-width="2" />
          <circle :cy="-radius(depth)" r="7" stroke="#201321" stroke-width="3" fill="white" />
        </g>
      </svg>
      <div class="stack controls">
        <div class="choices">
          <button v-for="(layer, i) in layers" :key="layer.top" type="button" class="row"
                  :aria-pressed="active === i" @click="depth = layer.sample">
            <b :style="{ color: layer.color }">{{ i + 1 }}</b>
            <span>{{ t.names[i] }}<small>{{ layer.top.toLocaleString(lang) }}–{{ km(layers[i + 1]?.top ?? center) }}</small></span>
          </button>
        </div>
        <div>
          <label class="spread wrap" :for="id">{{ t.depth }} <code>{{ km(depth) }}</code></label>
          <input :id="id" v-model.number="depth" type="range" min="0" :max="center" step="1"
                 :aria-valuetext="`${km(depth)}, ${t.names[active]}`" />
          <small class="spread"><span>0 · {{ t.surface }}</span><span>{{ t.center }} · {{ km(center) }}</span></small>
        </div>
        <div aria-live="polite">
          <strong>{{ t.speed }}</strong>
          <div v-for="(speed, i) in speeds" :key="i" class="wave">
            {{ t.waves[i] }}
            <div class="track"><div :style="{ width: `${speed / 14 * 100}%` }"></div></div>
            <code>{{ speed ? `≈ ${speed.toLocaleString(lang, { minimumFractionDigits: 1, maximumFractionDigits: 1 })} km/s` : t.absent }}</code>
          </div>
          <p>{{ t.notes[active] }}</p>
        </div>
      </div>
    </div>
    <details>
      <summary>{{ t.how }}</summary>
      <p>{{ t.model }}</p>
    </details>
  </div>
</template>

<style scoped>
.earth { container-type: inline-size }
.exhibit { display: grid; grid-template-columns: 44% 1fr; gap: 20px; align-items: center }
svg { width: 100%; max-width: 360px; justify-self: center }
.shell-layer, .rim, .pin { cursor: pointer }
.shell-layer:hover, .pin:hover { filter: brightness(1.12) }
.controls { gap: 12px }
.choices { display: grid; grid-template-columns: 1fr 1fr; gap: 6px }
button { text-align: left; padding: 5px 8px; border: 1px solid var(--line); border-radius: 7px; line-height: 1.35 }
button:hover { background: var(--hover) }
button[aria-pressed=true] { border-color: var(--accent); background: var(--tint); font-weight: 650 }
b { font: 600 16px var(--mono) }
button small { display: block; font-size: 12px; font-weight: 400 }
label code { font-size: 17px; color: var(--accent) }
input[type=range] { height: 32px; display: block }
.wave { display: grid; align-items: center; gap: 8px; grid-template-columns: 85px 1fr 90px; font-size: 13px; line-height: 2 }
.wave code { text-align: right; white-space: nowrap; font-size: 12px }
.track { background: var(--line); border-radius: 4px }
.track div { background: var(--teal); height: 7px; border-radius: inherit }
.wave + .wave .track div { background: var(--accent) }
p { margin-top: 8px; color: #d3d3de }
@container (max-width: 640px) {
  .exhibit { grid-template-columns: 1fr; gap: 8px; padding: 12px }
  svg { max-width: 280px }
  button.row { gap: 5px; padding: 6px; font-size: 13px }
}
</style>
