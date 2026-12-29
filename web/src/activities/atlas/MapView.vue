<script setup lang="ts">
import { computed, onMounted, ref, shallowRef, watch } from 'vue'
import { Maximize, Minus, Plus } from '@lucide/vue'
import worldURL from 'world-atlas/countries-50m.json?url'
import { boundaries, frame, project, type Country, type Region } from './map'

const props = defineProps<{
  region: Region | ''
  playing: boolean
  selected?: string
  wrong?: string
  pool: Map<string, Country>
  labels: { plus: string; minus: string; reset: string; loading: string; error: string }
}>()
const emit = defineEmits<{ choose: [country: Country] }>()
const shapes = shallowRef<ReturnType<typeof boundaries>>()
const failed = ref(false)
async function load() {
  failed.value = false
  try {
    const response = await fetch(worldURL)
    if (!response.ok) throw new Error()
    shapes.value = boundaries(await response.json())
  } catch {
    failed.value = true
  }
}
onMounted(load)

const colors = { Africa: '#d3a26d', Americas: '#72b3d4', Asia: '#82bea1', Europe: '#ab9de8', Oceania: '#e4938f' }
const europe = computed(() => props.region === 'Europe')
const map = computed(() => shapes.value && project(shapes.value, europe.value))
const points = computed(() => map.value?.points.filter(p => props.pool.has(p.id)) ?? [])
const selected = computed(() => points.value.find(p => p.id === props.selected))
const wrong = computed(() => props.wrong !== props.selected && points.value.find(p => p.id === props.wrong))
const world = { x: 500, y: 270, zoom: 1 }
const view = ref(world)
const dot = computed(() => Math.min(12, 2.5 + view.value.zoom * .7))
const transform = computed(() =>
  `translate(500px, 270px) scale(${view.value.zoom}) translate(${-view.value.x}px, ${-view.value.y}px)`)

function move(x: number, y: number, zoom: number) {
  zoom = Math.max(1, Math.min(zoom, 24))
  const clamp = (point: number, limit: number) => Math.min(limit - limit / (2 * zoom), Math.max(limit / (2 * zoom), point))
  view.value = { x: clamp(x, 1000), y: clamp(y, 540), zoom }
}
function reset() {
  const { x, y, zoom } = props.region && !europe.value && points.value.length ? frame(points.value) : world
  move(x, y, zoom)
}
watch([map, () => props.region, () => props.selected, () => props.playing], () => {
  const point = selected.value
  if (!point) return reset()
  if (wrong.value) {
    const { x, y, zoom } = frame([point, wrong.value])
    return move(x, y, zoom)
  }
  move(point.x, point.y, Math.max(europe.value ? 1.5 : 1.8, Math.min(8, 118 / Math.sqrt(point.area))))
})

function fill(id: string) {
  const c = props.pool.get(id)
  if (!c) return '#374153'
  if (id === props.selected) return '#94ffe0'
  if (id === props.wrong) return 'var(--red)'
  return colors[c.region]
}

let drag: { id: number; x: number; y: number; ox: number; oy: number } | undefined
const dragging = ref(false)
let moved = false
function begin(e: PointerEvent) {
  if (!e.isPrimary || e.button !== 0) return
  moved = false
  drag = { id: e.pointerId, x: e.clientX, y: e.clientY, ox: view.value.x, oy: view.value.y }
}
function pan(e: PointerEvent) {
  if (!drag || drag.id !== e.pointerId) return
  const dx = e.clientX - drag.x
  const dy = e.clientY - drag.y
  if (!moved && Math.hypot(dx, dy) < 5) return
  moved = true
  if (view.value.zoom === 1) return
  const svg = e.currentTarget as SVGSVGElement
  svg.setPointerCapture(e.pointerId)
  dragging.value = true
  const units = 1000 / svg.getBoundingClientRect().width / view.value.zoom
  move(drag.ox - dx * units, drag.oy - dy * units, view.value.zoom)
}
function end() {
  drag = undefined
  dragging.value = false
}
function select(id: string) {
  const c = props.pool.get(id)
  if (c && !moved) emit('choose', c)
}
function chooseDot(p: typeof points.value[number]) {
  if (moved) return
  // Separate overlapping markers before judging a guess.
  if (points.value.some(q => q !== p && Math.hypot(q.x - p.x, q.y - p.y) * view.value.zoom < dot.value * 2)) {
    move(p.x, p.y, view.value.zoom * 4)
  } else select(p.id)
}
</script>

