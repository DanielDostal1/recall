import type { Country } from './atlas/map'

export function shuffle<T>(pool: T[]) {
  const shuffled = pool.slice()
  for (let i = shuffled.length - 1; i > 0; i--) {
    const j = Math.floor(Math.random() * (i + 1))
    ;[shuffled[i], shuffled[j]] = [shuffled[j], shuffled[i]]
  }
  return shuffled
}

export function choices(target: Country, pool: Country[]) {
  const others = shuffle(pool.filter(c => c.id !== target.id)).slice(0, 2)
  return shuffle([target, ...others])
}
