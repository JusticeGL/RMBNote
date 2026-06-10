<script setup lang="ts">
import { computed, reactive, ref, watch } from 'vue'
import { useDataStore } from '../stores/data'
import { api } from '../api/resources'
import { fenToYuan, qtyToNumber, qtyToScaled, yuanToFen } from '../utils/money'
import type { AssetKind, AssetMarket, Holding } from '../types'

const props = defineProps<{ initial?: Holding | null; investmentAccounts: { id: number; name: string; currencyCode: string }[] }>()
const emit = defineEmits<{ done: []; cancel: [] }>()

const data = useDataStore()

const KINDS: { value: AssetKind; label: string }[] = [
  { value: 'stock', label: '股票' },
  { value: 'fund', label: '基金' },
  { value: 'gold', label: '黄金' },
  { value: 'crypto', label: '加密货币' },
  { value: 'forex', label: '外汇' },
]

const MARKETS: { value: AssetMarket; label: string; currency: string }[] = [
  { value: 'cn', label: 'A股', currency: 'CNY' },
  { value: 'hk', label: '港股', currency: 'HKD' },
  { value: 'us', label: '美股', currency: 'USD' },
]

const f = reactive({
  accountId: props.initial?.accountId ?? props.investmentAccounts[0]?.id ?? null,
  assetKind: (props.initial?.assetKind ?? 'stock') as AssetKind,
  market: (props.initial?.market || 'cn') as AssetMarket,
  symbol: props.initial?.symbol ?? '',
  name: props.initial?.name ?? '',
  quantity: props.initial ? String(qtyToNumber(props.initial.quantity)) : '',
  avgCost: props.initial ? String(fenToYuan(props.initial.avgCost)) : '',
  currencyCode: props.initial?.currencyCode ?? 'CNY',
  currentPrice: props.initial ? String(fenToYuan(props.initial.currentPrice)) : '',
})
const error = ref('')
const saving = ref(false)

const isGold = computed(() => f.assetKind === 'gold')
const isStock = computed(() => f.assetKind === 'stock')

// Stocks carry a market; gold needs neither symbol nor a manual name.
watch(
  () => f.market,
  (m) => {
    if (!isStock.value) return
    const hit = MARKETS.find((x) => x.value === m)
    if (hit) f.currencyCode = hit.currency
  },
)

async function submit() {
  error.value = ''
  if (!f.accountId) {
    error.value = '请先创建一个投资账户'
    return
  }
  const name = isGold.value ? f.name.trim() || '黄金' : f.name.trim()
  if (!name) {
    error.value = '请输入名称'
    return
  }
  const payload = {
    accountId: f.accountId,
    assetKind: f.assetKind,
    market: isStock.value ? f.market : '',
    symbol: isGold.value ? '' : f.symbol,
    name,
    quantity: qtyToScaled(f.quantity),
    avgCost: yuanToFen(f.avgCost),
    currencyCode: f.currencyCode,
    currentPrice: yuanToFen(f.currentPrice),
  }
  saving.value = true
  try {
    if (props.initial?.id) await api.updateHolding(props.initial.id, payload)
    else await api.createHolding(payload)
    emit('done')
  } catch (e: unknown) {
    error.value =
      (e as { response?: { data?: { error?: string } } }).response?.data?.error || '保存失败'
  } finally {
    saving.value = false
  }
}

async function remove() {
  if (!props.initial?.id) return
  if (!confirm('确定删除该持仓？')) return
  await api.deleteHolding(props.initial.id)
  emit('done')
}
</script>

<template>
  <form @submit.prevent="submit">
    <div class="field">
      <label>所属投资账户</label>
      <select v-model.number="f.accountId" class="select">
        <option v-for="a in investmentAccounts" :key="a.id" :value="a.id">{{ a.name }}</option>
      </select>
    </div>

    <div class="row" style="gap: 10px">
      <div class="field" style="flex: 1">
        <label>类型</label>
        <select v-model="f.assetKind" class="select">
          <option v-for="k in KINDS" :key="k.value" :value="k.value">{{ k.label }}</option>
        </select>
      </div>
      <div class="field" style="flex: 1" v-if="isStock">
        <label>市场</label>
        <select v-model="f.market" class="select">
          <option v-for="m in MARKETS" :key="m.value" :value="m.value">{{ m.label }}</option>
        </select>
      </div>
      <div class="field" style="flex: 1">
        <label>币种</label>
        <select v-model="f.currencyCode" class="select">
          <option v-for="c in data.currencies" :key="c.code" :value="c.code">{{ c.code }}</option>
        </select>
      </div>
    </div>

    <div class="row" style="gap: 10px" v-if="!isGold">
      <div class="field" style="flex: 1">
        <label>代码</label>
        <input v-model="f.symbol" class="input" :placeholder="isStock ? '如 600519' : '如 BTC'" />
      </div>
      <div class="field" style="flex: 2">
        <label>名称</label>
        <input v-model="f.name" class="input" placeholder="如 贵州茅台" />
      </div>
    </div>

    <div class="row" style="gap: 10px">
      <div class="field" style="flex: 1">
        <label>{{ isGold ? '克数' : '数量' }}</label>
        <input v-model="f.quantity" class="input" type="number" step="0.0001" />
      </div>
      <div class="field" style="flex: 1">
        <label>成本价</label>
        <input v-model="f.avgCost" class="input" type="number" step="0.0001" />
      </div>
      <div class="field" style="flex: 1">
        <label>现价</label>
        <input v-model="f.currentPrice" class="input" type="number" step="0.0001" />
      </div>
    </div>

    <p v-if="error" class="error-text">{{ error }}</p>

    <div class="row" style="gap: 10px">
      <button v-if="initial" type="button" class="btn danger" @click="remove">删除</button>
      <button type="button" class="btn subtle" @click="emit('cancel')">取消</button>
      <button type="submit" class="btn" style="flex: 1" :disabled="saving">保存</button>
    </div>
  </form>
</template>
