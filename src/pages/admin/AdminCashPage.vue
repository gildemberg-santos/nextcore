<script setup lang="ts">
import { ref, watch } from 'vue'
import AdminForm from '@/components/admin/AdminForm.vue'
import AdminPage from '@/components/admin/AdminPage.vue'
import AdminRow from '@/components/admin/AdminRow.vue'
import { useAdminData } from '@/composables/useAdminData'
import { useEditor } from '@/composables/useEditor'
import { CASH_FIELDS, CASH_TYPE } from '@/data/admin'
import type { CashFlow } from '@/types/admin'
import { api } from '@/utils/adminApi'
import { formatDate, formatMoney, today } from '@/utils/format'

const month = ref(today().slice(0, 7))
const admin = useAdminData(() => api<CashFlow>(`/cash?month=${month.value}`))
const { data, error, notice } = admin
const { editing, create, edit, submit, remove } = useEditor(
  '/cash',
  () => CASH_FIELDS,
  () => ({ type: 'out', date: today() }),
  admin,
)

watch(month, (value) => {
  if (value) void admin.reload()
})
</script>

<template>
  <AdminPage title="Fluxo de caixa" :error="error" :notice="notice" :loading="!data">
    <template #actions>
      <button type="button" class="admin-button admin-button--primary" @click="create">
        Novo lançamento
      </button>
    </template>
    <AdminForm
      v-if="editing"
      :key="editing.id"
      :title="editing.id ? 'Editar lançamento' : 'Novo lançamento'"
      :fields="CASH_FIELDS"
      :initial="editing.values"
      :submit="submit"
      @cancel="editing = null"
    />
    <div>
      <label for="cash-month" class="field-label">Mês</label>
      <input id="cash-month" v-model="month" type="month" class="admin-input" />
    </div>
    <template v-if="data">
      <dl class="grid gap-3 sm:grid-cols-2 lg:grid-cols-4">
        <div
          v-for="tile in [
            { label: 'Saldo anterior', cents: data.openingCents },
            { label: 'Entradas', cents: data.inCents },
            { label: 'Saídas', cents: data.outCents },
            { label: 'Saldo final', cents: data.closingCents },
          ]"
          :key="tile.label"
          class="admin-card"
        >
          <dt class="text-sm text-muted">{{ tile.label }}</dt>
          <dd class="mt-1 text-xl font-semibold tabular-nums">{{ formatMoney(tile.cents) }}</dd>
        </div>
      </dl>
      <p v-if="!data.lines.length" class="text-muted">Nenhum lançamento neste mês.</p>
      <ul class="space-y-3">
        <AdminRow
          v-for="line in data.lines"
          :key="line.id"
          :title="line.description"
          :amount="`${line.type === 'out' ? '− ' : ''}${formatMoney(line.amountCents)}`"
          :badge="CASH_TYPE[line.type]"
          :tone="line.type === 'in' ? 'ok' : 'danger'"
        >
          {{ formatDate(line.date)
          }}<template v-if="line.category"> · {{ line.category }}</template>
          <template #actions>
            <span v-if="line.automatic" class="text-xs text-muted">Vem de Cobranças</span>
            <template v-else>
              <button
                type="button"
                class="admin-button"
                :aria-label="`Editar ${line.description}`"
                @click="edit(line)"
              >
                Editar
              </button>
              <button
                type="button"
                class="admin-button"
                :aria-label="`Excluir ${line.description}`"
                @click="remove(line, line.description)"
              >
                Excluir
              </button>
            </template>
          </template>
        </AdminRow>
      </ul>
    </template>
  </AdminPage>
</template>
