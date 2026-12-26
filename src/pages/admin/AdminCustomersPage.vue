<script setup lang="ts">
import { computed, ref } from 'vue'
import AdminForm from '@/components/admin/AdminForm.vue'
import AdminPage from '@/components/admin/AdminPage.vue'
import AdminRow from '@/components/admin/AdminRow.vue'
import { useAdminData } from '@/composables/useAdminData'
import { useEditor } from '@/composables/useEditor'
import { CUSTOMER_FIELDS, CUSTOMER_STATUS } from '@/data/admin'
import type { Customer } from '@/types/admin'
import { api } from '@/utils/adminApi'

const admin = useAdminData(() => api<Customer[]>('/customers'))
const { data, error, notice } = admin
const { editing, create, edit, submit, remove } = useEditor(
  '/customers',
  () => CUSTOMER_FIELDS,
  () => ({ status: 'lead' }),
  admin,
)

const search = ref('')
const filtered = computed(() => {
  const term = search.value.trim().toLocaleLowerCase('pt-BR')
  return (data.value ?? []).filter((item) =>
    [item.name, item.company, item.email, item.phone].some((value) =>
      value.toLocaleLowerCase('pt-BR').includes(term),
    ),
  )
})
</script>

<template>
  <AdminPage title="Clientes" :error="error" :notice="notice" :loading="!data">
    <template #actions>
      <button type="button" class="admin-button admin-button--primary" @click="create">
        Novo cliente
      </button>
    </template>
    <AdminForm
      v-if="editing"
      :key="editing.id"
      :title="editing.id ? 'Editar cliente' : 'Novo cliente'"
      :fields="CUSTOMER_FIELDS"
      :initial="editing.values"
      :submit="submit"
      @cancel="editing = null"
    />
    <template v-if="data">
      <div>
        <label for="customer-search" class="field-label">Buscar</label>
        <input id="customer-search" v-model="search" type="search" class="admin-input" />
      </div>
      <p v-if="!filtered.length" class="text-muted">Nenhum cliente encontrado.</p>
      <ul class="space-y-3">
        <AdminRow
          v-for="item in filtered"
          :key="item.id"
          :title="item.name"
          :badge="CUSTOMER_STATUS[item.status]"
        >
          {{ [item.company, item.phone, item.email].filter(Boolean).join(' · ') }}
          <template #actions>
            <button
              type="button"
              class="admin-button"
              :aria-label="`Editar ${item.name}`"
              @click="edit(item)"
            >
              Editar
            </button>
            <button
              type="button"
              class="admin-button"
              :aria-label="`Excluir ${item.name}`"
              @click="remove(item, item.name)"
            >
              Excluir
            </button>
          </template>
        </AdminRow>
      </ul>
    </template>
  </AdminPage>
</template>
