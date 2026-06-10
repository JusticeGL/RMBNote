<script setup lang="ts">
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import client from '../api/client'
import { api } from '../api/resources'
import { useAuthStore } from '../stores/auth'
import { useDataStore } from '../stores/data'

const router = useRouter()
const auth = useAuthStore()
const data = useDataStore()

const oldPin = ref('')
const newPin = ref('')
const pinMsg = ref('')
const importMsg = ref('')
const rateMsg = ref('')
const busy = ref(false)
const fileInput = ref<HTMLInputElement | null>(null)

async function changePin() {
  pinMsg.value = ''
  if (!/^\d{4,6}$/.test(newPin.value)) {
    pinMsg.value = '新 PIN 必须是 4-6 位数字'
    return
  }
  try {
    await api.changePin(oldPin.value, newPin.value)
    pinMsg.value = '✓ PIN 已修改'
    oldPin.value = ''
    newPin.value = ''
  } catch (e: unknown) {
    pinMsg.value =
      (e as { response?: { data?: { error?: string } } }).response?.data?.error || '修改失败'
  }
}

async function exportCsv() {
  const resp = await client.get('/export/transactions.csv', { responseType: 'blob' })
  const url = URL.createObjectURL(resp.data as Blob)
  const a = document.createElement('a')
  a.href = url
  a.download = 'transactions.csv'
  a.click()
  URL.revokeObjectURL(url)
}

function pickFile() {
  fileInput.value?.click()
}

async function onFile(e: Event) {
  const input = e.target as HTMLInputElement
  const file = input.files?.[0]
  if (!file) return
  importMsg.value = '导入中…'
  const fd = new FormData()
  fd.append('file', file)
  try {
    const { data: resp } = await client.post('/import/transactions', fd)
    const r = resp.data
    importMsg.value = `导入完成：成功 ${r.imported}，失败 ${r.failed}` +
      (r.errors?.length ? `（${r.errors.slice(0, 3).join('；')}）` : '')
    await data.refreshAccounts()
  } catch (err: unknown) {
    importMsg.value =
      (err as { response?: { data?: { error?: string } } }).response?.data?.error || '导入失败'
  } finally {
    input.value = ''
  }
}

async function refreshRates() {
  busy.value = true
  rateMsg.value = '获取中…'
  try {
    await api.refreshRates()
    rateMsg.value = '✓ 汇率已更新'
  } catch (e: unknown) {
    rateMsg.value =
      (e as { response?: { data?: { error?: string } } }).response?.data?.error || '获取失败（可手动设置）'
  } finally {
    busy.value = false
  }
}

function lock() {
  auth.logout()
  router.push('/login')
}
</script>

<template>
  <div class="container">
    <h1 class="page-title">设置</h1>

    <div class="card" v-if="auth.currentMemberName">
      <div class="row between">
        <span>当前登录成员</span>
        <span class="chip sm active">{{ auth.currentMemberName }}</span>
      </div>
      <div class="muted" style="font-size: 12px; margin-top: 6px">记账时默认归属此成员</div>
    </div>

    <div class="section-title">基础数据</div>
    <div class="list">
      <router-link to="/settings/basics" class="list-item">
        <span style="flex: 1" class="title">成员 / 分类 / 标签</span>
        <span class="muted">›</span>
      </router-link>
      <router-link to="/settings/rates" class="list-item">
        <span style="flex: 1" class="title">币种与汇率</span>
        <span class="muted">›</span>
      </router-link>
      <router-link to="/settings/budgets" class="list-item">
        <span style="flex: 1" class="title">预算</span>
        <span class="muted">›</span>
      </router-link>
      <router-link to="/settings/recurring" class="list-item">
        <span style="flex: 1" class="title">周期记账</span>
        <span class="muted">›</span>
      </router-link>
    </div>

    <div class="section-title">汇率</div>
    <div class="card">
      <button class="btn subtle block" :disabled="busy" @click="refreshRates">联网刷新汇率（frankfurter）</button>
      <p v-if="rateMsg" class="muted" style="margin: 8px 0 0; font-size: 13px">{{ rateMsg }}</p>
    </div>

    <div class="section-title">导入 / 导出</div>
    <div class="card">
      <div class="row" style="gap: 10px">
        <button class="btn subtle" style="flex: 1" @click="exportCsv">导出 CSV</button>
        <button class="btn subtle" style="flex: 1" @click="pickFile">导入 CSV</button>
        <input ref="fileInput" type="file" accept=".csv,text/csv" hidden @change="onFile" />
      </div>
      <p v-if="importMsg" class="muted" style="margin: 8px 0 0; font-size: 13px">{{ importMsg }}</p>
    </div>

    <div class="section-title">修改 PIN</div>
    <div class="card">
      <div class="field">
        <label>当前 PIN</label>
        <input v-model="oldPin" class="input" type="password" inputmode="numeric" maxlength="6" />
      </div>
      <div class="field">
        <label>新 PIN（4-6 位数字）</label>
        <input v-model="newPin" class="input" type="password" inputmode="numeric" maxlength="6" />
      </div>
      <p v-if="pinMsg" class="muted" style="font-size: 13px">{{ pinMsg }}</p>
      <button class="btn block" @click="changePin">保存新 PIN</button>
    </div>

    <button class="btn subtle block" style="margin-top: 8px" @click="lock">锁定 / 退出</button>
    <p class="muted" style="text-align: center; font-size: 12px; margin-top: 14px">
      MoneyNote · 家庭账本
    </p>
  </div>
</template>
