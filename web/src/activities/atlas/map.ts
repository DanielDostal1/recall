import { geoAzimuthalEqualArea, geoContains, geoEqualEarth, geoGraticule10, geoPath } from 'd3-geo'
import { feature, merge } from 'topojson-client'
import type { GeometryCollection, MultiPolygon, Topology } from 'topojson-specification'
import Africa from './Africa.json' with { type: 'json' }
import Americas from './Americas.json' with { type: 'json' }
import Asia from './Asia.json' with { type: 'json' }
import Europe from './Europe.json' with { type: 'json' }
import Oceania from './Oceania.json' with { type: 'json' }
import cs from './cs.json' with { type: 'json' }
import sk from './sk.json' with { type: 'json' }

export const regions = { Africa, Americas, Asia, Europe, Oceania }
export type Region = keyof typeof regions
export const countries = (Object.keys(regions) as Region[]).flatMap(region =>
  regions[region].map(c => ({ ...c, region })))
export type Country = typeof countries[number]

export function profiles(language: 'en' | 'cs' | 'sk') {
  if (language === 'en') return countries
  const text: Record<string, string[]> = language === 'cs' ? cs : sk
  return countries.map(c => {
    const [name, clue, fact] = text[c.id]
    return { ...c, name, clue, fact }
  })
}

export function boundaries(world: Topology<{ countries: GeometryCollection }>) {
  const land = world.objects.countries
  const shapes = feature(world, land).features
  // Natural Earth groups Crimea with Russia. Use Ukraine's internationally recognised border (UNGA 68/262).
  const russia = shapes.find(s => s.id === '643')!
  const ukraine = shapes.find(s => s.id === '804')!
  if (russia.geometry.type === 'MultiPolygon' && !geoContains(ukraine, [34, 45])) {
    const index = russia.geometry.coordinates.findIndex(coordinates =>
      geoContains({ type: 'Polygon', coordinates }, [34, 45]))
    if (index >= 0) {
      const source = (id: string) => land.geometries.find(g => g.id === id) as MultiPolygon
      ukraine.geometry = merge(world, [source('804'), { type: 'Polygon', arcs: source('643').arcs[index] }])
      russia.geometry.coordinates.splice(index, 1)
    }
  }
  return shapes
}

export function project(shapes: ReturnType<typeof boundaries>, europe: boolean) {
  // Keep the Pacific practice points together and use a local aspect for the Europe game.
  const projection = europe
    ? geoAzimuthalEqualArea().rotate([-16, -54]).translate([500, 247]).scale(710).clipAngle(58)
    : geoEqualEarth().rotate([-20, 0]).fitExtent([[14, 8], [986, 532]], { type: 'Sphere' })
  const draw = geoPath(projection)
  const area = new Map<string, number>()
  const paths = shapes.flatMap(shape => {
    const d = draw(shape)
    if (!d) return []
    const id = String(shape.id ?? '')
    area.set(id, (area.get(id) ?? 0) + draw.area(shape))
    return [{ id, d }]
  })
  const points = countries.filter(c => !europe || c.region === 'Europe').map(c => {
    const [x, y] = projection([c.point[0], c.point[1]])!
    // At 1:50m some islands are subpixel; Tuvalu has no polygon at all.
    return { id: c.id, region: c.region, x, y, area: area.get(c.id) ?? 0 }
  })
  return { paths, points, ocean: draw({ type: 'Sphere' })!, grid: draw(geoGraticule10())! }
}

export function frame(points: { x: number; y: number }[]) {
  const x = points.map(p => p.x)
  const y = points.map(p => p.y)
  const dx = Math.max(...x) - Math.min(...x)
  const dy = Math.max(...y) - Math.min(...y)
  return {
    x: Math.min(...x) + dx / 2, y: Math.min(...y) + dy / 2,
    zoom: Math.min(780 / dx, 406 / dy, 9),
  }
}
