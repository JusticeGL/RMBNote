<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useDataStore } from '../stores/data'
import { useAuthStore } from '../stores/auth'
import { api } from '../api/resources'
import { fenToYuan, yuanToFen, todayStr } from '../utils/money'
import type { Transaction, TxnType } from '../types'

const props = defineProps<{ initial?: Transaction | null }>()
const emit = defineEmits<{ done: [Transaction]; cancel: [] }>()

const data = useDataStore()
const auth = useAuthStore()

const type = ref<TxnType>('expense')
const amount = ref('')
const accountId = ref<number | null>(null)
const toAccountId = ref<number | null>(null)
const toAmount = ref('')
const categoryId = ref<number | null>(null)
const memberId = ref<number | null>(null)
const date = ref(todayStr())
const payee = ref('')
const note = ref('')
const tagIds = ref<number[]>([])
const newTag = ref('')
const error = ref('')
const saving = ref(false)

const isEdit = computed(() => !!props.initial?.id)

const categories = computed(() =>
  type.value === 'income' ? data.incomeCategories : data.expenseCategories,
)

function reset() {
  const i = props.initial
  if (i) {
    type.value = i.type
    amount.value = String(fenToYuan(i.amount))
    accountId.value = i.accountId
    toAccountId.value = i.toAccountId ?? null
    toAmount.value = i.toAmount ? String(fenToYuan(i.toAmount)) : ''
    categoryId.value = i.categoryId ?? null
    memberId.value = i.memberId ?? null
    date.value = i.date
    payee.value = i.payee ?? ''
    note.value = i.note ?? ''
    tagIds.value = i.tags.map((t) => t.id)
  } else {
    type.value = 'expense'
    amount.value = ''
    accountId.value = data.accounts[0]?.id ?? null
    toAccountId.value = null
    toAmount.value = ''
    categoryId.value = null
    // Default attribution to the logged-in member (per-member PIN login).
    memberId.value = auth.currentMemberId
    date.value = todayStr()
    payee.value = ''
    note.value = ''
    tagIds.value = []
  }
}

watch(() => props.initial, reset, { immediate: true })
watch(
  () => data.accounts.length,
  () => {
    if (!accountId.value && !props.initial) accountId.value = data.accounts[0]?.id ?? null
  },
)

function toggleTag(id: number) {
  const i = tagIds.value.indexOf(id)
  if (i >= 0) tagIds.value.splice(i, 1)
  else tagIds.value.push(id)
}

async function addTag() {
  const name = newTag.value.trim()
  if (!name) return
  const t = await api.createTag(name)
  await data.refreshTags()
  if (!tagIds.value.includes(t.id)) tagIds.value.push(t.id)
  newTag.value = ''
}

async function submit() {
  error.value = ''
  const amt = yuanToFen(amount.value)
  if (amt <= 0) {
    error.value = '请输入有效金额'
    return
  }
  if (!accountId.value) {
    error.value = '请选择账户'
    return
  }
  if (type.value === 'transfer') {
    if (!toAccountId.value || toAccountId.value === accountId.value) {
      error.value = '请选择不同的转入账户'
      return
    }
  }
  const payload = {
    type: type.value,
    amount: amt,
    accountId: accountId.value,
    toAccountId: type.value === 'transfer' ? toAccountId.value : null,
    toAmount: type.value === 'transfer' ? yuanToFen(toAmount.value || amount.value) : 0,
    categoryId: type.value === 'transfer' ? null : categoryId.value,
    memberId: memberId.value,
    date: date.value,
    payee: payee.value,
    note: note.value,
    tagIds: tagIds.value,
  }
  saving.value = true
  try {
    const txn = props.initial?.id
      ? await api.updateTransaction(props.initial.id, payload)
      : await api.createTransaction(payload)
    await data.refreshAccounts()
    emit('done', txn)
    if (!isEdit.value) reset()
  } catch (e: unknown) {
    error.value = errMsg(e)
  } finally {
    saving.value = false
  }
}

