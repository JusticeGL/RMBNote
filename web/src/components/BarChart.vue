<script setup lang="ts">
import { computed } from 'vue'
import { fmtAmount } from '../utils/money'

// A grouped income/expense bar chart drawn with plain SVG.
const props = defineProps<{
  labels: string[]
  income: number[]
  expense: number[]
}>()

const W = 320
const H = 160
const pad = 24

const max = computed(() => {
  const m = Math.max(1, ...props.income, ...props.expense)
  return m
})

const groups = computed(() =>
  props.labels.map((label, i) => {
    const gw = (W - pad * 2) / props.labels.length
    const x = pad + gw * i
    const bw = Math.min(14, gw / 3)
    const incH = ((props.income[i] || 0) / max.value) * (H - pad * 2)
    const expH = ((props.expense[i] || 0) / max.value) * (H - pad * 2)
    return {
      label: label.slice(5), // mm only
      incX: x + gw / 2 - bw - 1,
      expX: x + gw / 2 + 1,
      bw,
      incY: H - pad - incH,
      expY: H - pad - expH,
      incH,
      expH,
      cx: x + gw / 2,
    }
  }),
)
</script>

<template>
  <div>
    <svg :viewBox="`0 0 ${W} ${H}`" width="100%" :height="H" preserveAspectRatio="xMidYMid meet">
      <line :x1="pad" :y1="H - pad" :x2="W - pad" :y2="H - pad" stroke="#e6e8eb" />
      <g v-for="(g, i) in groups" :key="i">
        <rect :x="g.incX" :y="g.incY" :width="g.bw" :height="g.incH" rx="2" fill="var(--income)" />
        <rect :x="g.expX" :y="g.expY" :width="g.bw" :height="g.expH" rx="2" fill="var(--expense)" />
        <text :x="g.cx" :y="H - pad + 12" text-anchor="middle" font-size="9" fill="#909399">
          {{ g.label }}
        </text>
      </g>
    </svg>
    <div class="row" style="justify-content: center; gap: 18px; font-size: 12px">
      <span><span class="dot" style="background: var(--income)"></span>收入</span>
      <span><span class="dot" style="background: var(--expense)"></span>支出</span>
      <span class="muted">峰值 {{ fmtAmount(max) }}</span>
    </div>
  </div>
</template>

<style scoped>
.dot {
  display: inline-block;
  width: 8px;
  height: 8px;
  border-radius: 2px;
  margin-right: 4px;
}
</style>
