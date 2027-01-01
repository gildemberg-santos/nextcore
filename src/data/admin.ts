import type { FormField } from '@/types/admin'

const options = (labels: Record<string, string>) =>
  Object.entries(labels).map(([value, label]) => ({ value, label }))

export const CUSTOMER_STATUS = { lead: 'Interessado', active: 'Ativo', inactive: 'Inativo' }

export const ORDER_STATUS = {
  quote: 'Orçamento',
  approved: 'Aprovado',
  development: 'Em desenvolvimento',
  delivered: 'Entregue',
  cancelled: 'Cancelado',
}

export const SUBSCRIPTION_STATUS = { active: 'Ativa', paused: 'Pausada', cancelled: 'Cancelada' }

export const CASH_TYPE = { in: 'Entrada', out: 'Saída' }

/** Validated for color-vision deficiency and contrast on the dark admin cards. */
export const CHART_COLORS = { in: '#3987e5', out: '#d95926' }

export const ADMIN_NAV = [
  { to: '/admin', label: 'Painel' },
  { to: '/admin/clientes', label: 'Clientes' },
  { to: '/admin/compras', label: 'Compras' },
  { to: '/admin/assinaturas', label: 'Assinaturas' },
  { to: '/admin/cobrancas', label: 'Cobranças' },
  { to: '/admin/caixa', label: 'Caixa' },
  { to: '/admin/conta', label: 'Conta' },
]

export const CUSTOMER_FIELDS: FormField[] = [
  { key: 'name', label: 'Nome', type: 'text', required: true },
  { key: 'company', label: 'Empresa', type: 'text' },
  { key: 'email', label: 'E-mail', type: 'email' },
  { key: 'phone', label: 'Telefone / WhatsApp', type: 'tel' },
  { key: 'document', label: 'CPF / CNPJ', type: 'text' },
  { key: 'status', label: 'Situação', type: 'select', options: options(CUSTOMER_STATUS) },
  { key: 'notes', label: 'Observações', type: 'textarea' },
]

export const orderFields = (customers: FormField['options']): FormField[] => [
  { key: 'customerId', label: 'Cliente', type: 'select', required: true, options: customers },
  { key: 'title', label: 'Sistema', type: 'text', required: true },
  { key: 'totalCents', label: 'Valor total (R$)', type: 'money', required: true },
  { key: 'installments', label: 'Parcelas', type: 'number', required: true },
  { key: 'firstDueDate', label: 'Primeiro vencimento', type: 'date', required: true },
  {
    key: 'status',
    label: 'Situação',
    type: 'select',
    options: options(ORDER_STATUS),
    hint: 'As parcelas são geradas a partir de “Aprovado”.',
  },
  { key: 'description', label: 'O que foi pedido', type: 'textarea' },
]

export const subscriptionFields = (customers: FormField['options']): FormField[] => [
  { key: 'customerId', label: 'Cliente', type: 'select', required: true, options: customers },
  { key: 'title', label: 'Assinatura', type: 'text', required: true },
  { key: 'amountCents', label: 'Valor mensal (R$)', type: 'money', required: true },
  { key: 'dueDay', label: 'Dia do vencimento', type: 'number', required: true },
  {
    key: 'startMonth',
    label: 'Primeiro mês cobrado',
    type: 'month',
    required: true,
    hint: 'Um mês passado gera todas as mensalidades desde então.',
  },
  { key: 'status', label: 'Situação', type: 'select', options: options(SUBSCRIPTION_STATUS) },
]

export const CASH_FIELDS: FormField[] = [
  { key: 'type', label: 'Tipo', type: 'select', options: options(CASH_TYPE) },
  { key: 'amountCents', label: 'Valor (R$)', type: 'money', required: true },
  { key: 'date', label: 'Data', type: 'date', required: true },
  { key: 'category', label: 'Categoria', type: 'text' },
  { key: 'description', label: 'Descrição', type: 'text', required: true },
]
