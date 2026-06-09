<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { useAuthStore } from '../stores/auth'

const auth = useAuthStore()
const router = useRouter()

const pin = ref('')
const isSetup = ref(false)
const loading = ref(false)
const error = ref('')

onMounted(async () => {
  try {
    isSetup.value = !(await auth.status())
  } catch {
    error.value = '无法连接服务器'
  }
})

async function submit() {
  error.value = ''
  if (!/^\d{4,6}$/.test(pin.value)) {
    error.value = '请输入 4-6 位数字 PIN'
    return
  }
  loading.value = true
  try {
    if (isSetup.value) {
      await auth.setup(pin.value)
    } else {
      await auth.login(pin.value)
    }
    router.push('/')
  } catch (e: unknown) {
    const resp = (e as { response?: { data?: { error?: string } } }).response
    error.value = resp?.data?.error || '验证失败'
  } finally {
    loading.value = false
  }
}
</script>

<template>
  <div class="login">
    <div class="card">
      <h1>MoneyNote</h1>
      <p class="sub">{{ isSetup ? '首次使用，请设置数字 PIN' : '请输入 PIN 解锁' }}</p>
      <input
        v-model="pin"
        class="pin"
        type="password"
        inputmode="numeric"
        maxlength="6"
        placeholder="••••"
        @keyup.enter="submit"
      />
      <p v-if="error" class="error">{{ error }}</p>
      <button class="btn" :disabled="loading" @click="submit">
        {{ isSetup ? '设置并进入' : '解锁' }}
      </button>
    </div>
  </div>
</template>

<style scoped>
.login {
  display: flex;
  align-items: center;
  justify-content: center;
  min-height: 100vh;
}
.card {
  width: 320px;
  padding: 32px;
  background: #fff;
  border-radius: 16px;
  box-shadow: 0 8px 30px rgba(0, 0, 0, 0.08);
  text-align: center;
}
h1 {
  margin: 0 0 4px;
  font-size: 26px;
  color: var(--brand);
}
.sub {
  color: var(--muted);
  margin-bottom: 24px;
  font-size: 14px;
}
.pin {
  width: 100%;
  font-size: 24px;
  text-align: center;
  letter-spacing: 8px;
  padding: 12px;
  border: 1px solid #ddd;
  border-radius: 8px;
  margin-bottom: 12px;
}
.error {
  color: #d03050;
  font-size: 13px;
  margin: 0 0 12px;
}
.btn {
  width: 100%;
  padding: 12px;
  font-size: 16px;
  color: #fff;
  background: var(--brand);
  border: none;
  border-radius: 8px;
  cursor: pointer;
}
.btn:disabled {
  opacity: 0.6;
  cursor: not-allowed;
}
</style>
