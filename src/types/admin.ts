export type CustomerStatus = 'lead' | 'active' | 'inactive'
export type OrderStatus = 'quote' | 'approved' | 'development' | 'delivered' | 'cancelled'
export type SubscriptionStatus = 'trial' | 'active' | 'paused' | 'cancelled'

export type AdminUser = { id: string; name: string; email: string }

export type Customer = {
  id: string
  name: string
  company: string
  email: string
  phone: string
  document: string
  notes: string
  status: CustomerStatus
  referredById: string
  createdAt: string
}

export type Order = {
  id: string
  customerId: string
  title: string
  description: string
  totalCents: number
  installments: number
  firstDueDate: string
  status: OrderStatus
  createdAt: string
}

export type Subscription = {
  id: string
  customerId: string
  title: string
  amountCents: number
  dueDay: number
  startMonth: string
  status: SubscriptionStatus
  trialStartDate: string
  trialEndDate: string
  createdAt: string
}

export type ReferredState = 'qualified' | 'waiting' | 'overdue' | 'trial' | 'inactive'

export type Referrer = {
  customerId: string
  discountPercent: number
  referred: Array<{ customerId: string; state: ReferredState }>
}

export type Charge = {
  id: string
  customerId: string
  sourceType: 'order' | 'subscription'
  sourceId: string
  reference: string
  description: string
  amountCents: number
  dueDate: string
  status: 'pending' | 'paid'
  paidDate: string
}

export type CashEntry = {
  id: string
  type: 'in' | 'out'
  amountCents: number
  date: string
  category: string
  description: string
}

export type CashFlow = {
  month: string
  openingCents: number
  inCents: number
  outCents: number
  closingCents: number
  lines: Array<CashEntry & { automatic: boolean }>
}

export type Dashboard = {
  month: string
  today: string
  activeCustomers: number
  activeSubscriptions: number
  monthlyRevenueCents: number
  openOrders: number
  balanceCents: number
  monthInCents: number
  monthOutCents: number
  pendingCents: number
  overdueCents: number
  overdueCharges: Charge[]
  trials: Subscription[]
  upcomingCharges: Charge[]
  history: Array<{ month: string; inCents: number; outCents: number; balanceCents: number }>
  receivables: Array<{ month: string; amountCents: number }>
  ordersByStatus: Array<{ status: OrderStatus; count: number; totalCents: number }>
}

export type FieldType =
  'text' | 'email' | 'tel' | 'textarea' | 'money' | 'number' | 'date' | 'month' | 'select'

export type FormField = {
  key: string
  label: string
  type: FieldType
  required?: boolean
  options?: Array<{ value: string; label: string }>
  hint?: string
}

export type FormValues = Record<string, string>