<template>
  <div class="viewport">
    <button v-if="failed" class="btn" @click="load">{{ labels.error }}</button>
    <p v-else-if="!map" role="status">{{ labels.loading }}</p>
    <template v-else>
      <!-- Country picker and text clues provide the keyboard and screen-reader equivalents. -->
      <svg viewBox="0 0 1000 540" aria-hidden="true" :class="{ dragging, zoomed: view.zoom > 1 }"
        @pointerdown="begin" @pointermove="pan" @pointerup="end" @pointercancel="end" @pointerleave="end">
        <g class="camera" :style="{ transform }">
          <path :d="map.ocean" fill="#152337" stroke="#394a61" />
          <path :d="map.grid" fill="none" stroke="#304058" stroke-width=".55" />
          <path v-for="(p, i) in map.paths" :key="i" :d="p.d" :fill="fill(p.id)" :data-country="p.id"
            class="land" :class="{ target: pool.has(p.id) }" @click="select(p.id)">
            <title v-if="!playing && pool.has(p.id)">{{ pool.get(p.id)!.name }}</title>
          </path>
          <template v-for="p in points" :key="p.id">
            <circle v-if="p.area * view.zoom ** 2 < Math.PI * dot ** 2" :cx="p.x" :cy="p.y" :r="dot / view.zoom"
              :data-country="p.id" :fill="fill(p.id)" class="land target" @click="chooseDot(p)">
              <title v-if="!playing">{{ pool.get(p.id)!.name }}</title>
            </circle>
          </template>
          <g v-if="wrong" :transform="`translate(${wrong.x} ${wrong.y}) scale(${1/view.zoom})`" pointer-events="none">
            <circle r="12" fill="#111826" stroke="var(--red)" stroke-width="2" />
            <path d="M-5 -5L5 5M-5 5L5 -5" stroke="var(--red)" stroke-width="3" />
          </g>
          <g v-if="selected" :transform="`translate(${selected.x} ${selected.y}) scale(${1/view.zoom})`" pointer-events="none">
            <circle r="13" fill="none" stroke="#111826" stroke-width="5" />
            <circle r="13" fill="none" stroke="#f7fcff" stroke-width="2.5" />
            <circle r="4" fill="white" stroke="#111826" stroke-width="2" />
          </g>
        </g>
      </svg>
      <div class="tools">
        <button class="icon" :title="labels.plus" :aria-label="labels.plus" :disabled="view.zoom >= 24"
          @click="move(view.x, view.y, view.zoom * 1.8)"><Plus /></button>
        <button class="icon" :title="labels.minus" :aria-label="labels.minus" :disabled="view.zoom <= 1"
          @click="move(view.x, view.y, view.zoom / 1.8)"><Minus /></button>
        <button class="icon" :title="labels.reset" :aria-label="labels.reset" @click="reset"><Maximize /></button>
      </div>
    </template>
  </div>
</template>

<style scoped>
.viewport { position: relative; border: 1px solid var(--border); background: #101926;
  border-radius: 12px; overflow: hidden; aspect-ratio: 1000 / 540; display: grid; place-items: center }
svg { width: 100%; display: block; user-select: none }
.zoomed { cursor: grab; touch-action: none }
.dragging { cursor: grabbing }
.land { stroke: #1c2537; stroke-width: .8; stroke-linejoin: round; vector-effect: non-scaling-stroke }
circle.land { stroke-width: 1.2 }
.target { cursor: pointer }
.dragging .target { pointer-events: none }
.tools { position: absolute; bottom: 10px; right: 10px; background: var(--sidebar);
  display: flex; border-radius: 7px; border: 1px solid var(--line); padding: 2px }
.tools .icon { width: 34px; height: 34px; color: var(--ink) }
@media (hover: hover) and (pointer: fine) {
  .target:hover { fill: white }
}
@media (prefers-reduced-motion: no-preference) {
  svg:not(.dragging) .camera { transition: transform 250ms cubic-bezier(.77, 0, .175, 1) }
}
@media (max-width: 650px) {
  .viewport { aspect-ratio: auto }
  .tools { position: static; justify-self: stretch; justify-content: center; gap: 12px; border: 0 }
}
</style>
