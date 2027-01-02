const currency = new Intl.NumberFormat('pt-BR', { style: 'currency', currency: 'BRL' })

export function formatMoney(cents: number) {
  return currency.format(cents / 100)
}

/** Accepts "1500", "1.500,50" or "R$ 1.500,50"; returns cents or null. */
export function parseMoney(input: string): number | null {
  let value = input.replace(/R\$|\s/g, '')
  if (value.includes(',')) value = value.replace(/\./g, '').replace(',', '.')
  else if (/^\d{1,3}(\.\d{3})+$/.test(value)) value = value.replace(/\./g, '')
  return /^\d+(\.\d{1,2})?$/.test(value) ? Math.round(Number(value) * 100) : null
}

export function moneyInput(cents: number) {
  return (cents / 100).toFixed(2).replace('.', ',')
}

export function formatDate(date: string) {
  return date ? date.split('-').reverse().join('/') : ''
}

export function formatMonth(month: string) {
  return month ? month.split('-').reverse().join('/') : ''
}

/** Today in the browser's time zone, as YYYY-MM-DD. */
export function today() {
  const now = new Date()
  const local = new Date(now.getTime() - now.getTimezoneOffset() * 60_000)
  return local.toISOString().slice(0, 10)
}

/** "2027-01" becomes "01/27", short enough for a chart axis. */
export function formatMonthShort(month: string) {
  return month ? `${month.slice(5)}/${month.slice(2, 4)}` : ''
}

/** Where a demonstration stands, e.g. "faltam 5 dias". Dates are YYYY-MM-DD. */
export function trialCountdown(end: string, from = today()) {
  const days = Math.round((Date.parse(end) - Date.parse(from)) / 86_400_000)
  if (days === 0) return 'termina hoje'
  const amount = Math.abs(days) === 1 ? '1 dia' : `${Math.abs(days)} dias`
  if (days < 0) return `terminou há ${amount}`
  return `${days === 1 ? 'falta' : 'faltam'} ${amount}`
}
