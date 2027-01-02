<script setup lang="ts">
import { computed } from 'vue'
import { RouterLink } from 'vue-router'
import AdminForm from '@/components/admin/AdminForm.vue'
import AdminPage from '@/components/admin/AdminPage.vue'
import AdminRow from '@/components/admin/AdminRow.vue'
import { useAdminData } from '@/composables/useAdminData'
import { useEditor } from '@/composables/useEditor'
import { subscriptionFields, SUBSCRIPTION_STATUS } from '@/data/admin'
import type { Customer, Referrer, Subscription } from '@/types/admin'
import { api } from '@/utils/adminApi'
import { formatDate, formatMoney, formatMonth, today, trialCountdown } from '@/utils/format'

const admin = useAdminData(async () => ({
  items: await api<Subscription[]>('/subscriptions'),
  customers: await api<Customer[]>('/customers'),
  referrers: await api<Referrer[]>('/referrals'),
}))
const { data, error, notice, run } = admin

const fields = computed(() =>
  subscriptionFields(
    (data.value?.customers ?? []).map((customer) => ({ value: customer.id, label: customer.name })),
  ),
)
const { editing, create, edit, submit, remove } = useEditor(
  '/subscriptions',
  () => fields.value,
  () => ({ status: 'active', dueDay: '10', startMonth: today().slice(0, 7) }),
  admin,
)

const customerName = (id: string) =>
  data.value?.customers.find((customer) => customer.id === id)?.name ?? ''
const discount = (id: string) =>
  data.value?.referrers.find((referrer) => referrer.customerId === id)?.discountPercent ?? 0

function activate(item: Subscription) {
  const question = `Ativar a cobrança de “${item.title}” para ${customerName(item.customerId)}?`
  if (!window.confirm(question)) return
  return run(
    () => api(`/subscriptions/${item.id}`, 'PUT', { ...item, status: 'active' }),
    `Cobrança de “${item.title}” ativada.`,
  )
}
</script>

<template>
  <AdminPage title="Assinaturas mensais" :error="error" :notice="notice" :loading="!data">
    <template #actions>
      <button
        type="button"
        class="admin-button admin-button--primary"
        :disabled="!data?.customers.length"
        @click="create"
      >
        Nova assinatura
      </button>
    </template>
    <AdminForm
      v-if="editing"
      :key="editing.id"
      :title="editing.id ? 'Editar assinatura' : 'Nova assinatura'"
      :fields="fields"
      :initial="editing.values"
      :submit="submit"
      @cancel="editing = null"
    />
    <template v-if="data">
      <p v-if="!data.customers.length" class="text-muted">
        <RouterLink to="/admin/clientes" class="admin-button"
          >Cadastre um cliente primeiro</RouterLink
        >
      </p>
      <p v-else-if="!data.items.length" class="text-muted">Nenhuma assinatura registrada.</p>
      <ul class="space-y-3">
        <AdminRow
          v-for="item in data.items"
          :key="item.id"
          :title="item.title"
          :badge="SUBSCRIPTION_STATUS[item.status]"
          :amount="`${formatMoney(item.amountCents)}/mês`"
        >
          {{ customerName(item.customerId) }} · vence dia {{ item.dueDay }}
          <template v-if="item.status === 'trial'">
            · demonstração de {{ formatDate(item.trialStartDate) }} a
            {{ formatDate(item.trialEndDate) }} ({{ trialCountdown(item.trialEndDate) }})
          </template>
          <template v-else-if="item.startMonth">
            · desde {{ formatMonth(item.startMonth) }}
          </template>
          <span v-if="item.status === 'active' && discount(item.customerId)" class="block">
            {{ discount(item.customerId) }}% de desconto por indicação nas próximas mensalidades
          </span>
          <template #actions>
            <button
              v-if="item.status === 'trial'"
              type="button"
              class="admin-button admin-button--primary"
              :aria-label="`Ativar cobrança de ${item.title}`"
              @click="activate(item)"
            >
              Ativar cobrança
            </button>
            <button
              type="button"
              class="admin-button"
              :aria-label="`Editar ${item.title}`"
              @click="edit(item)"
            >
              Editar
            </button>
            <button
              type="button"
              class="admin-button"
              :aria-label="`Excluir ${item.title}`"
              @click="remove(item, item.title)"
            >
              Excluir
            </button>
          </template>
        </AdminRow>
      </ul>
    </template>
  </AdminPage>
</template>
