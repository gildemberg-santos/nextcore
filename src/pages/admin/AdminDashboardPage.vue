<script setup lang="ts">
import { computed } from 'vue'
import { RouterLink } from 'vue-router'
import AdminColumnChart from '@/components/admin/AdminColumnChart.vue'
import AdminPage from '@/components/admin/AdminPage.vue'
import AdminRow from '@/components/admin/AdminRow.vue'
import { useAdminData } from '@/composables/useAdminData'
import { CHART_COLORS, ORDER_STATUS } from '@/data/admin'
import type { Customer, Dashboard } from '@/types/admin'
import { api } from '@/utils/adminApi'
import { formatDate, formatMoney, trialCountdown } from '@/utils/format'

const { data, error } = useAdminData(async () => ({
  summary: await api<Dashboard>('/dashboard'),
  customers: await api<Customer[]>('/customers'),
}))

function versusPrevious(current: number, previous: number) {
  const difference = current - previous
  if (!difference) return 'Igual ao mês anterior'
  const direction = difference > 0 ? 'a mais' : 'a menos'
  return `${formatMoney(Math.abs(difference))} ${direction} que no mês anterior`
}

const tiles = computed(() => {
  const s = data.value?.summary
  if (!s) return []
  const previous = s.history.at(-2)
  return [
    { label: 'Saldo em caixa', value: formatMoney(s.balanceCents) },
    {
      label: 'Entradas do mês',
      value: formatMoney(s.monthInCents),
      hint: previous && versusPrevious(s.monthInCents, previous.inCents),
    },
    {
      label: 'Saídas do mês',
      value: formatMoney(s.monthOutCents),
      hint: previous && versusPrevious(s.monthOutCents, previous.outCents),
    },
    { label: 'A receber', value: formatMoney(s.pendingCents), hint: 'Inclui o que está vencido' },
    { label: 'Vencido', value: formatMoney(s.overdueCents) },
    { label: 'Receita mensal de assinaturas', value: formatMoney(s.monthlyRevenueCents) },
    { label: 'Assinaturas ativas', value: String(s.activeSubscriptions) },
    { label: 'Em demonstração', value: String(s.trials.length) },
    { label: 'Clientes ativos', value: String(s.activeCustomers) },
    { label: 'Sistemas em andamento', value: String(s.openOrders) },
  ]
})

const charts = computed(() => {
  const s = data.value?.summary
  if (!s) return null
  const months = s.history.map((item) => item.month)
  return {
    months,
    flow: [
      { label: 'Entradas', color: CHART_COLORS.in, values: s.history.map((i) => i.inCents) },
      { label: 'Saídas', color: CHART_COLORS.out, values: s.history.map((i) => i.outCents) },
    ],
    balance: [
      { label: 'Saldo', color: CHART_COLORS.in, values: s.history.map((i) => i.balanceCents) },
    ],
    receivableMonths: s.receivables.map((item) => item.month),
    receivables: [
      {
        label: 'A receber',
        color: CHART_COLORS.in,
        values: s.receivables.map((i) => i.amountCents),
      },
    ],
    maxOrders: Math.max(1, ...s.ordersByStatus.map((item) => item.count)),
  }
})

const customerName = (id: string) =>
  data.value?.customers.find((customer) => customer.id === id)?.name ?? ''
</script>

