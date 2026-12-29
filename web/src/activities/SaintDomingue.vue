<script setup lang="ts">
import { computed, ref } from 'vue'
import { Maximize2, RotateCcw } from '@lucide/vue'
import { useLanguage } from './language'
import { shuffle } from './play'
import plain from './cap-1786.webp'

const props = defineProps<{ language?: string }>()
const lang = useLanguage(props)
const texts = {
  en: {
    map: '1786 · The plain of Cap-Français',
    alt: 'Named parcels of land extend inland from a coastal town at the bottom of the map.',
    read: 'North is at the bottom. Find the port’s street grid at lower right. Look inland from the coast to the named plots. Whose work is missing from this record of property?',
    original: 'Full map', zoom: 'Enlarge this detail', order: 'Starting from the map, pick the earliest remaining event.',
    events: [
      ['Enslaved people rise on the northern plain', 'The estates behind the port became a centre of revolt five years after this survey appeared. The map alone cannot tell us why people rebelled.'],
      ['France grants free men of color the same voting rights as white men', 'The April law dropped an earlier requirement that both parents be free. Slavery continued.'],
      ['Sonthonax proclaims emancipation in the north', 'Rival powers sought recruits. On 29 August, the commissioner declared enslaved people free but required plantation workers to stay on the estates.'],
      ['The Convention in Paris decrees abolition in all French colonies', 'The vote on 4 February came after local emancipation. It cannot have started the earlier uprising.'],
      ['Haiti declares independence', 'Ending colonial rule was a separate struggle. It took another decade after the vote in Paris.'],
    ],
    retry: 'That came later. Look for an earlier event.', again: 'Rebuild the timeline',
    reflect: 'Which event would you use to challenge the claim that freedom began with a vote in Paris?',
  },
  cs: {
    map: '1786 · Rovina u Cap-Français',
    alt: 'Od pobřežního města u dolního okraje mapy se do vnitrozemí táhnou pojmenované pozemky.',
    read: 'Sever je dole. Vpravo dole najdi síť ulic přístavního města. Od pobřeží postupuj do vnitrozemí k pojmenovaným pozemkům. Čí práci na této mapě vlastnických vztahů nevidíš?',
    original: 'Celá mapa', zoom: 'Zvětšit výřez', order: 'Začni rokem vydání mapy. Ze zbývajících událostí vždy vyber tu nejstarší.',
    events: [
      ['Zotročení lidé na severní rovině povstali', 'Pět let po vydání mapy se plantáže v zázemí přístavu staly ohniskem povstání. Důvody vzpoury ze samotné mapy nevyčteš.'],
      ['Francie přiznala svobodným mužům stejné volební právo bez ohledu na barvu pleti', 'Dubnový zákon už nevyžadoval, aby oba rodiče byli svobodní. Otroctví trvalo dál.'],
      ['Sonthonax vyhlásil na severu osvobození z otroctví', 'Soupeřící mocnosti hledaly vojáky. Komisař 29. srpna vyhlásil svobodu zotročených lidí, přitom ale nařídil pracovníkům plantáží, aby na nich zůstali.'],
      ['Konvent v Paříži zrušil otroctví ve všech francouzských koloniích', 'Hlasování 4. února přišlo až po místním osvobození. Nemohlo tedy vyvolat dřívější povstání.'],
      ['Haiti vyhlásilo nezávislost', 'Ukončení koloniální nadvlády si vyžádalo další boj. Od hlasování v Paříži uplynulo ještě deset let.'],
    ],
    retry: 'To se stalo později. Hledej dřívější událost.', again: 'Sestavit časovou osu znovu',
    reflect: 'Kterou událostí zpochybníš tvrzení, že svoboda začala hlasováním v Paříži?',
  },
  sk: {
    map: '1786 · Rovina pri Cap-Français',
    alt: 'Od pobrežného mesta pri dolnom okraji mapy sa do vnútrozemia tiahnu pomenované pozemky.',
    read: 'Sever je dole. Vpravo dole nájdi sieť ulíc prístavného mesta. Od pobrežia postupuj do vnútrozemia k pomenovaným pozemkom. Čiu prácu na tejto mape vlastníckych vzťahov nevidíš?',
    original: 'Celá mapa', zoom: 'Zväčšiť výrez', order: 'Začni rokom vydania mapy. Zo zvyšných udalostí vždy vyber tú najstaršiu.',
    events: [
      ['Zotročení ľudia na severnej rovine povstali', 'Päť rokov po vydaní mapy sa plantáže v zázemí prístavu stali ohniskom povstania. Dôvody vzbury zo samotnej mapy nevyčítaš.'],
      ['Francúzsko priznalo slobodným mužom rovnaké volebné právo bez ohľadu na farbu pleti', 'Aprílový zákon už nevyžadoval, aby boli obaja rodičia slobodní. Otroctvo trvalo ďalej.'],
      ['Sonthonax vyhlásil na severe oslobodenie z otroctva', 'Súperiace mocnosti hľadali vojakov. Komisár 29. augusta vyhlásil slobodu zotročených ľudí, no pracovníkom plantáží prikázal, aby na nich zostali.'],
      ['Konvent v Paríži zrušil otroctvo vo všetkých francúzskych kolóniách', 'Hlasovanie 4. februára prišlo až po miestnom oslobodení. Nemohlo teda vyvolať skoršie povstanie.'],
      ['Haiti vyhlásilo nezávislosť', 'Ukončenie koloniálnej nadvlády si vyžiadalo ďalší boj. Od hlasovania v Paríži uplynulo ešte desať rokov.'],
    ],
    retry: 'To sa stalo neskôr. Hľadaj skoršiu udalosť.', again: 'Zostaviť časovú os znova',
    reflect: 'Ktorou udalosťou spochybníš tvrdenie, že sloboda sa začala hlasovaním v Paríži?',
  },
}
const t = computed(() => texts[lang.value])
const years = [1791, 1792, 1793, 1794, 1804]
const order = ref(shuffle(years.map((_, i) => i)))
const placed = ref(0)
const wrong = ref<number>()

