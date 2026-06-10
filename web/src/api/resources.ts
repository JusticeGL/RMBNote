import client from './client'
import type {
  Account,
  Budget,
  Category,
  CategorySlice,
  Currency,
  Holding,
  Member,
  MonthFlow,
  NetSnapshot,
  Overview,
  RateView,
  Recurring,
  RecurringTemplate,
  Tag,
  Transaction,
  TxnType,
} from '../types'

// unwrap returns the `data` field of the standard response envelope.
async function get<T>(url: string, params?: Record<string, unknown>): Promise<T> {
  const { data } = await client.get(url, { params })
  return data.data as T
}
async function post<T>(url: string, body?: unknown): Promise<T> {
  const { data } = await client.post(url, body)
  return data.data as T
}
async function put<T>(url: string, body?: unknown): Promise<T> {
  const { data } = await client.put(url, body)
  return data.data as T
}
async function del<T>(url: string): Promise<T> {
  const { data } = await client.delete(url)
  return data.data as T
}

export const api = {
  // Members
  members: () => get<Member[]>('/members'),
  createMember: (m: Partial<Member>) => post<Member>('/members', m),
  updateMember: (id: number, m: Partial<Member>) => put<Member>(`/members/${id}`, m),
  deleteMember: (id: number) => del(`/members/${id}`),

  // Accounts
  accounts: (archived = false) => get<Account[]>('/accounts', archived ? { archived: 1 } : undefined),
  createAccount: (a: Partial<Account>) => post<Account>('/accounts', a),
  updateAccount: (id: number, a: Partial<Account>) => put<Account>(`/accounts/${id}`, a),
  deleteAccount: (id: number) => del(`/accounts/${id}`),

  // Categories
  categories: (kind?: string) => get<Category[]>('/categories', kind ? { kind } : undefined),
  createCategory: (c: Partial<Category>) => post<Category>('/categories', c),
  updateCategory: (id: number, c: Partial<Category>) => put<Category>(`/categories/${id}`, c),
  deleteCategory: (id: number) => del(`/categories/${id}`),

  // Tags
  tags: () => get<Tag[]>('/tags'),
  createTag: (name: string) => post<Tag>('/tags', { name }),
  deleteTag: (id: number) => del(`/tags/${id}`),

  // Transactions
  transactions: (params: Record<string, unknown>) =>
    client.get('/transactions', { params }).then((r) => ({
      items: r.data.data as Transaction[],
      meta: r.data.meta as { total: number; page: number; limit: number },
    })),
  createTransaction: (t: unknown) => post<Transaction>('/transactions', t),
  updateTransaction: (id: number, t: unknown) => put<Transaction>(`/transactions/${id}`, t),
  deleteTransaction: (id: number) => del(`/transactions/${id}`),

  // Currencies & rates
  currencies: () => get<Currency[]>('/currencies'),
  upsertCurrency: (c: Partial<Currency>) => post<Currency>('/currencies', c),
  rates: () => get<{ base: string; scale: number; rates: RateView[] }>('/rates'),
  setRate: (currencyCode: string, rate: number, date?: string) =>
    put('/rates', { currencyCode, rate, date }),
  refreshRates: () => post<RateView[]>('/rates/refresh'),

  // Holdings
  holdings: (accountId?: number) =>
    get<Holding[]>('/holdings', accountId ? { accountId } : undefined),
  createHolding: (h: Partial<Holding>) => post<Holding>('/holdings', h),
  updateHolding: (id: number, h: Partial<Holding>) => put<Holding>(`/holdings/${id}`, h),
  updateHoldingPrice: (id: number, currentPrice: number) =>
    put<Holding>(`/holdings/${id}/price`, { currentPrice }),
  deleteHolding: (id: number) => del(`/holdings/${id}`),

  // Reports
  overview: () => get<Overview>('/reports/overview'),
  trend: (months = 6) => get<MonthFlow[]>('/reports/trend', { months }),
  categoryBreakdown: (kind: TxnType = 'expense', from?: string, to?: string) =>
    get<CategorySlice[]>('/reports/category', { kind, from, to }),
  networthSeries: (from?: string, to?: string) =>
    get<NetSnapshot[]>('/reports/networth', { from, to }),

  // Budgets
  budgets: (period?: string) => get<Budget[]>('/budgets', period ? { period } : undefined),
  setBudget: (period: string, categoryId: number | null, amount: number) =>
    put('/budgets', { period, categoryId, amount }),
  deleteBudget: (id: number) => del(`/budgets/${id}`),

  // Recurring
  recurrings: () => get<Recurring[]>('/recurrings'),
  createRecurring: (r: unknown) => post<Recurring>('/recurrings', r),
  updateRecurring: (id: number, r: unknown) => put<Recurring>(`/recurrings/${id}`, r),
  deleteRecurring: (id: number) => del(`/recurrings/${id}`),

  // Misc
  changePin: (oldPin: string, newPin: string) =>
    post('/auth/pin', { oldPin, newPin }),
}

export type { RecurringTemplate }
