<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { useDataStore } from '../../stores/data'
import { api } from '../../api/resources'
import { rateToNumber } from '../../utils/money'
import type { RateView } from '../../types'

const data = useDataStore()
const base = ref('CNY')
const rates = ref<RateView[]>([])
const drafts = reactive<Record<string, string>>({})
const msg = ref('')
const busy = ref(false)

const showAdd = ref(false)
const newCur = reactive({ code: '', name: '', symbol: '', decimalDigits: 2 })

const rateMap = computed(() => {
  const m: Record<string, RateView> = {}
  for (const r of rates.value) m[r.currencyCode] = r
  return m
})

async function load() {
  await data.loadAll()
  const res = await api.rates()
  base.value = res.base
  rates.value = res.rates
  for (const c of data.currencies) {
    if (c.code === base.value) continue
    const r = rateMap.value[c.code]
    drafts[c.code] = r ? String(rateToNumber(r.rateToBase)) : ''
  }
}

async function save(code: string) {
  const v = parseFloat(drafts[code])
  if (!isFinite(v) || v <= 0) {
    msg.value = '请输入有效汇率'
    return
  }
  await api.setRate(code, v)
  msg.value = `✓ ${code} 汇率已保存`
  await load()
}

async function refresh() {
  busy.value = true
  msg.value = '联网获取中…'
  try {
    await api.refreshRates()
    msg.value = '✓ 已从 frankfurter 更新'
    await load()
  } catch {
    msg.value = '联网失败，请手动填写'
  } finally {
    busy.value = false
  }
}

async function addCurrency() {
  if (newCur.code.length < 2) {
    msg.value = '请输入币种代码'
    return
  }
  await api.upsertCurrency({
    code: newCur.code.toUpperCase(),
    name: newCur.name,
    symbol: newCur.symbol,
    decimalDigits: newCur.decimalDigits,
  })
  await data.loadAll(true)
  showAdd.value = false
  newCur.code = ''
  newCur.name = ''
  newCur.symbol = ''
  await load()
}

onMounted(load)
</script>

<template>
  <div class="container">
    <div class="row" style="gap: 8px">
      <router-link to="/settings" class="icon-btn">‹ 返回</router-link>
      <h1 class="page-title" style="margin: 8px 0">币种与汇率</h1>
    </div>

    <div class="card">
      <div class="row between">
        <span>主币种：<b>{{ base }}</b></span>
        <button class="btn subtle sm" :disabled="busy" @click="refresh">联网刷新</button>
      </div>
      <p v-if="msg" class="muted" style="margin: 8px 0 0; font-size: 13px">{{ msg }}</p>
    </div>

    <div class="section-title">汇率（1 外币 = ? {{ base }}）</div>
    <div class="card" v-for="c in data.currencies.filter((x) => x.code !== base)" :key="c.code">
      <div class="row" style="gap: 10px">
        <div style="width: 92px">
          <div class="title">{{ c.code }}</div>
          <div class="sub muted">{{ c.name }}</div>
        </div>
        <input v-model="drafts[c.code]" class="input" type="number" step="0.0001" placeholder="未设置" />
        <button class="btn sm" @click="save(c.code)">保存</button>
      </div>
      <div class="muted" style="font-size: 12px; margin-top: 6px" v-if="rateMap[c.code]">
        最近：{{ rateMap[c.code].date }} · 来源 {{ rateMap[c.code].source }}
      </div>
    </div>

    <button class="btn ghost block" style="margin-top: 8px" @click="showAdd = !showAdd">
      {{ showAdd ? '取消' : '+ 添加币种' }}
    </button>
    <div class="card" v-if="showAdd" style="margin-top: 10px">
      <div class="row" style="gap: 8px">
        <input v-model="newCur.code" class="input" placeholder="代码 如 AUD" style="flex: 1" />
        <input v-model="newCur.name" class="input" placeholder="名称" style="flex: 1" />
      </div>
      <div class="row" style="gap: 8px; margin-top: 8px">
        <input v-model="newCur.symbol" class="input" placeholder="符号 如 A$" style="flex: 1" />
        <input v-model.number="newCur.decimalDigits" class="input" type="number" style="width: 90px" />
        <button class="btn" @click="addCurrency">添加</button>
      </div>
    </div>
  </div>
</template>
