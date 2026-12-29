// SI units except where the controls explicitly use degrees, centimetres or nanometres.
export const g = 9.81

export function trajectory({ id, angle, speed }: { id: string; angle: number; speed: number }) {
  const radians = angle * Math.PI / 180
  const forward = speed * Math.cos(radians)
  const up = speed * Math.sin(radians)
  const flight = 2 * up / g
  return { id, forward, up, flight, peak: up * up / (2 * g), range: forward * flight }
}

export function lunarPhase(angle: number) {
  const a = angle % 360
  const index = 2 * Math.floor(a / 90) + (a % 90 ? 1 : 0)
  const cos = Math.cos(a * Math.PI / 180)
  const percent = Math.round(50 * (1 - cos))
  const times = [6, 12, 18].map(h => String((h + a / 15) % 24).padStart(2, '0') + ':00')
  return { a, index, cos, percent, times }
}

export function telescope(diameterCm: number, wavelengthNm: number, seeingArcsec: number) {
  const area = Math.PI * diameterCm ** 2 / 4
  const rayleigh = 1.22 * wavelengthNm * 1e-7 / diameterCm * (648000 / Math.PI)
  return { area, rayleigh, limit: Math.max(rayleigh, seeingArcsec) }
}

export function tiles({ base, hit, falseAlarm }: { base: number; hit: number; falseAlarm: number }) {
  const cracked = base * 100
  const trueFlags = base * hit
  const falseFlags = (100 - base) * falseAlarm
  const flags = trueFlags + falseFlags
  return { cracked, trueFlags, falseFlags, flags, share: flags ? trueFlags / flags : null }
}

// Rounded iasp91 samples in km and km/s. Repeated depths preserve jumps at boundaries.
const profile = [
  [0, 5.8, 3.36], [20, 5.8, 3.36], [20, 6.5, 3.75], [35, 6.5, 3.75],
  [35, 8.04, 4.47], [120, 8.05, 4.5], [410, 9.03, 4.87], [410, 9.36, 5.07],
  [660, 10.2, 5.6], [660, 10.79, 5.95], [760, 11.06, 6.21], [1500, 12.19, 6.68],
  [2890, 13.69, 7.3], [2890, 8.01, 0], [4000, 9.54, 0], [5150, 10.26, 0],
  [5150, 11.09, 3.44], [6371, 11.24, 3.56],
]

export function seismicSpeeds(depth: number) {
  const i = profile.findLastIndex(([d]) => d <= depth)
  const a = profile[i]
  const b = profile[i + 1]
  if (!b) return a.slice(1)
  const fraction = (depth - a[0]) / (b[0] - a[0])
  return [1, 2].map(j => a[j] + fraction * (b[j] - a[j]))
}
