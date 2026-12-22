<script setup lang="ts">
import { computed } from 'vue'
import { RouterLink } from 'vue-router'
import AdminPage from '@/components/admin/AdminPage.vue'
import AdminRow from '@/components/admin/AdminRow.vue'
import { useAdminData } from '@/composables/useAdminData'
import type { Customer, Dashboard } from '@/types/admin'
import { api } from '@/utils/adminApi'
import { formatDate, formatMoney } from '@/utils/format'

const { data, error } = useAdminData(async () => ({
  summary: await api<Dashboard>('/dashboard'),
  customers: await api<Customer[]>('/customers'),
}))

const tiles = computed(() => {
  const s = data.value?.summary
  if (!s) return []
  return [
    { label: 'Saldo em caixa', value: formatMoney(s.balanceCents) },
    { label: 'Entradas do mês', value: formatMoney(s.monthInCents) },
    { label: 'Saídas do mês', value: formatMoney(s.monthOutCents) },
    { label: 'A receber', value: formatMoney(s.pendingCents) },
    { label: 'Vencido', value: formatMoney(s.overdueCents) },
    { label: 'Receita mensal de assinaturas', value: formatMoney(s.monthlyRevenueCents) },
    { label: 'Assinaturas ativas', value: String(s.activeSubscriptions) },
    { label: 'Clientes ativos', value: String(s.activeCustomers) },
    { label: 'Sistemas em andamento', value: String(s.openOrders) },
  ]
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
        </div>
      </dl>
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