function choose(i: number) {
  if (i !== placed.value) {
    wrong.value = i
    return
  }
  wrong.value = undefined
  placed.value++
}
</script>

<template>
  <div class="exhibit" :lang="lang">
    <div class="stack">
      <h2>{{ t.map }}</h2>
      <a class="detail" :href="plain" target="_blank" rel="noreferrer" :aria-label="t.zoom">
        <img :src="plain" width="1504" height="1632" :alt="t.alt" />
        <Maximize2 />
      </a>
      <p>{{ t.read }}</p>
      <small><a class="link" href="https://www.loc.gov/item/73695940/" target="_blank" rel="noreferrer">{{ t.original }}</a>
        · René Phelipeau, Paris, 1786 · Library of Congress, Geography and Map Division.</small>
    </div>
    <div class="stack timeline">
      <strong>{{ placed === years.length ? t.reflect : t.order }}</strong>
      <div v-for="(year, i) of years.slice(0, placed)" :key="year" class="event">
        <b>{{ year }}</b> {{ t.events[i][0] }}
      </div>
      <div role="status" aria-atomic="true">
        <p v-if="wrong !== undefined" class="wrong">{{ t.retry }}</p>
        <p v-else-if="placed"><b>{{ years[placed - 1] }}</b> {{ t.events[placed - 1][1] }}</p>
      </div>
      <button v-for="i of order.filter(i => i >= placed)" :key="i" class="box" :class="{ later: wrong === i }"
        @click="choose(i)">{{ t.events[i][0] }}</button>
      <button v-if="placed === years.length" class="btn" @click="placed = 0; order = shuffle(order)">
        <RotateCcw />{{ t.again }}
      </button>
    </div>
  </div>
</template>

<style scoped>
.exhibit { display: flex; gap: 24px; flex-wrap: wrap }
.stack { flex: 1 1 280px; gap: 12px }
.timeline { flex-grow: 1.3 }
.detail { display: block; position: relative; align-self: center }
img { display: block; width: 100%; max-width: 380px; height: auto; border-radius: 8px }
.detail svg { position: absolute; bottom: 10px; right: 10px; width: 32px; height: 32px; background: var(--sidebar);
  padding: 7px; border-radius: 5px }
.event { padding-left: 12px; border-left: 2px solid var(--teal) }
b { font: 550 14px var(--mono); color: var(--teal); margin-right: 5px }
.box { text-align: left; padding: 14px }
.box:hover { border-color: var(--accent) }
.later { border-color: var(--red) }
p { color: #d3d3de }
.wrong { color: var(--red) }
</style>
