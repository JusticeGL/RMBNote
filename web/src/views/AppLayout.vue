<script setup lang="ts">
import { onMounted } from 'vue'
import { useDataStore } from '../stores/data'
import { useAuthStore } from '../stores/auth'
import client from '../api/client'

const data = useDataStore()
const auth = useAuthStore()

onMounted(async () => {
  // Preload reference data once for the whole authenticated app.
  data.loadAll().catch(() => {})
  // Sync the logged-in member from the token so attribution survives reloads.
  try {
    const { data: resp } = await client.get('/auth/me')
    auth.setMember(resp.data.member ?? null)
  } catch {
    /* ignore */
  }
})
</script>

<template>
  <div>
    <router-view />

    <nav class="tabbar">
      <router-link to="/" exact-active-class="router-link-active">
        <span class="ic">📊</span>
        <span>概览</span>
      </router-link>
      <router-link to="/transactions">
        <span class="ic">📋</span>
        <span>流水</span>
      </router-link>
      <router-link to="/add" class="fab">
        <span class="ball">＋</span>
      </router-link>
      <router-link to="/assets">
        <span class="ic">💰</span>
        <span>资产</span>
      </router-link>
      <router-link to="/settings">
        <span class="ic">⚙️</span>
        <span>设置</span>
      </router-link>
    </nav>
  </div>
</template>
