<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useDataStore } from '../stores/data'
import { api } from '../api/resources'
import { fmtMoney, fenToYuan, qtyToNumber } from '../utils/money'
import Modal from '../components/Modal.vue'
import AccountForm from '../components/AccountForm.vue'
import HoldingForm from '../components/HoldingForm.vue'
import type { Account, Holding, NetWorth } from '../types'

const data = useDataStore()

const nw = ref<NetWorth | null>(null)
const holdings = ref<Holding[]>([])

const showAccount = ref(false)
const editAccount = ref<Account | null>(null)
const showHolding = ref(false)
const editHolding = ref<Holding | null>(null)
const priceEdit = ref<Holding | null>(null)
const priceVal = ref('')

const TYPE_LABEL: Record<string, string> = {
  cash: '现金',
  bank: '储蓄卡',
  credit: '信用卡',
  ewallet: '电子钱包',
  investment: '投资',
  liability: '负债',
}

const investmentAccounts = computed(() =>
  data.accounts.filter((a) => a.type === 'investment').map((a) => ({
    id: a.id,
    name: a.name,
    currencyCode: a.currencyCode,
  })),
)

const holdingsTotalBase = computed(() =>
  holdings.value.reduce((s, h) => s + (h.marketValueBase || 0), 0),
)

// Per-account holdings market value (in base currency), keyed by account id.
const holdingsBaseByAccount = computed(() => {
  const m: Record<number, number> = {}
  for (const h of holdings.value) {
    m[h.accountId] = (m[h.accountId] || 0) + (h.marketValueBase || 0)
  }
  return m
})

const MARKET_LABEL: Record<string, string> = { cn: 'A股', hk: '港股', us: '美股' }
function marketLabel(h: Holding): string {
  return h.assetKind === 'stock' && h.market ? MARKET_LABEL[h.market] || '' : ''
}
function unitLabel(h: Holding): string {
  return h.assetKind === 'gold' ? '克' : '份'
}

async function loadNetWorth() {
  nw.value = (await api.overview()).netWorth
}
async function loadHoldings() {
  holdings.value = await api.holdings()
}

function openNewAccount() {
  editAccount.value = null
  showAccount.value = true
}
function openAccount(a: Account) {
  editAccount.value = a
  showAccount.value = true
}
async function accountDone() {
  showAccount.value = false
  await Promise.all([loadNetWorth()])
}

function openNewHolding() {
  editHolding.value = null
  showHolding.value = true
}
function openHolding(h: Holding) {
  editHolding.value = h
  showHolding.value = true
}
async function holdingDone() {
  showHolding.value = false
  await Promise.all([loadHoldings(), loadNetWorth()])
}

function openPrice(h: Holding) {
  priceEdit.value = h
  priceVal.value = String(fenToYuan(h.currentPrice))
}
async function savePrice() {
  if (!priceEdit.value) return
  await api.updateHoldingPrice(priceEdit.value.id, Math.round(parseFloat(priceVal.value) * 100))
  priceEdit.value = null
  await Promise.all([loadHoldings(), loadNetWorth()])
}

onMounted(async () => {
  await data.loadAll()
  await Promise.all([loadNetWorth(), loadHoldings()])
})
</script>

<template>
  <div class="container">
    <h1 class="page-title">资产</h1>

    <div class="card" v-if="nw">
      <div class="stat-label">净资产（折 {{ data.currencies.length ? 'CNY' : 'CNY' }}）</div>
      <div class="stat" style="font-size: 30px; color: var(--brand)">{{ fmtMoney(nw.netWorthBase) }}</div>
      <div class="row between" style="margin-top: 10px">
        <div>
          <div class="stat-label">总资产</div>
          <div class="mono">{{ fmtMoney(nw.totalAssetsBase) }}</div>
        </div>
        <div style="text-align: right">
          <div class="stat-label">总负债</div>
          <div class="mono">{{ fmtMoney(nw.totalLiabilitiesBase) }}</div>
        </div>
      </div>
    </div>

    <div class="row between section-title">
      <span>账户</span>
      <button class="btn sm" @click="openNewAccount">+ 新建</button>
    </div>
    <div class="list" v-if="data.accounts.length">
      <div v-for="a in data.accounts" :key="a.id" class="list-item" @click="openAccount(a)">
        <div style="flex: 1">
          <div class="title">{{ a.icon }} {{ a.name }}</div>
          <div class="sub">{{ TYPE_LABEL[a.type] }} · {{ a.currencyCode }}</div>
          <div v-if="a.type === 'investment'" class="sub">
            持仓市值 {{ fmtMoney(holdingsBaseByAccount[a.id] || 0) }} · 合计
            {{ fmtMoney((a.balanceBase || 0) + (holdingsBaseByAccount[a.id] || 0)) }}
          </div>
        </div>
        <div class="mono" :class="a.balance < 0 ? 'amt-expense' : ''" style="font-weight: 600">
          {{ fmtMoney(a.balance, a.currencyCode) }}
        </div>
      </div>
    </div>
    <div v-else class="empty">还没有账户，点「新建」添加</div>

    <div class="row between section-title">
      <span>投资持仓 · 市值 {{ fmtMoney(holdingsTotalBase) }}</span>
      <button class="btn sm" @click="openNewHolding">+ 持仓</button>
    </div>
    <div class="list" v-if="holdings.length">
      <div v-for="h in holdings" :key="h.id" class="list-item">
        <div style="flex: 1" @click="openHolding(h)">
          <div class="title">
            <span v-if="marketLabel(h)" class="chip sm" style="margin-right: 4px">{{ marketLabel(h) }}</span>
            {{ h.name }} <span class="muted" style="font-size: 12px">{{ h.symbol }}</span>
          </div>
          <div class="sub">
            {{ qtyToNumber(h.quantity) }} {{ unitLabel(h) }} · 现价 {{ fmtMoney(h.currentPrice, h.currencyCode) }}
            <span :class="(h.profitLoss || 0) >= 0 ? 'amt-income' : 'amt-expense'">
              · 盈亏 {{ fmtMoney(h.profitLoss || 0, h.currencyCode) }}
            </span>
          </div>
        </div>
        <div style="text-align: right">
          <div class="mono" style="font-weight: 600">{{ fmtMoney(h.marketValue || 0, h.currencyCode) }}</div>
          <button class="btn subtle sm" style="margin-top: 4px" @click="openPrice(h)">改价</button>
        </div>
      </div>
    </div>
    <div v-else class="empty">暂无持仓。先建一个「投资」类型账户，再添加持仓</div>

    <Modal v-if="showAccount" :title="editAccount ? '编辑账户' : '新建账户'" @close="showAccount = false">
      <AccountForm :initial="editAccount" @done="accountDone" @cancel="showAccount = false" />
    </Modal>

    <Modal v-if="showHolding" :title="editHolding ? '编辑持仓' : '新建持仓'" @close="showHolding = false">
      <HoldingForm
        :initial="editHolding"
        :investment-accounts="investmentAccounts"
        @done="holdingDone"
        @cancel="showHolding = false"
      />
    </Modal>

    <Modal v-if="priceEdit" title="更新现价" @close="priceEdit = null">
      <div class="field">
        <label>{{ priceEdit.name }} 现价（{{ priceEdit.currencyCode }}）</label>
        <input v-model="priceVal" class="input" type="number" step="0.0001" />
      </div>
      <button class="btn block" @click="savePrice">保存</button>
    </Modal>
  </div>
</template>
