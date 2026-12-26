<script setup lang="ts">
import { computed } from 'vue'
import { RouterLink } from 'vue-router'
import AdminForm from '@/components/admin/AdminForm.vue'
import AdminPage from '@/components/admin/AdminPage.vue'
import AdminRow from '@/components/admin/AdminRow.vue'
import { useAdminData } from '@/composables/useAdminData'
import { useEditor } from '@/composables/useEditor'
import { subscriptionFields, SUBSCRIPTION_STATUS } from '@/data/admin'
import type { Customer, Subscription } from '@/types/admin'
import { api } from '@/utils/adminApi'
import { formatMoney, formatMonth, today } from '@/utils/format'

const admin = useAdminData(async () => ({
  items: await api<Subscription[]>('/subscriptions'),
  customers: await api<Customer[]>('/customers'),
}))
const { data, error, notice } = admin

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
          {{ customerName(item.customerId) }} · vence dia {{ item.dueDay }} · desde
          {{ formatMonth(item.startMonth) }}
          <template #actions>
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
