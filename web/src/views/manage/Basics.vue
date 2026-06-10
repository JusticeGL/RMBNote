<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useDataStore } from '../../stores/data'
import { api } from '../../api/resources'
import type { CategoryKind } from '../../types'

const data = useDataStore()
const tab = ref<'members' | 'expense' | 'income' | 'tags'>('members')
const newName = ref('')

onMounted(() => data.loadAll())

async function add() {
  const name = newName.value.trim()
  if (!name) return
  if (tab.value === 'members') {
    await api.createMember({ name })
    await data.refreshMembers()
  } else if (tab.value === 'tags') {
    await api.createTag(name)
    await data.refreshTags()
  } else {
    await api.createCategory({ name, kind: tab.value as CategoryKind })
    await data.refreshCategories()
  }
  newName.value = ''
}

async function renameMember(id: number, current: string) {
  const name = prompt('重命名成员', current)
  if (name && name.trim()) {
    await api.updateMember(id, { name: name.trim() })
    await data.refreshMembers()
  }
}

async function renameCategory(id: number, current: string, kind: CategoryKind) {
  const name = prompt('重命名分类', current)
  if (name && name.trim()) {
    await api.updateCategory(id, { name: name.trim(), kind })
    await data.refreshCategories()
  }
}

async function delMember(id: number) {
  if (!confirm('删除该成员？')) return
  try {
    await api.deleteMember(id)
    await data.refreshMembers()
  } catch (e: unknown) {
    alert((e as { response?: { data?: { error?: string } } }).response?.data?.error || '删除失败')
  }
}

async function delCategory(id: number) {
  if (!confirm('删除该分类？')) return
  try {
    await api.deleteCategory(id)
    await data.refreshCategories()
  } catch (e: unknown) {
    alert((e as { response?: { data?: { error?: string } } }).response?.data?.error || '删除失败')
  }
}

async function delTag(id: number) {
  if (!confirm('删除该标签？')) return
  await api.deleteTag(id)
  await data.refreshTags()
}
</script>

<template>
  <div class="container">
    <div class="row" style="gap: 8px">
      <router-link to="/settings" class="icon-btn">‹ 返回</router-link>
      <h1 class="page-title" style="margin: 8px 0">基础数据</h1>
    </div>

    <div class="segment" style="margin-bottom: 14px">
      <button :class="{ active: tab === 'members' }" @click="tab = 'members'">成员</button>
      <button :class="{ active: tab === 'expense' }" @click="tab = 'expense'">支出分类</button>
      <button :class="{ active: tab === 'income' }" @click="tab = 'income'">收入分类</button>
      <button :class="{ active: tab === 'tags' }" @click="tab = 'tags'">标签</button>
    </div>

    <div class="card">
      <div class="row" style="gap: 8px">
        <input v-model="newName" class="input" placeholder="新增名称" @keyup.enter="add" />
        <button class="btn" @click="add">添加</button>
      </div>
    </div>

    <div class="list" v-if="tab === 'members'">
      <div v-for="m in data.members" :key="m.id" class="list-item">
        <span style="flex: 1" @click="renameMember(m.id, m.name)">{{ m.name }}</span>
        <button class="icon-btn" @click="delMember(m.id)">删除</button>
      </div>
      <div v-if="!data.members.length" class="empty">还没有成员</div>
    </div>

    <div class="list" v-else-if="tab === 'tags'">
      <div v-for="t in data.tags" :key="t.id" class="list-item">
        <span style="flex: 1">{{ t.name }}</span>
        <button class="icon-btn" @click="delTag(t.id)">删除</button>
      </div>
      <div v-if="!data.tags.length" class="empty">还没有标签</div>
    </div>

    <div class="list" v-else>
      <div
        v-for="c in tab === 'expense' ? data.expenseCategories : data.incomeCategories"
        :key="c.id"
        class="list-item"
      >
        <span style="flex: 1" @click="renameCategory(c.id, c.name, c.kind)">{{ c.name }}</span>
        <button class="icon-btn" @click="delCategory(c.id)">删除</button>
      </div>
    </div>
  </div>
</template>
