<script setup lang="ts">
import { computed, ref } from 'vue'
import AdminPage from '@/components/admin/AdminPage.vue'
import AdminRow from '@/components/admin/AdminRow.vue'
import { useAdminData } from '@/composables/useAdminData'
import type { Charge, Customer } from '@/types/admin'
import { api } from '@/utils/adminApi'
import { formatDate, formatMoney, today } from '@/utils/format'

type Filter = 'open' | 'overdue' | 'paid' | 'all'

const { data, error, notice, run } = useAdminData(async () => ({
  charges: await api<Charge[]>('/charges'),
  customers: await api<Customer[]>('/customers'),
}))

const filter = ref<Filter>('open')
const paidDate = ref(today())

const isOverdue = (charge: Charge) => charge.status === 'pending' && charge.dueDate < today()

const visible = computed(() =>
  (data.value?.charges ?? []).filter((charge) => {
    if (filter.value === 'all') return true
    if (filter.value === 'paid') return charge.status === 'paid'
    if (filter.value === 'overdue') return isOverdue(charge)
    return charge.status === 'pending'
  }),
)
const total = computed(() => visible.value.reduce((sum, charge) => sum + charge.amountCents, 0))

const customerName = (id: string) =>
  data.value?.customers.find((customer) => customer.id === id)?.name ?? ''

const chargeLabel = (charge: Charge) =>
  `${charge.description}, ${customerName(charge.customerId)}, ${formatMoney(charge.amountCents)}`

const status = (charge: Charge) =>
  charge.status === 'paid' ? 'Paga' : isOverdue(charge) ? 'Vencida' : 'A vencer'

const tone = (charge: Charge) =>
  charge.status === 'paid' ? 'ok' : isOverdue(charge) ? 'danger' : undefined

function pay(charge: Charge) {
  return run(
    () => api(`/charges/${charge.id}/pay`, 'POST', { paidDate: paidDate.value }),
    `“${charge.description}” recebida.`,
  )
}

function unpay(charge: Charge) {
  if (!window.confirm(`Desfazer o pagamento de “${charge.description}”?`)) return
  return run(
    () => api(`/charges/${charge.id}/unpay`, 'POST'),
    `Pagamento de “${charge.description}” desfeito.`,
  )
}

function dismiss(charge: Charge) {
  if (!window.confirm(`Dispensar “${charge.description}”? Ela deixa de ser cobrada.`)) return
  return run(() => api(`/charges/${charge.id}`, 'DELETE'), `“${charge.description}” dispensada.`)
}
</script>

<template>
  <AdminPage title="Cobranças" :error="error" :notice="notice" :loading="!data">
    <template v-if="data">
      <div class="grid gap-4 sm:grid-cols-2">
        <div>
          <label for="charge-filter" class="field-label">Mostrar</label>
          <select id="charge-filter" v-model="filter" class="admin-input">
            <option value="open">Em aberto</option>
            <option value="overdue">Vencidas</option>
            <option value="paid">Pagas</option>
            <option value="all">Todas</option>
          </select>
        </div>
        <div>
          <label for="charge-paid-date" class="field-label">Data do pagamento ao receber</label>
          <input
            id="charge-paid-date"
            v-model="paidDate"
            type="date"
            :max="today()"
            class="admin-input"
          />
        </div>
      </div>
      <p role="status" class="text-muted">
        {{ visible.length }} cobrança(s) · {{ formatMoney(total) }}
      </p>
      <ul class="space-y-3">
        <AdminRow
          v-for="charge in visible"
          :key="charge.id"
          :title="customerName(charge.customerId)"
          :amount="formatMoney(charge.amountCents)"
          :badge="status(charge)"
          :tone="tone(charge)"
        >
          {{ charge.description }} · vence {{ formatDate(charge.dueDate) }}
          <template v-if="charge.paidDate"> · paga em {{ formatDate(charge.paidDate) }}</template>
          <template #actions>
            <button
              v-if="charge.status === 'paid' && charge.amountCents"
              type="button"
              class="admin-button"
              :aria-label="`Desfazer pagamento de ${chargeLabel(charge)}`"
              @click="unpay(charge)"
            >
              Desfazer
            </button>
            <template v-else-if="charge.status === 'pending'">
              <button
                type="button"
                class="admin-button admin-button--primary"
                :aria-label="`Receber ${chargeLabel(charge)}`"
                @click="pay(charge)"
              >
                Receber
              </button>
              <button
                v-if="charge.sourceType === 'subscription'"
                type="button"
                class="admin-button"
                :aria-label="`Dispensar ${chargeLabel(charge)}`"
                @click="dismiss(charge)"
              >
                Dispensar
              </button>
            </template>
          </template>
        </AdminRow>
      </ul>
    </template>
  </AdminPage>
</template>