<template>
  <AdminPage title="Painel" :error="error" :loading="!data">
    <template v-if="data">
      <dl class="grid gap-3 sm:grid-cols-2 lg:grid-cols-3">
        <div v-for="tile in tiles" :key="tile.label" class="admin-card">
          <dt class="text-sm text-muted">{{ tile.label }}</dt>
          <dd class="mt-1 text-2xl font-semibold tabular-nums">{{ tile.value }}</dd>
          <dd v-if="tile.hint" class="text-xs text-muted">{{ tile.hint }}</dd>
        </div>
      </dl>
      <div v-if="charts" class="grid gap-3 lg:grid-cols-2">
        <AdminColumnChart
          title="Entradas e saídas"
          note="Últimos 6 meses"
          latest-first
          :months="charts.months"
          :series="charts.flow"
          empty-text="Sem movimentações no caixa nos últimos 6 meses."
        />
        <AdminColumnChart
          title="Saldo em caixa"
          note="No fim de cada mês; o atual vai até hoje"
          latest-first
          :months="charts.months"
          :series="charts.balance"
          empty-text="Sem saldo registrado nos últimos 6 meses."
        />
        <AdminColumnChart
          title="A receber por mês"
          note="Cobranças já geradas e não vencidas; mensalidades futuras não entram"
          :months="charts.receivableMonths"
          :series="charts.receivables"
          empty-text="Nenhuma cobrança a vencer."
        />
        <section class="admin-card min-w-0" aria-labelledby="orders-title">
          <h2 id="orders-title" class="text-lg font-semibold">Compras por situação</h2>
          <p class="text-sm text-muted">Sem as canceladas</p>
          <ul class="mt-4 space-y-4">
            <li v-for="item in data.summary.ordersByStatus" :key="item.status">
              <p class="flex flex-wrap justify-between gap-x-3 text-sm">
                <span>{{ ORDER_STATUS[item.status as keyof typeof ORDER_STATUS] }}</span>
                <span class="text-muted-strong tabular-nums">
                  {{ item.count }} · {{ formatMoney(item.totalCents) }}
                </span>
              </p>
              <div class="mt-1 h-2 rounded bg-line" aria-hidden="true">
                <div
                  class="h-2 rounded"
                  :style="{
                    width: `${(item.count / charts.maxOrders) * 100}%`,
                    backgroundColor: CHART_COLORS.in,
                  }"
                />
              </div>
            </li>
          </ul>
        </section>
      </div>
      <section aria-labelledby="trials-title">
        <div class="flex flex-wrap items-center justify-between gap-3">
          <h2 id="trials-title" class="text-lg font-semibold">Demonstrações</h2>
          <RouterLink to="/admin/assinaturas" class="admin-button">Ver assinaturas</RouterLink>
        </div>
        <p v-if="!data.summary.trials.length" class="mt-3 text-muted">
          Nenhuma demonstração em andamento.
        </p>
        <ul v-else class="mt-3 space-y-3">
          <AdminRow
            v-for="trial in data.summary.trials"
            :key="trial.id"
            :title="customerName(trial.customerId)"
            :badge="trialCountdown(trial.trialEndDate, data.summary.today)"
            :tone="trial.trialEndDate < data.summary.today ? 'danger' : undefined"
            :amount="`${formatMoney(trial.amountCents)}/mês`"
          >
            {{ trial.title }} · termina em {{ formatDate(trial.trialEndDate) }}
          </AdminRow>
        </ul>
      </section>
      <section aria-labelledby="upcoming-title">
        <h2 id="upcoming-title" class="text-lg font-semibold">Vencem nos próximos 30 dias</h2>
        <p v-if="!data.summary.upcomingCharges.length" class="mt-3 text-muted">
          Nada a vencer no período.
        </p>
        <ul v-else class="mt-3 space-y-3">
          <AdminRow
            v-for="charge in data.summary.upcomingCharges"
            :key="charge.id"
            :title="customerName(charge.customerId)"
            :amount="formatMoney(charge.amountCents)"
          >
            {{ charge.description }} · vence em {{ formatDate(charge.dueDate) }}
          </AdminRow>
        </ul>
      </section>
      <section aria-labelledby="overdue-title">
        <div class="flex flex-wrap items-center justify-between gap-3">
          <h2 id="overdue-title" class="text-lg font-semibold">Cobranças vencidas</h2>
          <RouterLink to="/admin/cobrancas" class="admin-button">Ver cobranças</RouterLink>
        </div>
        <p v-if="!data.summary.overdueCharges.length" class="mt-3 text-muted">Nada vencido.</p>
        <ul v-else class="mt-3 space-y-3">
          <AdminRow
            v-for="charge in data.summary.overdueCharges"
            :key="charge.id"
            :title="customerName(charge.customerId)"
            :amount="formatMoney(charge.amountCents)"
            badge="Vencida"
            tone="danger"
          >
            {{ charge.description }} · venceu em {{ formatDate(charge.dueDate) }}
          </AdminRow>
        </ul>
      </section>
    </template>
  </AdminPage>
</template>
