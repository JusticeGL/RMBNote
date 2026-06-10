// Money/scale helpers. The backend stores money as integer minor units (×100),
// rates as ×1e8, and holding quantities as ×1e8.

export const RATE_SCALE = 100_000_000
export const QTY_SCALE = 100_000_000

// fenToYuan converts integer minor units to a number of currency units.
export function fenToYuan(fen: number): number {
  return fen / 100
}

// yuanToFen parses a user-entered amount (string or number) into minor units,
// rounding to avoid binary floating-point drift.
export function yuanToFen(yuan: string | number): number {
  const n = typeof yuan === 'string' ? parseFloat(yuan) : yuan
  if (!isFinite(n)) return 0
  return Math.round(n * 100)
}

// fmtAmount formats minor units as a grouped decimal string (no symbol).
export function fmtAmount(fen: number): string {
  const neg = fen < 0
  const abs = Math.abs(fen)
  const s = (abs / 100).toLocaleString('zh-CN', {
    minimumFractionDigits: 2,
    maximumFractionDigits: 2,
  })
  return (neg ? '-' : '') + s
}

const SYMBOLS: Record<string, string> = {
  CNY: '¥',
  USD: '$',
  HKD: 'HK$',
  EUR: '€',
  JPY: '¥',
  GBP: '£',
}

// symbolFor returns the display symbol for a currency code.
export function symbolFor(code: string): string {
  return SYMBOLS[code] || code + ' '
}

// fmtMoney formats minor units with a currency symbol.
export function fmtMoney(fen: number, code = 'CNY'): string {
  return symbolFor(code) + fmtAmount(fen)
}

// rateToNumber converts a scaled rate to a human number.
export function rateToNumber(scaled: number): number {
  return scaled / RATE_SCALE
}

// qtyToNumber converts a scaled quantity to a human number.
export function qtyToNumber(scaled: number): number {
  return scaled / QTY_SCALE
}

// qtyToScaled converts a human quantity into scaled fixed-point.
export function qtyToScaled(qty: string | number): number {
  const n = typeof qty === 'string' ? parseFloat(qty) : qty
  if (!isFinite(n)) return 0
  return Math.round(n * QTY_SCALE)
}

// todayStr returns today's date as yyyy-mm-dd in local time.
export function todayStr(): string {
  const d = new Date()
  const m = String(d.getMonth() + 1).padStart(2, '0')
  const day = String(d.getDate()).padStart(2, '0')
  return `${d.getFullYear()}-${m}-${day}`
}

// monthStr returns the current yyyy-mm.
export function monthStr(): string {
  return todayStr().slice(0, 7)
}
