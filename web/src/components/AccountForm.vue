<script setup lang="ts">
import { reactive, ref } from 'vue'
import { useDataStore } from '../stores/data'
import { api } from '../api/resources'
import { fenToYuan, yuanToFen } from '../utils/money'
import type { Account, AccountType } from '../types'

const props = defineProps<{ initial?: Account | null }>()
const emit = defineEmits<{ done: []; cancel: [] }>()

const data = useDataStore()

const TYPES: { value: AccountType; label: string }[] = [
  { value: 'cash', label: '现金' },
  { value: 'bank', label: '储蓄卡' },
  { value: 'credit', label: '信用卡' },
  { value: 'ewallet', label: '电子钱包' },
  { value: 'investment', label: '投资' },
  { value: 'liability', label: '负债' },
]

const f = reactive({
  name: props.initial?.name ?? '',
  type: (props.initial?.type ?? 'cash') as AccountType,
  currencyCode: props.initial?.currencyCode ?? 'CNY',
  initialBalance: props.initial ? String(fenToYuan(props.initial.initialBalance)) : '0',
  icon: props.initial?.icon ?? '',
  inNetWorth: props.initial?.inNetWorth ?? true,
  archived: props.initial?.archived ?? false,
  sort: props.initial?.sort ?? 0,
})
const error = ref('')
const saving = ref(false)

async function submit() {
  error.value = ''
  if (!f.name.trim()) {
    error.value = '请输入账户名称'
    return
  }
  const payload = {
    name: f.name.trim(),
    type: f.type,
    currencyCode: f.currencyCode,
    initialBalance: yuanToFen(f.initialBalance),
    icon: f.icon,
    inNetWorth: f.inNetWorth,
    archived: f.archived,
    sort: f.sort,
  }
  saving.value = true
  try {
    if (props.initial?.id) await api.updateAccount(props.initial.id, payload)
    else await api.createAccount(payload)
    await data.refreshAccounts()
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
  if (!confirm('确定删除该账户？')) return
  try {
    await api.deleteAccount(props.initial.id)
    await data.refreshAccounts()
    emit('done')
  } catch (e: unknown) {
    error.value =
      (e as { response?: { data?: { error?: string } } }).response?.data?.error || '删除失败'
  }
}
</script>

<template>
  <form @submit.prevent="submit">
    <div class="field">
      <label>名称</label>
      <input v-model="f.name" class="input" placeholder="如 招商银行" />
    </div>
    <div class="field">
      <label>类型</label>
      <select v-model="f.type" class="select">
        <option v-for="t in TYPES" :key="t.value" :value="t.value">{{ t.label }}</option>
      </select>
    </div>
    <div class="field">
      <label>币种</label>
      <select v-model="f.currencyCode" class="select">
        <option v-for="c in data.currencies" :key="c.code" :value="c.code">
          {{ c.code }} {{ c.name }}
        </option>
      </select>
    </div>
    <div class="field">
      <label>初始余额（元）{{ f.type === 'credit' || f.type === 'liability' ? '，欠款填负数' : '' }}</label>
      <input v-model="f.initialBalance" class="input" type="number" step="0.01" />
    </div>
    <label class="row" style="gap: 8px; margin-bottom: 12px">
      <input type="checkbox" v-model="f.inNetWorth" /> 计入净资产
    </label>
    <label v-if="initial" class="row" style="gap: 8px; margin-bottom: 12px">
      <input type="checkbox" v-model="f.archived" /> 归档（隐藏）
    </label>

    <p v-if="error" class="error-text">{{ error }}</p>

    <div class="row" style="gap: 10px">
      <button v-if="initial" type="button" class="btn danger" @click="remove">删除</button>
      <button type="button" class="btn subtle" @click="emit('cancel')">取消</button>
      <button type="submit" class="btn" style="flex: 1" :disabled="saving">保存</button>
    </div>
  </form>
</template>