function errMsg(e: unknown): string {
  return (
    (e as { response?: { data?: { error?: string } } }).response?.data?.error || '保存失败'
  )
}
</script>

<template>
  <form @submit.prevent="submit">
    <div class="segment" style="margin-bottom: 16px">
      <button type="button" :class="{ active: type === 'expense' }" @click="type = 'expense'">
        支出
      </button>
      <button type="button" :class="{ active: type === 'income' }" @click="type = 'income'">
        收入
      </button>
      <button type="button" :class="{ active: type === 'transfer' }" @click="type = 'transfer'">
        转账
      </button>
    </div>

    <div class="field">
      <label>金额（元）</label>
      <input
        v-model="amount"
        class="input"
        type="number"
        step="0.01"
        inputmode="decimal"
        placeholder="0.00"
        style="font-size: 26px; font-weight: 600"
      />
    </div>

    <div class="field">
      <label>{{ type === 'transfer' ? '转出账户' : '账户' }}</label>
      <select v-model.number="accountId" class="select">
        <option v-for="a in data.accounts" :key="a.id" :value="a.id">
          {{ a.name }}（{{ a.currencyCode }}）
        </option>
      </select>
    </div>

    <template v-if="type === 'transfer'">
      <div class="field">
        <label>转入账户</label>
        <select v-model.number="toAccountId" class="select">
          <option :value="null">请选择</option>
          <option v-for="a in data.accounts" :key="a.id" :value="a.id" :disabled="a.id === accountId">
            {{ a.name }}（{{ a.currencyCode }}）
          </option>
        </select>
      </div>
      <div class="field">
        <label>到账金额（元，跨币种时填写）</label>
        <input v-model="toAmount" class="input" type="number" step="0.01" placeholder="默认同转出金额" />
      </div>
    </template>

    <div class="field" v-else>
      <label>分类</label>
      <div class="chips">
        <span
          v-for="c in categories"
          :key="c.id"
          class="chip"
          :class="{ active: categoryId === c.id }"
          @click="categoryId = categoryId === c.id ? null : c.id"
        >
          {{ c.name }}
        </span>
        <span v-if="!categories.length" class="muted">请先在设置中添加分类</span>
      </div>
    </div>

    <div class="field" v-if="data.members.length">
      <label>成员</label>
      <div class="chips">
        <span
          v-for="m in data.members"
          :key="m.id"
          class="chip"
          :class="{ active: memberId === m.id }"
          @click="memberId = memberId === m.id ? null : m.id"
        >
          {{ m.name }}
        </span>
      </div>
    </div>

    <div class="field">
      <label>日期</label>
      <input v-model="date" class="input" type="date" />
    </div>

    <div class="field">
      <label>备注</label>
      <input v-model="note" class="input" placeholder="可选" />
    </div>

    <div class="field">
      <label>商家 / 收付方</label>
      <input v-model="payee" class="input" placeholder="可选" />
    </div>

    <div class="field">
      <label>标签</label>
      <div class="chips">
        <span
          v-for="t in data.tags"
          :key="t.id"
          class="chip sm"
          :class="{ active: tagIds.includes(t.id) }"
          @click="toggleTag(t.id)"
        >
          {{ t.name }}
        </span>
      </div>
      <div class="row" style="margin-top: 8px">
        <input v-model="newTag" class="input" placeholder="新标签" @keyup.enter.prevent="addTag" />
        <button type="button" class="btn subtle sm" @click="addTag">添加</button>
      </div>
    </div>

    <p v-if="error" class="error-text">{{ error }}</p>

    <div class="row" style="gap: 10px; margin-top: 6px">
      <button v-if="isEdit" type="button" class="btn subtle" @click="emit('cancel')">取消</button>
      <button type="submit" class="btn block" :disabled="saving">
        {{ saving ? '保存中…' : isEdit ? '保存修改' : '记一笔' }}
      </button>
    </div>
  </form>
</template>
