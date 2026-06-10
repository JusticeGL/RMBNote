<script setup lang="ts">
import { ref } from 'vue'
import TransactionForm from '../components/TransactionForm.vue'
import { fmtMoney } from '../utils/money'
import type { Transaction } from '../types'

const toast = ref('')
let timer: number | undefined

function onDone(t: Transaction) {
  const verb = t.type === 'income' ? '收入' : t.type === 'transfer' ? '转账' : '支出'
  toast.value = `已记录${verb} ${fmtMoney(t.amount, t.currencyCode)}`
  window.clearTimeout(timer)
  timer = window.setTimeout(() => (toast.value = ''), 2500)
}
</script>

<template>
  <div class="container">
    <h1 class="page-title">记一笔</h1>
    <transition name="fade">
      <div v-if="toast" class="toast">✓ {{ toast }}</div>
    </transition>
    <div class="card">
      <TransactionForm @done="onDone" />
    </div>
  </div>
</template>

<style scoped>
.toast {
  background: rgba(24, 160, 88, 0.12);
  color: var(--brand);
  padding: 10px 14px;
  border-radius: 8px;
  margin-bottom: 12px;
  font-size: 14px;
}
.fade-enter-active,
.fade-leave-active {
  transition: opacity 0.3s;
}
.fade-enter-from,
.fade-leave-to {
  opacity: 0;
}
</style>
