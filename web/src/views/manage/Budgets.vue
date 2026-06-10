<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { useDataStore } from '../../stores/data'
import { api } from '../../api/resources'
import { fenToYuan, fmtMoney, monthStr, yuanToFen } from '../../utils/money'
import type { Budget } from '../../types'

const data = useDataStore()
const period = ref(monthStr())
const budgets = ref<Budget[]>([])
const drafts = reactive<Record<string, string>>({})
const msg = ref('')

const overall = computed(() => budgets.value.find((b) => !b.categoryId) || null)
function catBudget(id: number): Budget | undefined {
  return budgets.value.find((b) => b.categoryId === id)
}

async function load() {
  await data.loadAll()
  budgets.value = await api.budgets(period.value)
  drafts['overall'] = overall.value ? String(fenToYuan(overall.value.amount)) : ''
  for (const c of data.expenseCategories) {
    const b = catBudget(c.id)
    drafts['c' + c.id] = b ? String(fenToYuan(b.amount)) : ''
  }
}

async function save(categoryId: number | null, key: string) {
  const raw = drafts[key]
  const amount = raw ? yuanToFen(raw) : 0
  await api.setBudget(period.value, categoryId, amount)
  msg.value = '✓ 已保存'
  await load()
}

function pct(b?: Budget): number {
  if (!b || !b.amount) return 0
  return Math.min(100, Math.round(((b.spent || 0) / b.amount) * 100))
}

onMounted(load)
</script>

<template>
  <div class="container">
    <div class="row" style="gap: 8px">
      <router-link to="/settings" class="icon-btn">‹ 返回</router-link>
      <h1 class="page-title" style="margin: 8px 0">预算</h1>
    </div>

    <div class="card">
      <div class="field" style="margin: 0">
        <label>月份</label>
        <input v-model="period" class="input" type="month" @change="load" />
      </div>
    </div>

    <div class="section-title">总预算</div>
    <div class="card">
      <div class="row" style="gap: 8px">
        <input v-model="drafts['overall']" class="input" type="number" step="0.01" placeholder="不限" />
        <button class="btn sm" @click="save(null, 'overall')">保存</button>
      </div>
      <div v-if="overall" style="margin-top: 8px">
        <div class="bar" :class="{ over: (overall.spent || 0) > overall.amount }">
          <span :style="{ width: pct(overall) + '%' }"></span>
        </div>
        <div class="muted mono" style="font-size: 12px; margin-top: 4px">
          已花 {{ fmtMoney(overall.spent || 0) }} / {{ fmtMoney(overall.amount) }}
        </div>
      </div>
    </div>

    <div class="section-title">分类预算</div>
    <div class="card" v-for="c in data.expenseCategories" :key="c.id">
      <div class="row" style="gap: 8px">
        <span style="width: 80px">{{ c.name }}</span>
        <input v-model="drafts['c' + c.id]" class="input" type="number" step="0.01" placeholder="不限" />
        <button class="btn sm" @click="save(c.id, 'c' + c.id)">保存</button>
      </div>
      <div v-if="catBudget(c.id)" style="margin-top: 8px">
        <div class="bar" :class="{ over: (catBudget(c.id)!.spent || 0) > catBudget(c.id)!.amount }">
          <span :style="{ width: pct(catBudget(c.id)) + '%' }"></span>
        </div>
        <div class="muted mono" style="font-size: 12px; margin-top: 4px">
          已花 {{ fmtMoney(catBudget(c.id)!.spent || 0) }} / {{ fmtMoney(catBudget(c.id)!.amount) }}
        </div>
      </div>
    </div>
    <p v-if="msg" class="muted" style="text-align: center; font-size: 13px">{{ msg }}</p>
  </div>
</template>
