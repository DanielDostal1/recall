<script setup lang="ts">
import { computed, ref } from 'vue'
import { Maximize2 } from '@lucide/vue'
import overview from './manila/overview.jpg'
import route from './manila/route.webp'
import city from './manila/city.webp'
import street from './manila/street.webp'
import crown from './manila/crown.webp'

import { useLanguage } from './language'

const props = defineProps<{ language?: string }>()
const lang = useLanguage(props)
const details = [
  { image: route, rect: [219, 26, 202, 166] },
  { image: city, rect: [813, 312, 205, 163] },
  { image: street, rect: [6, 761, 204, 162] },
  { image: crown, rect: [624, 87, 187, 180] },
]
// Crop coordinates are measured on the 1024 × 942 overview.
function bounds([x, y, w, h]: number[]) {
  return { left: `${100*x/1024}%`, top: `${100*y/942}%`, width: `${100*w/1024}%`, height: `${100*h/942}%` }
}
const texts = {
  en: {
    prompt: 'Choose a detail. Name two things you can see before deciding what they tell you about the port.',
    overview: '1734 map of the Philippines with ships, scenes of daily life and a plan of Manila in its margins.',
    zoom: 'Enlarge detail', compare: 'Compare your interpretation', source: 'Original map',
    views: [
      ['Ships off Luzon', 'Two sailing ships beside the coast. The labels include Macan and China.',
        'Can we tell how often these ships sailed?',
        'The labels connect the islands to ports beyond the archipelago. Two drawings give no count of voyages. Look for dated arrivals in a harbour register.'],
      ['The Pasig River', 'A walled grid of streets, a bridge across the Pasig and buildings on both banks.',
        'Does the wall show where the working port ended?',
        'The wall marks a defended area. The bridge and buildings suggest connections beyond it. Cargo records could tell us where merchants actually unloaded goods.'],
      ['A street scene', 'A figure balances a basket, others dance, and an inscription mentions guavas.',
        'Could you use this scene to estimate how many people sold fruit?',
        'The artist chose to show food and work alongside ocean travel. A selection of figures is a poor sample of occupations. Compare it with market records.'],
      ['A royal dedication', 'A crowned shield above the words “Dedicada al Rey” and the date 1734 below.',
        'Does the dedication identify everyone who made the map?',
        'A dedication honours the king. It tells us little about the labour behind the print. Look for the engraver Nicolás de la Cruz Bagay’s signature in the lower left.'],
    ],
  },
  cs: {
    prompt: 'Vyber si detail. Nejdřív pojmenuj dvě věci, které vidíš. Co z nich můžeš vyvodit o přístavu?',
    overview: 'Mapa Filipín z roku 1734 s loděmi, výjevy ze života a plánem Manily po stranách.',
    zoom: 'Zvětšit detail', compare: 'Porovnej svůj výklad', source: 'Původní mapa',
    views: [
      ['Lodě u Luzonu', 'U pobřeží jsou dvě plachetnice. V popiscích stojí Macan a China.',
        'Poznáš, jak často sem tyto lodě připlouvaly?',
        'Popisky propojují ostrovy s přístavy mimo souostroví. Ze dvou kreseb ale počet plaveb nezjistíš. Hledej data příjezdů v přístavní knize.'],
      ['Řeka Pasig', 'Mřížka ulic v hradbách, most přes Pasig a budovy na obou březích.',
        'Končila činnost přístavu u hradeb?',
        'Hradby vymezují chráněný prostor. Most a budovy naznačují spojení s okolím. Skutečná místa vykládky by mohly doložit záznamy o nákladu.'],
      ['Pouliční výjev', 'Jedna postava nese na hlavě koš, další tančí. Popisek zmiňuje plody kvajávy.',
        'Můžeš z výjevu odhadnout, kolik lidí prodávalo ovoce?',
        'Autor vedle zámořských cest zobrazil i obživu a práci. Vybrané postavy však nereprezentují četnost povolání. Porovnej výjev s tržními záznamy.'],
      ['Věnování králi', 'Znak s korunou nad slovy „Dedicada al Rey“, dole letopočet 1734.',
        'Zjistíš z věnování, kdo všechno mapu vytvořil?',
        'Věnování vzdává poctu králi. O práci na tisku vypovídá málo. Vlevo dole hledej podpis rytce Nicoláse de la Cruz Bagay.'],
    ],
  },
  sk: {
    prompt: 'Vyber si detail. Najprv pomenuj dve veci, ktoré vidíš. Čo z nich môžeš vyvodiť o prístave?',
    overview: 'Mapa Filipín z roku 1734 s loďami, výjavmi zo života a plánom Manily na okrajoch.',
    zoom: 'Zväčšiť detail', compare: 'Porovnaj svoj výklad', source: 'Pôvodná mapa',
    views: [
      ['Lode pri Luzone', 'Pri pobreží sú dve plachetnice. V popisoch sú slová Macan a China.',
        'Vieš určiť, ako často sem tieto lode priplávali?',
        'Popisy spájajú ostrovy s prístavmi mimo súostrovia. Z dvoch kresieb však počet plavieb nezistíš. Hľadaj dátumy príchodov v prístavnej knihe.'],
      ['Rieka Pasig', 'Mriežka ulíc v hradbách, most cez Pasig a budovy na oboch brehoch.',
        'Končila sa činnosť prístavu pri hradbách?',
        'Hradby vymedzujú chránený priestor. Most a budovy naznačujú spojenie s okolím. Skutočné miesta vykládky by mohli doložiť záznamy o náklade.'],
      ['Pouličný výjav', 'Jedna postava nesie na hlave kôš, ďalšie tancujú. Popis spomína plody guavy.',
        'Môžeš z výjavu odhadnúť, koľko ľudí predávalo ovocie?',
        'Autor popri zámorských cestách zobrazil aj obživu a prácu. Vybrané postavy však neukazujú zastúpenie povolaní. Porovnaj výjav s trhovými záznamami.'],
      ['Venovanie kráľovi', 'Znak s korunou nad slovami „Dedicada al Rey“, dole letopočet 1734.',
        'Zistíš z venovania, kto všetko mapu vytvoril?',
        'Venovanie vzdáva poctu kráľovi. O práci na tlači vypovedá málo. Vľavo dole hľadaj podpis rytca Nicolása de la Cruz Bagay.'],
    ],
  },
}
const current = ref(1)
const t = computed(() => texts[lang.value])
const view = computed(() => t.value.views[current.value])
</script>

