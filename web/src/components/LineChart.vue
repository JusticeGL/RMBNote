<script setup lang="ts">
import { computed } from 'vue'
import { fmtAmount } from '../utils/money'

// A net-worth line chart drawn with SVG.
const props = defineProps<{
  points: { date: string; value: number }[]
}>()

const W = 320
const H = 150
const pad = 8

const bounds = computed(() => {
  const vals = props.points.map((p) => p.value)
  const min = Math.min(0, ...vals)
  const max = Math.max(1, ...vals)
  return { min, max }
})

const path = computed(() => {
  const n = props.points.length
  if (n === 0) return ''
  const { min, max } = bounds.value
  const span = max - min || 1
  return props.points
    .map((p, i) => {
      const x = n === 1 ? W / 2 : pad + (i / (n - 1)) * (W - pad * 2)
      const y = H - pad - ((p.value - min) / span) * (H - pad * 2)
      return `${i === 0 ? 'M' : 'L'}${x.toFixed(1)},${y.toFixed(1)}`
    })
    .join(' ')
})

const area = computed(() => {
  if (!path.value) return ''
  return `${path.value} L${W - pad},${H - pad} L${pad},${H - pad} Z`
})

const last = computed(() => props.points[props.points.length - 1])
</script>

<template>
  <div>
    <svg :viewBox="`0 0 ${W} ${H}`" width="100%" :height="H" preserveAspectRatio="none">
      <path :d="area" fill="rgba(24,160,88,0.10)" />
      <path :d="path" fill="none" stroke="var(--brand)" stroke-width="2" />
    </svg>
    <div class="row between" style="font-size: 12px" v-if="points.length">
      <span class="muted">{{ points[0].date }}</span>
      <span class="muted">最新 {{ fmtAmount(last.value) }}</span>
    </div>
  </div>
</template>
