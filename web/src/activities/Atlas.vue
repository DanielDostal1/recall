<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { ArrowRight, Check, Compass, MapPin, RotateCcw, Shuffle, X } from '@lucide/vue'
import { useLanguage } from './language'
import MapView from './atlas/MapView.vue'
import { countries, profiles, regions, type Country, type Region } from './atlas/map'
import { choices, shuffle } from './play'

const props = defineProps<{ language?: string; europe?: boolean }>()
const lang = useLanguage(props)
const texts = {
  en: {
    regions: { Africa: 'Africa', Americas: 'Americas', Asia: 'Asia', Europe: 'Europe', Oceania: 'Oceania' },
    region: 'Region', all: 'World', choose: 'Choose a country', shuffle: 'Random country',
    explore: 'Explore', play: 'Find countries', find: 'Find', correct: 'Correct', answer: 'Your choice',
    alternative: 'Choose a location in words', next: 'Next', again: 'New round', retry: 'Retry missed',
    start: 'Choose a country on the map or in the list. Where is the nearest sea? Which countries lie in between?',
    help: 'Dots mark small countries. Tap a cluster to zoom in, then drag or choose a dot. You can also use the written clues.',
    source: 'Read more', score: 'Score', plus: 'Zoom in', minus: 'Zoom out', reset: 'Reset view',
    loading: 'Drawing the map…', error: 'Map unavailable · Retry',
    note: '193 UN members and two observers, grouped by UN M49. Simplified outlines. Some territories are shown in grey. Borders do not settle sovereignty.',
  },
  cs: {
    regions: { Africa: 'Afrika', Americas: 'Amerika', Asia: 'Asie', Europe: 'Evropa', Oceania: 'Oceánie' },
    region: 'Oblast', all: 'Svět', choose: 'Vyber stát', shuffle: 'Náhodný stát',
    explore: 'Prozkoumat', play: 'Hledat státy', find: 'Najdi na mapě', correct: 'Správně', answer: 'Tvoje volba',
    alternative: 'Vyber polohu podle popisu', next: 'Další', again: 'Nové kolo', retry: 'Zopakovat chyby',
    start: 'Vyber stát na mapě nebo v seznamu. Kde je nejbližší moře? Přes které státy vede cesta k němu?',
    help: 'Tečky označují malé státy. Klepnutím na shluk teček si mapu přiblížíš. Posouvej ji tažením nebo vybírej ze slovních popisů.',
    source: 'Více o místě', score: 'Skóre', plus: 'Přiblížit', minus: 'Oddálit', reset: 'Výchozí pohled',
    loading: 'Načítám mapu…', error: 'Mapa není dostupná · Zkusit znovu',
    note: '193 členů OSN a dva pozorovatelské státy podle členění OSN M49. Hranice jsou zjednodušené, některá území šedá. Mapa nerozhoduje o svrchovanosti.',
  },
  sk: {
    regions: { Africa: 'Afrika', Americas: 'Amerika', Asia: 'Ázia', Europe: 'Európa', Oceania: 'Oceánia' },
    region: 'Oblasť', all: 'Svet', choose: 'Vyber štát', shuffle: 'Náhodný štát',
    explore: 'Preskúmať', play: 'Hľadať štáty', find: 'Nájdi na mape', correct: 'Správne', answer: 'Tvoja voľba',
    alternative: 'Vyber polohu podľa opisu', next: 'Ďalej', again: 'Nové kolo', retry: 'Zopakovať chyby',
    start: 'Vyber štát na mape alebo v zozname. Kde je najbližšie more? Cez ktoré štáty vedie cesta k nemu?',
    help: 'Bodky označujú malé štáty. Ťuknutím na zhluk bodiek si mapu priblížiš. Posúvaj ju ťahaním alebo vyberaj zo slovných opisov.',
    source: 'Viac o mieste', score: 'Skóre', plus: 'Priblížiť', minus: 'Oddialiť', reset: 'Pôvodný pohľad',
    loading: 'Načítavam mapu…', error: 'Mapa nie je dostupná · Skúsiť znova',
    note: '193 členov OSN a dva pozorovateľské štáty podľa členenia OSN M49. Hranice sú zjednodušené, niektoré územia sivé. Mapa nerozhoduje o zvrchovanosti.',
  },
}
const t = computed(() => texts[lang.value])
const region = ref<Region | ''>(props.europe ? 'Europe' : '')
const playing = ref(!!props.europe)
const list = computed(() => profiles(lang.value).filter(c => !region.value || c.region === region.value)
  .sort((a, b) => a.name.localeCompare(b.name, lang.value)))
const pool = computed(() => new Map(list.value.map(c => [c.id, c])))
const deck = ref<Country[]>([])
const index = ref(0)
const missed = ref<Country[]>([])
const selected = ref<Country>()
const answer = ref<Country>()
const target = computed(() => deck.value[index.value])
const options = computed(() => choices(target.value, list.value))
const score = computed(() => index.value + Number(!!answer.value) - missed.value.length)

