<script setup lang="ts">
import { useRouter } from 'vue-router'
import { useAuthStore } from '../stores/auth'

const auth = useAuthStore()
const router = useRouter()

function lock() {
  auth.logout()
  router.push('/login')
}
</script>

<template>
  <div class="page">
    <header class="bar">
      <h2>MoneyNote 家庭账本</h2>
      <button class="lock" @click="lock">锁定</button>
    </header>
    <main class="content">
      <p class="ok">骨架已就绪 ✅</p>
      <p class="muted">下一步 (M2)：账户管理、记一笔（收入/支出/转账）、分类与成员。</p>
    </main>
  </div>
</template>

<style scoped>
.page {
  max-width: 960px;
  margin: 0 auto;
  padding: 16px;
}
.bar {
  display: flex;
  justify-content: space-between;
  align-items: center;
  border-bottom: 1px solid #eee;
  padding-bottom: 12px;
}
h2 {
  font-size: 18px;
  margin: 0;
}
.lock {
  padding: 6px 14px;
  border: 1px solid #ddd;
  background: #fff;
  border-radius: 6px;
  cursor: pointer;
}
.content {
  padding: 24px 0;
}
.ok {
  font-size: 16px;
  color: var(--brand);
}
.muted {
  color: var(--muted);
}
</style>
