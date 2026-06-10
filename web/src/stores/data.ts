import { defineStore } from 'pinia'
import { api } from '../api/resources'
import type { Account, Category, Currency, Member, Tag } from '../types'

// The data store caches reference entities used across pages and exposes
// id→name lookups for rendering transactions and reports.
export const useDataStore = defineStore('data', {
  state: () => ({
    accounts: [] as Account[],
    categories: [] as Category[],
    members: [] as Member[],
    tags: [] as Tag[],
    currencies: [] as Currency[],
    loaded: false,
  }),
  getters: {
    accountById:
      (s) =>
      (id?: number | null): Account | undefined =>
        id ? s.accounts.find((a) => a.id === id) : undefined,
    accountName() {
      return (id?: number | null) => this.accountById(id)?.name ?? '—'
    },
    categoryById:
      (s) =>
      (id?: number | null): Category | undefined =>
        id ? s.categories.find((c) => c.id === id) : undefined,
    categoryName() {
      return (id?: number | null) => (id ? this.categoryById(id)?.name ?? '未分类' : '未分类')
    },
    memberName:
      (s) =>
      (id?: number | null): string =>
        id ? s.members.find((m) => m.id === id)?.name ?? '' : '',
    expenseCategories: (s) => s.categories.filter((c) => c.kind === 'expense'),
    incomeCategories: (s) => s.categories.filter((c) => c.kind === 'income'),
    currencyByCode:
      (s) =>
      (code: string): Currency | undefined =>
        s.currencies.find((c) => c.code === code),
  },
  actions: {
    async loadAll(force = false) {
      if (this.loaded && !force) return
      const [accounts, categories, members, tags, currencies] = await Promise.all([
        api.accounts(),
        api.categories(),
        api.members(),
        api.tags(),
        api.currencies(),
      ])
      this.accounts = accounts
      this.categories = categories
      this.members = members
      this.tags = tags
      this.currencies = currencies
      this.loaded = true
    },
    async refreshAccounts() {
      this.accounts = await api.accounts()
    },
    async refreshCategories() {
      this.categories = await api.categories()
    },
    async refreshMembers() {
      this.members = await api.members()
    },
    async refreshTags() {
      this.tags = await api.tags()
    },
  },
})