function next() {
  index.value++
  selected.value = answer.value = undefined
}
function start(items: Country[] = list.value) {
  deck.value = playing.value ? shuffle(items).slice(0, 10) : []
  missed.value = []
  index.value = 0
  selected.value = answer.value = undefined
}
watch([playing, region, lang], () => start(), { immediate: true })
function choose(country: Country) {
  if (!playing.value) {
    selected.value = country
  } else if (!answer.value) {
    answer.value = country
    selected.value = target.value
    if (country.id !== target.value.id) missed.value.push(target.value)
  }
}
</script>

<template>
  <div class="stack atlas" :lang="lang">
    <div class="spread wrap">
      <div class="row switch">
        <button class="btn" :aria-pressed="!playing" @click="playing = false"><Compass />{{ t.explore }}</button>
        <button class="btn" :aria-pressed="playing" @click="playing = true"><MapPin />{{ t.play }}</button>
      </div>
      <select v-model="region" :aria-label="t.region">
        <option value="">{{ t.all }} · {{ countries.length }}</option>
        <option v-for="(entries, key) in regions" :key="key" :value="key">{{ t.regions[key] }} · {{ entries.length }}</option>
      </select>
    </div>
    <div v-if="playing" class="spread wrap challenge" aria-live="polite">
      <div>
        <small>{{ index + 1 }} / {{ deck.length }} · {{ t.score }}: {{ score }}</small>
        <h2 class="row">
          <template v-if="!answer">{{ t.find }}: {{ target.name }}</template>
          <template v-else-if="answer.id === target.id"><Check class="right" />{{ t.correct }} · {{ target.name }}</template>
          <template v-else><X class="wrong" />{{ t.answer }}: {{ answer.name }} → {{ target.name }}</template>
        </h2>
      </div>
      <template v-if="answer">
        <button v-if="index + 1 < deck.length" class="btn primary" @click="next">{{ t.next }} <ArrowRight /></button>
        <div v-else class="row wrap">
          <button v-if="missed.length" class="btn" @click="start(missed)"><RotateCcw />{{ t.retry }}</button>
          <button class="btn primary" @click="start()">{{ t.again }} <ArrowRight /></button>
        </div>
      </template>
    </div>
    <div v-else class="row">
      <select class="grow" :value="selected?.id || ''" :aria-label="t.choose"
        @change="choose(pool.get(($event.target as HTMLSelectElement).value)!)">
        <option disabled value="">{{ t.choose }}</option>
        <option v-for="c in list" :key="c.id" :value="c.id">{{ c.name }}</option>
      </select>
      <button class="btn" :title="t.shuffle" :aria-label="t.shuffle"
        @click="choose(shuffle(list.filter(c => c.id !== selected?.id))[0])"><Shuffle /><span>{{ t.shuffle }}</span></button>
    </div>
    <MapView :region="region" :playing="playing" :selected="selected?.id" :wrong="answer?.id" :pool="pool"
      :labels="t" @choose="choose" />
    <section v-if="selected" class="profile box" aria-live="polite">
      <div class="spread wrap">
        <h2>{{ selected.name }} <small>· {{ t.regions[selected.region] }}</small></h2>
        <a class="link" :href="selected.source" target="_blank" rel="noreferrer">{{ t.source }}</a>
      </div>
      <p>{{ selected.clue }}</p>
      <p>{{ selected.fact }}</p>
    </section>
    <details v-else-if="playing" :key="target.id">
      <summary>{{ t.alternative }}</summary>
      <div class="stack">
        <button v-for="c in options" :key="c.id" class="box" @click="choose(c)">{{ c.clue }}</button>
      </div>
    </details>
    <p v-else>{{ t.start }}</p>
    <small>{{ t.help }}</small>
    <details class="credits">
      <summary>Natural Earth · UN M49</summary>
      <p>{{ t.note }}</p>
      <a class="link" target="_blank" rel="noreferrer" href="https://www.naturalearthdata.com/about/disputed-boundaries-policy/">Natural Earth</a> ·
      <a class="link" target="_blank" rel="noreferrer" href="https://unstats.un.org/unsd/methodology/m49/">UN M49</a> ·
      <a class="link" target="_blank" rel="noreferrer" href="https://docs.un.org/en/A/RES/68/262">UN A/RES/68/262</a> ·
      <a class="link" target="_blank" rel="noreferrer" href="/map-credits.txt" lang="en">Map credits</a>
    </details>
  </div>
</template>

<style scoped>
.atlas { gap: 12px }
.switch { gap: 6px; flex-wrap: wrap }
.switch .btn { padding-inline: 11px }
.switch [aria-pressed=true] { color: #c4baff; background: var(--tint); border-color: #6c629e }
.spread select { width: auto; padding: 8px 10px }
.profile p { color: var(--ink); margin-top: 6px }
.profile p:first-of-type { color: var(--muted) }
.right { color: var(--teal) }
.wrong { color: var(--red) }
.challenge h2 { margin-top: 2px }
details { padding: 8px 0 }
details button { text-align: left }
details button:hover { border-color: var(--accent) }
.credits { color: var(--muted); font-size: 13px }
.credits p { margin: 8px 0 }
@media (max-width: 550px) {
  .spread select { width: 100% }
  .btn span { display: none }
}
</style>
