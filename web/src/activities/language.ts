import { computed } from 'vue'
import registry from './registry.json'

export type ActivityID = keyof typeof registry

const titles: Record<ActivityID, [string, string]> = {
  projectile: ['Šikmý vrh', 'Šikmý vrh'],
  'moon-phases': ['Fáze Měsíce', 'Fázy Mesiaca'],
  circulation: ['Cesta červené krvinky', 'Cesta červenej krvinky'],
  'oxygen-body': ['Kyslík při jízdě do kopce', 'Kyslík pri jazde do kopca'],
  'base-rates': ['Jak spolehlivý je signál?', 'Aký spoľahlivý je signál?'],
  europe: ['Najdi státy Evropy', 'Nájdi štáty Európy'],
  'world-atlas': ['Atlas světa', 'Atlas sveta'],
  'manila-1734': ['Mapa Filipín z roku 1734', 'Mapa Filipín z roku 1734'],
  'saint-domingue': ['Od povstání k nezávislosti', 'Od povstania k nezávislosti'],
  'half-life': ['Izotopové hodiny', 'Izotopové hodiny'],
  'earth-interior': ['Nitro Země', 'Vnútro Zeme'],
  telescope: ['Rozlišovací schopnost dalekohledu', 'Rozlišovacia schopnosť ďalekohľadu'],
}

function language(code?: string) {
  const primary = code?.split('-')[0]
  return primary === 'cs' || primary === 'sk' ? primary : 'en'
}

export function activityTitle(id: ActivityID, code?: string) {
  const lang = language(code)
  return lang === 'en' ? registry[id].title : titles[id][lang === 'cs' ? 0 : 1]
}

export function useLanguage(props: { language?: string }) {
  return computed(() => language(props.language))
}