<template>
  <div class="stack" :lang="lang">
    <strong>{{ t.prompt }}</strong>
    <div class="images">
      <div class="overview">
        <img :src="overview" :alt="t.overview" width="1024" height="942" />
        <button v-for="(detail, i) in details" :key="i" :style="bounds(detail.rect)"
          :aria-label="`${i + 1}. ${t.views[i][0]}`" :aria-pressed="current === i" @click="current = i">
          <span>{{ i + 1 }}</span>
        </button>
      </div>
      <div class="detail">
        <a :href="details[current].image" target="_blank" rel="noreferrer" :aria-label="t.zoom">
          <img :src="details[current].image" :alt="view[1]" />
          <span><Maximize2 /></span>
        </a>
        <div aria-live="polite">
          <h2>{{ current + 1 }} · {{ view[0] }}</h2>
          <p>{{ view[2] }}</p>
        </div>
      </div>
    </div>
    <details :key="current">
      <summary>{{ t.compare }}</summary>
      <p>{{ view[3] }}</p>
    </details>
    <small><a class="link" href="https://www.loc.gov/item/2013585226/" target="_blank" rel="noreferrer">{{ t.source }}</a>
      · Pedro Murillo Velarde &amp; Nicolás de la Cruz Bagay, Manila, 1734 · Library of Congress, Geography and Map Division.</small>
  </div>
</template>

<style scoped>
.images { display: grid; grid-template-columns: 1.16fr 1fr; gap: 20px; align-items: start }
.overview, .detail a { position: relative; display: block }
img { display: block; width: 100%; height: auto; border-radius: 6px }
button { position: absolute; border: 2px solid #fff9; border-radius: 4px; background: #10111412; display: grid; place-items: center }
button[aria-pressed=true], button:hover, button:focus-visible { border-color: #121319; background: #fffc }
button[aria-pressed=true] { outline: 2px solid #fff; background: #fff3 }
span { width: 28px; height: 28px; display: grid; place-items: center; background: #15161a; color: white; font-weight: 650;
  border: 1px solid white; border-radius: 50% }
button[aria-pressed=true] span { color: #14141b; background: var(--teal); border-color: #121319 }
.detail a span { position: absolute; bottom: 8px; right: 8px; border-radius: 6px }
.detail img { height: auto; aspect-ratio: 1.22; object-fit: contain; background: var(--surface) }
h2 { margin: 12px 0 4px }
details p { color: var(--ink); margin-top: 10px }
@media (max-width: 650px) {
  .images { grid-template-columns: 1fr; gap: 14px }
  .overview { width: min(100%, 300px); justify-self: center }
}
</style>
