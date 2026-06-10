<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { useDataStore } from '../../stores/data'
import { api } from '../../api/resources'
import { fmtMoney, yuanToFen } from '../../utils/money'
import Modal from '../../components/Modal.vue'
import type { Recurring, RecurringFreq, TxnType } from '../../types'

const data = useDataStore()
const list = ref<Recurring[]>([])
const showForm = ref(false)
const msg = ref('')

const WEEKDAYS = ['周日', '周一', '周二', '周三', '周四', '周五', '周六']

const f = reactive({
  name: '',
  freq: 'monthly' as RecurringFreq,
  dayOfMonth: 1,
  weekday: 1,
  enabled: true,
  type: 'expense' as TxnType,
  amount: '',
  accountId: null as number | null,
  categoryId: null as number | null,
  memberId: null as number | null,
  note: '',
})

const categories = computed(() =>
  f.type === 'income' ? data.incomeCategories : data.expenseCategories,
)

async function load() {
  await data.loadAll()
  list.value = await api.recurrings()
}

function openForm() {
  f.name = ''
  f.freq = 'monthly'
  f.dayOfMonth = 1
  f.weekday = 1
  f.enabled = true
  f.type = 'expense'
  f.amount = ''
  f.accountId = data.accounts[0]?.id ?? null
  f.categoryId = null
  f.memberId = null
  f.note = ''
  showForm.value = true
}

async function save() {
  if (!f.name.trim() || !f.accountId || yuanToFen(f.amount) <= 0) {
    msg.value = '请填写名称、账户与金额'
    return
  }
  await api.createRecurring({
    name: f.name.trim(),
    freq: f.freq,
    dayOfMonth: f.dayOfMonth,
    weekday: f.weekday,
    enabled: f.enabled,
    template: {
      type: f.type,
      amount: yuanToFen(f.amount),
      accountId: f.accountId,
      categoryId: f.type === 'transfer' ? null : f.categoryId,
      memberId: f.memberId,
      note: f.note,
    },
  })
  showForm.value = false
  await load()
}

function freqText(r: Recurring): string {
  if (r.freq === 'monthly') return `每月 ${r.dayOfMonth} 日`
  if (r.freq === 'weekly') return `每${WEEKDAYS[r.weekday]}`
  return '每天'
}

async function remove(r: Recurring) {
  if (!confirm('删除该周期规则？')) return
  await api.deleteRecurring(r.id)
  await load()
}

onMounted(load)
</script>

<template>
  <div class="container">
    <div class="row" style="gap: 8px">
      <router-link to="/settings" class="icon-btn">‹ 返回</router-link>
      <h1 class="page-title" style="margin: 8px 0">周期记账</h1>
    </div>

    <button class="btn block" @click="openForm">+ 新建周期规则</button>
    <p v-if="msg" class="muted" style="font-size: 13px; text-align: center">{{ msg }}</p>

    <div class="list" style="margin-top: 12px" v-if="list.length">
      <div v-for="r in list" :key="r.id" class="list-item">
        <div style="flex: 1">
          <div class="title">{{ r.name }} <span v-if="!r.enabled" class="muted">（停用）</span></div>
          <div class="sub">
            {{ freqText(r) }} · 下次 {{ r.nextRun }} ·
            {{ r.template.type === 'income' ? '收入' : '支出' }}
            {{ fmtMoney(r.template.amount) }}
          </div>
        </div>
        <button class="icon-btn" @click="remove(r)">删除</button>
      </div>
    </div>
    <div v-else class="empty">还没有周期规则</div>

    <Modal v-if="showForm" title="新建周期规则" @close="showForm = false">
      <div class="field">
        <label>名称</label>
        <input v-model="f.name" class="input" placeholder="如 房租 / 工资" />
      </div>
      <div class="segment" style="margin-bottom: 12px">
        <button :class="{ active: f.type === 'expense' }" @click="f.type = 'expense'">支出</button>
        <button :class="{ active: f.type === 'income' }" @click="f.type = 'income'">收入</button>
      </div>
      <div class="field">
        <label>金额（元）</label>
        <input v-model="f.amount" class="input" type="number" step="0.01" />
      </div>
      <div class="field">
        <label>账户</label>
        <select v-model.number="f.accountId" class="select">
          <option v-for="a in data.accounts" :key="a.id" :value="a.id">{{ a.name }}</option>
        </select>
      </div>
      <div class="field">
        <label>分类</label>
        <select v-model.number="f.categoryId" class="select">
          <option :value="null">无</option>
          <option v-for="c in categories" :key="c.id" :value="c.id">{{ c.name }}</option>
        </select>
      </div>
      <div class="field">
        <label>频率</label>
        <select v-model="f.freq" class="select">
          <option value="monthly">每月</option>
          <option value="weekly">每周</option>
          <option value="daily">每天</option>
        </select>
      </div>
      <div class="field" v-if="f.freq === 'monthly'">
        <label>每月几号（1-28）</label>
        <input v-model.number="f.dayOfMonth" class="input" type="number" min="1" max="28" />
      </div>
      <div class="field" v-if="f.freq === 'weekly'">
        <label>星期几</label>
        <select v-model.number="f.weekday" class="select">
          <option v-for="(w, i) in WEEKDAYS" :key="i" :value="i">{{ w }}</option>
        </select>
      </div>
      <label class="row" style="gap: 8px; margin-bottom: 12px">
        <input type="checkbox" v-model="f.enabled" /> 启用
      </label>
      <button class="btn block" @click="save">保存</button>
    </Modal>
  </div>
</template>
