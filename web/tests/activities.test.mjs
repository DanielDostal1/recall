import assert from 'node:assert/strict'
import test from 'node:test'
import { geoContains } from 'd3-geo'
import world from 'world-atlas/countries-50m.json' with { type: 'json' }
import { boundaries, countries, frame, profiles, project, regions } from '../src/activities/atlas/map.ts'
import { choices, shuffle } from '../src/activities/play.ts'
import { lunarPhase, seismicSpeeds, telescope, tiles, trajectory } from '../src/activities/models.ts'

test('complementary throws land together in space, at different times', () => {
  const a = trajectory({ id: 'A', angle: 30, speed: 20 })
  const b = trajectory({ id: 'B', angle: 60, speed: 20 })
  assert.equal(a.range.toFixed(2), '35.31')
  assert.equal(a.flight.toFixed(2), '2.04')
  assert.equal(b.peak.toFixed(2), '15.29')
  assert.ok(a.flight < b.flight && Math.abs(a.range - b.range) < 1e-10)
})

test('the two quarters are equally lit but transit twelve hours apart', () => {
  assert.deepEqual(lunarPhase(0), lunarPhase(360))
  assert.deepEqual([0, 90, 180, 270].map(a => lunarPhase(a).percent), [0, 50, 100, 50])
  assert.deepEqual([90, 270].map(a => lunarPhase(a).times[1]), ['18:00', '06:00'])
})

test('doubling aperture quadruples light collection; seeing can limit resolution', () => {
  const small = telescope(10, 550, 0)
  const large = telescope(20, 550, 1.5)
  assert.equal(large.area, 4 * small.area)
  assert.equal(large.rayleigh.toFixed(3), '0.692')
  assert.equal(small.rayleigh, 2 * large.rayleigh)
  assert.equal(large.limit, 1.5)
})

test('the share of true flags is conditional on being flagged', () => {
  assert.deepEqual(tiles({ base: 1, hit: 90, falseAlarm: 2 }),
    { cracked: 100, trueFlags: 90, falseFlags: 198, flags: 288, share: 0.3125 })
  assert.equal(tiles({ base: 0, hit: 100, falseAlarm: 0 }).share, null)
  assert.equal(tiles({ base: 0, hit: 100, falseAlarm: 1 }).share, 0)
})

test('seismic speeds jump at boundaries and S waves cannot travel in the liquid outer core', () => {
  assert.ok(seismicSpeeds(35)[0] > seismicSpeeds(34)[0])
  assert.ok(seismicSpeeds(2890)[0] < seismicSpeeds(2889)[0])
  for (let depth = 0; depth <= 6371; depth++) {
    const [p, s] = seismicSpeeds(depth)
    assert.ok(p > s && s >= 0)
    assert.equal(s === 0, depth >= 2890 && depth < 5150)
  }
})

test('each locator has the intended land polygon, or the Funafuti point for Tuvalu', () => {
  const land = boundaries(world)
  assert.equal(countries.length, 195)
  assert.equal(new Set(countries.map(c => c.id)).size, 195)
  assert.equal(regions.Europe.length, 44)
  assert.deepEqual(land.filter(f => geoContains(f, [34.1, 44.95])).map(f => f.id), ['804'])
  for (const c of countries) {
    assert.match(c.id, /^\d{3}$/)
    assert.equal(new URL(c.source).protocol, 'https:')
    assert.ok(c.clue && c.fact && c.name)
    if (c.id === '798') {
      assert.deepEqual(c.point, [179.19639, -8.525])
    } else {
      assert.deepEqual(land.filter(f => geoContains(f, c.point)).map(f => f.id), [c.id], c.name)
    }
  }
})

test('all world and European targets are inside the map and regional framing', () => {
  const land = boundaries(world)
  for (const europe of [true, false]) {
    const { points, paths } = project(land, europe)
    assert.equal(points.length, europe ? 44 : 195)
    for (const p of points) {
      assert.ok(p.x > 0 && p.x < 1000 && p.y > 0 && p.y < 540)
      assert.ok(p.id === '798' || paths.some(shape => shape.id === p.id))
      const { x, y, zoom } = frame(points.filter(other => other.region === p.region))
      assert.ok(Math.abs(p.x - x) * zoom < 500 && Math.abs(p.y - y) * zoom < 270)
    }
  }
})

test('the game deals each country once, with three distinct choices and one solution', () => {
  const deck = shuffle(countries)
  assert.equal(new Set(deck).size, countries.length)
  for (const target of deck) {
    const options = choices(target, countries.filter(c => c.region === target.region))
    assert.equal(new Set(options.map(c => c.clue)).size, 3)
    assert.equal(options.filter(c => c.id === target.id).length, 1)
  }
})

test('all three atlases have a name, a distinct written clue and a fact for every country', () => {
  for (const lang of ['en', 'cs', 'sk']) {
    const atlas = profiles(lang)
    assert.equal(new Set(atlas.map(c => c.name)).size, countries.length)
    assert.equal(new Set(atlas.map(c => c.clue)).size, countries.length)
    for (const c of atlas) {
      assert.ok(c.name.trim() && c.clue.trim() && c.fact.trim(), `${lang}: ${c.id}`)
      assert.ok(!c.clue.toLowerCase().includes(c.name.toLowerCase()), `${lang}: ${c.name}`)
    }
  }
})
