<script setup lang="ts">
import { RouterLink } from 'vue-router'
import AdminPage from '@/components/admin/AdminPage.vue'
import { useAdminData } from '@/composables/useAdminData'
import { REFERRAL_RULES, REFERRED_STATE } from '@/data/admin'
import type { Customer, Referrer } from '@/types/admin'
import { api } from '@/utils/adminApi'

const { data, error } = useAdminData(async () => ({
  referrers: await api<Referrer[]>('/referrals'),
  customers: await api<Customer[]>('/customers'),
}))

const customerName = (id: string) =>
  data.value?.customers.find((customer) => customer.id === id)?.name ?? ''
</script>

<template>
  <AdminPage title="Parcerias" :error="error" :loading="!data">
    <section class="admin-card" aria-labelledby="rules-title">
      <h2 id="rules-title" class="text-lg font-semibold">Como funciona</h2>
      <ul class="mt-2 list-disc space-y-1 pl-5 text-sm text-muted-strong">
        <li v-for="rule in REFERRAL_RULES" :key="rule">{{ rule }}</li>
      </ul>
    </section>
    <template v-if="data">
      <div v-if="!data.referrers.length" class="text-muted">
        <p>Nenhuma indicação registrada. Preencha “Indicado por” no cadastro do cliente.</p>
        <RouterLink to="/admin/clientes" class="admin-button mt-3">Ir para clientes</RouterLink>
      </div>
      <ul v-else class="space-y-3">
        <li v-for="referrer in data.referrers" :key="referrer.customerId" class="admin-card">
          <div class="flex flex-wrap items-center justify-between gap-2">
            <h2 class="font-medium break-words">{{ customerName(referrer.customerId) }}</h2>
            <span class="font-semibold tabular-nums">
              {{ referrer.discountPercent }}% de desconto
            </span>
          </div>
          <ul class="mt-3 space-y-2 text-sm">
            <li
              v-for="item in referrer.referred"
              :key="item.customerId"
              class="flex flex-wrap items-center justify-between gap-2 border-t border-line pt-2"
            >
              <span class="break-words">{{ customerName(item.customerId) }}</span>
              <span
                class="admin-badge"
                :class="[
                  item.state === 'qualified' && 'admin-badge--ok',
                  item.state === 'overdue' && 'admin-badge--danger',
                ]"
              >
                {{ REFERRED_STATE[item.state] }}
              </span>
            </li>
          </ul>
        </li>
      </ul>
    </template>
  </AdminPage>
</template>
