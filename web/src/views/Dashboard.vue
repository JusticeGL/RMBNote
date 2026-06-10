<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { api } from '../api/resources'
import { fmtMoney, monthStr } from '../utils/money'
import BarChart from '../components/BarChart.vue'
import DonutChart from '../components/DonutChart.vue'
import LineChart from '../components/LineChart.vue'
import type { Budget, CategorySlice, MonthFlow, NetSnapshot, Overview } from '../types'

const overview = ref<Overview | null>(null)
const trend = ref<MonthFlow[]>([])
const cats = ref<CategorySlice[]>([])
const snaps = ref<NetSnapshot[]>([])
const budgets = ref<Budget[]>([])
const loading = ref(true)

const trendLabels = computed(() => trend.value.map((m) => m.month))
const trendIncome = computed(() => trend.value.map((m) => m.income))
const trendExpense = computed(() => trend.value.map((m) => m.expense))

const donutData = computed(() =>
  cats.value.map((c) => ({ label: c.categoryName, value: c.total })),
)

const linePoints = computed(() =>
  snaps.value.map((s) => ({ date: s.date, value: s.netWorthBase })),
)

function pct(b: Budget): number {
  if (!b.amount) return 0
  return Math.min(100, Math.round(((b.spent || 0) / b.amount) * 100))
}

onMounted(async () => {
  try {
    const [ov, tr, ct, sn, bg] = await Promise.all([
      api.overview(),
      api.trend(6),
      api.categoryBreakdown('expense'),
      api.networthSeries(),
      api.budgets(monthStr()),
    ])
    overview.value = ov
    trend.value = tr
    cats.value = ct
    snaps.value = sn
    budgets.value = bg
  } finally {
    loading.value = false
  }
})
</script>

<template>
  <div class="container">
    <div class="row between">
      <h1 class="page-title">概览</h1>
      <span class="muted" style="font-size: 13px">{{ overview?.month }}</span>
    </div>

    <div class="card" v-if="overview">
      <div class="stat-label">净资产（折 CNY）</div>
      <div class="stat" style="font-size: 30px; color: var(--brand)">
        {{ fmtMoney(overview.netWorth.netWorthBase) }}
      </div>
      <div class="stat-grid" style="margin-top: 14px">
        <div>
          <div class="stat-label">本月收入</div>
          <div class="stat amt-income" style="font-size: 18px">
            {{ fmtMoney(overview.monthIncome) }}
          </div>
        </div>
        <div>
          <div class="stat-label">本月支出</div>
          <div class="stat amt-expense" style="font-size: 18px">
            {{ fmtMoney(overview.monthExpense) }}
          </div>
        </div>
      </div>
    </div>

    <div class="card" v-if="trend.length">
      <div class="section-title" style="margin-top: 0">收支趋势</div>
      <BarChart :labels="trendLabels" :income="trendIncome" :expense="trendExpense" />
    </div>

    <div class="card" v-if="cats.length">
      <div class="section-title" style="margin-top: 0">本月支出构成</div>
      <DonutChart :data="donutData" />
    </div>

    <div class="card" v-if="linePoints.length > 1">
      <div class="section-title" style="margin-top: 0">净资产走势</div>
      <LineChart :points="linePoints" />
    </div>

    <div class="card" v-if="budgets.length">
      <div class="section-title" style="margin-top: 0">本月预算</div>
      <div v-for="b in budgets" :key="b.id" style="margin-bottom: 12px">
        <div class="row between" style="font-size: 14px">
          <span>{{ b.categoryName }}</span>
          <span class="mono muted">
            {{ fmtMoney(b.spent || 0) }} / {{ fmtMoney(b.amount) }}
          </span>
        </div>
        <div class="bar" :class="{ over: (b.spent || 0) > b.amount }" style="margin-top: 5px">
          <span :style="{ width: pct(b) + '%' }"></span>
        </div>
      </div>
    </div>

    <div v-if="loading" class="empty">加载中…</div>
  </div>
</template>
