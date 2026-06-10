<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { useDataStore } from '../stores/data'
import { api } from '../api/resources'
import { fmtMoney } from '../utils/money'
import Modal from '../components/Modal.vue'
import TransactionForm from '../components/TransactionForm.vue'
import type { Transaction, TxnType } from '../types'

const data = useDataStore()

const items = ref<Transaction[]>([])
const total = ref(0)
const page = ref(1)
const limit = 30
const loading = ref(false)

const fType = ref<'' | TxnType>('')
const fAccount = ref<number | ''>('')
const fMember = ref<number | ''>('')
const fFrom = ref('')
const fTo = ref('')

const editing = ref<Transaction | null>(null)
const showEdit = ref(false)

function params(p: number) {
  return {
    page: p,
    limit,
    type: fType.value || undefined,
    accountId: fAccount.value || undefined,
    memberId: fMember.value || undefined,
    from: fFrom.value || undefined,
    to: fTo.value || undefined,
  }
}

async function load(reset = true) {
  loading.value = true
  try {
    if (reset) page.value = 1
    const res = await api.transactions(params(page.value))
    items.value = reset ? res.items : [...items.value, ...res.items]
    total.value = res.meta.total
  } finally {
    loading.value = false
  }
}

async function loadMore() {
  page.value++
  await load(false)
}

const hasMore = computed(() => items.value.length < total.value)

// Group transactions by date for display.
const grouped = computed(() => {
  const map = new Map<string, Transaction[]>()
  for (const t of items.value) {
    if (!map.has(t.date)) map.set(t.date, [])
    map.get(t.date)!.push(t)
  }
  return Array.from(map.entries()).map(([date, txns]) => ({
    date,
    txns,
    net: txns.reduce(
      (s, t) => s + (t.type === 'income' ? t.amountBase : t.type === 'expense' ? -t.amountBase : 0),
      0,
    ),
  }))
})

function sign(t: Transaction): string {
  return t.type === 'income' ? '+' : t.type === 'expense' ? '-' : ''
}

function amtClass(t: Transaction): string {
  return t.type === 'income' ? 'amt-income' : t.type === 'expense' ? 'amt-expense' : 'amt-transfer'
}

function label(t: Transaction): string {
  if (t.type === 'transfer') {
    return `${data.accountName(t.accountId)} → ${data.accountName(t.toAccountId)}`
  }
  return data.categoryName(t.categoryId)
}

function openEdit(t: Transaction) {
  editing.value = t
  showEdit.value = true
}

function onEdited() {
  showEdit.value = false
  editing.value = null
  load()
}

async function remove() {
  if (!editing.value) return
  if (!confirm('确定删除这笔交易？')) return
  await api.deleteTransaction(editing.value.id)
  await data.refreshAccounts()
  onEdited()
}

watch([fType, fAccount, fMember, fFrom, fTo], () => load())
onMounted(() => load())
</script>

<template>
  <div class="container">
    <h1 class="page-title">流水</h1>

    <div class="card filters">
      <div class="segment" style="margin-bottom: 10px">
        <button :class="{ active: fType === '' }" @click="fType = ''">全部</button>
        <button :class="{ active: fType === 'expense' }" @click="fType = 'expense'">支出</button>
        <button :class="{ active: fType === 'income' }" @click="fType = 'income'">收入</button>
        <button :class="{ active: fType === 'transfer' }" @click="fType = 'transfer'">转账</button>
      </div>
      <div class="row" style="gap: 8px; flex-wrap: wrap">
        <select v-model="fAccount" class="select" style="flex: 1; min-width: 120px">
          <option value="">全部账户</option>
          <option v-for="a in data.accounts" :key="a.id" :value="a.id">{{ a.name }}</option>
        </select>
        <input v-model="fFrom" type="date" class="input" style="flex: 1; min-width: 130px" />
        <input v-model="fTo" type="date" class="input" style="flex: 1; min-width: 130px" />
      </div>
      <div class="chips" style="margin-top: 10px" v-if="data.members.length">
        <span class="chip sm" :class="{ active: fMember === '' }" @click="fMember = ''">全部成员</span>
        <span
          v-for="m in data.members"
          :key="m.id"
          class="chip sm"
          :class="{ active: fMember === m.id }"
          @click="fMember = m.id"
        >
          {{ m.name }}
        </span>
      </div>
    </div>

    <div v-if="!items.length && !loading" class="empty">暂无交易，点中间 ＋ 记一笔</div>

    <div v-for="g in grouped" :key="g.date" style="margin-bottom: 10px">
      <div class="row between" style="padding: 4px 4px">
        <span class="muted" style="font-size: 13px">{{ g.date }}</span>
        <span class="muted mono" style="font-size: 12px">
          净 {{ fmtMoney(g.net) }}
        </span>
      </div>
      <div class="list">
        <div v-for="t in g.txns" :key="t.id" class="list-item" @click="openEdit(t)">
          <div style="flex: 1">
            <div class="title">{{ label(t) }}</div>
            <div class="sub">
              {{ data.accountName(t.accountId) }}
              <template v-if="t.memberId"> · {{ data.memberName(t.memberId) }}</template>
              <template v-if="t.note"> · {{ t.note }}</template>
            </div>
          </div>
          <div class="mono" :class="amtClass(t)" style="font-weight: 600">
            {{ sign(t) }}{{ fmtMoney(t.amount, t.currencyCode) }}
          </div>
        </div>
      </div>
    </div>

    <button v-if="hasMore" class="btn subtle block" :disabled="loading" @click="loadMore">
      {{ loading ? '加载中…' : '加载更多' }}
    </button>

    <Modal v-if="showEdit" title="编辑交易" @close="showEdit = false">
      <TransactionForm :initial="editing" @done="onEdited" @cancel="showEdit = false" />
      <button class="btn danger block" style="margin-top: 10px" @click="remove">删除这笔</button>
    </Modal>
  </div>
</template>

<style scoped>
.filters {
  position: sticky;
  top: 0;
  z-index: 5;
}
</style>
