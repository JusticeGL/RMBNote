<script setup lang="ts">
import { computed } from 'vue'
import { fmtAmount } from '../utils/money'

// A donut chart for category breakdown, drawn with SVG arcs.
const props = defineProps<{
  data: { label: string; value: number }[]
}>()

const PALETTE = [
  '#18a058',
  '#2080f0',
  '#f0a020',
  '#d03050',
  '#8a2be2',
  '#00b4d8',
  '#e8590c',
  '#7048e8',
  '#909399',
]

const total = computed(() => props.data.reduce((s, d) => s + d.value, 0))

const R = 60
const C = 80
const stroke = 26

const segments = computed(() => {
  const t = total.value || 1
  let acc = 0
  const circ = 2 * Math.PI * R
  return props.data.slice(0, 9).map((d, i) => {
    const frac = d.value / t
    const seg = {
      color: PALETTE[i % PALETTE.length],
      dash: `${frac * circ} ${circ}`,
      offset: -acc * circ,
      label: d.label,
      value: d.value,
      pct: Math.round(frac * 100),
    }
    acc += frac
    return seg
  })
})
</script>

<template>
  <div class="donut-wrap">
    <svg :viewBox="`0 0 ${C * 2} ${C * 2}`" width="160" height="160">
      <circle :cx="C" :cy="C" :r="R" fill="none" stroke="#eef0f2" :stroke-width="stroke" />
      <circle
        v-for="(s, i) in segments"
        :key="i"
        :cx="C"
        :cy="C"
        :r="R"
        fill="none"
        :stroke="s.color"
        :stroke-width="stroke"
        :stroke-dasharray="s.dash"
        :stroke-dashoffset="s.offset"
        :transform="`rotate(-90 ${C} ${C})`"
      />
      <text :x="C" :y="C - 2" text-anchor="middle" font-size="11" fill="#909399">合计</text>
      <text :x="C" :y="C + 14" text-anchor="middle" font-size="14" font-weight="600">
        {{ fmtAmount(total) }}
      </text>
    </svg>
    <div class="legend">
      <div v-for="(s, i) in segments" :key="i" class="leg-item">
        <span class="sw" :style="{ background: s.color }"></span>
        <span class="lname">{{ s.label }}</span>
        <span class="muted mono">{{ s.pct }}%</span>
      </div>
    </div>
  </div>
</template>

<style scoped>
.donut-wrap {
  display: flex;
  align-items: center;
  gap: 16px;
  flex-wrap: wrap;
}
.legend {
  flex: 1;
  min-width: 150px;
  display: flex;
  flex-direction: column;
  gap: 6px;
}
.leg-item {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: 13px;
}
.sw {
  width: 10px;
  height: 10px;
  border-radius: 3px;
}
.lname {
  flex: 1;
}
</style>
