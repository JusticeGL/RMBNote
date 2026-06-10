// Shared API types. Monetary values are integer minor units (×100); rates and
// quantities are fixed-point scaled by 1e8 (see backend internal/model/scale.go).

export type TxnType = 'income' | 'expense' | 'transfer'
export type CategoryKind = 'income' | 'expense'
export type AccountType =
  | 'cash'
  | 'bank'
  | 'credit'
  | 'ewallet'
  | 'investment'
  | 'liability'
export type AssetKind = 'stock' | 'fund' | 'gold' | 'crypto' | 'forex'
export type AssetMarket = '' | 'cn' | 'hk' | 'us'
export type RecurringFreq = 'monthly' | 'weekly' | 'daily'

export interface Member {
  id: number
  name: string
  avatar?: string
  sort?: number
}

export interface Currency {
  code: string
  name: string
  symbol: string
  decimalDigits: number
}

export interface Account {
  id: number
  name: string
  type: AccountType
  currencyCode: string
  initialBalance: number
  balance: number
  balanceBase?: number
  icon?: string
  inNetWorth: boolean
  archived: boolean
  sort: number
}

export interface Category {
  id: number
  name: string
  kind: CategoryKind
  parentId?: number | null
  icon?: string
  sort?: number
}

export interface Tag {
  id: number
  name: string
}

export interface Transaction {
  id: number
  type: TxnType
  amount: number
  currencyCode: string
  amountBase: number
  rateUsed: number
  accountId: number
  toAccountId?: number | null
  toAmount: number
  categoryId?: number | null
  memberId?: number | null
  date: string
  payee?: string
  note?: string
  tags: Tag[]
  createdAt?: string
}

export interface Holding {
  id: number
  accountId: number
  assetKind: AssetKind
  market?: AssetMarket
  symbol?: string
  name: string
  quantity: number
  avgCost: number
  currencyCode: string
  currentPrice: number
  priceUpdatedAt?: string
  marketValue?: number
  marketValueBase?: number
  costValue?: number
  profitLoss?: number
}

export interface RateView {
  currencyCode: string
  date: string
  rateToBase: number
  source: string
}

export interface NetWorth {
  date: string
  totalAssetsBase: number
  totalLiabilitiesBase: number
  netWorthBase: number
}

export interface Overview {
  netWorth: NetWorth
  month: string
  monthIncome: number
  monthExpense: number
}

export interface MonthFlow {
  month: string
  income: number
  expense: number
}

export interface CategorySlice {
  categoryId?: number | null
  categoryName: string
  total: number
}

export interface NetSnapshot {
  id: number
  date: string
  totalAssetsBase: number
  totalLiabilitiesBase: number
  netWorthBase: number
}

export interface Budget {
  id: number
  categoryId?: number | null
  period: string
  amount: number
  categoryName?: string
  spent?: number
  remaining?: number
}

export interface RecurringTemplate {
  type: TxnType
  amount: number
  accountId: number
  toAccountId?: number | null
  toAmount?: number
  categoryId?: number | null
  memberId?: number | null
  payee?: string
  note?: string
  tagIds?: number[]
}

export interface Recurring {
  id: number
  name: string
  freq: RecurringFreq
  dayOfMonth: number
  weekday: number
  nextRun: string
  enabled: boolean
  template: RecurringTemplate
}
