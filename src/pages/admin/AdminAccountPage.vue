<script setup lang="ts">
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import AdminPage from '@/components/admin/AdminPage.vue'
import { useAdminSession } from '@/composables/useAdminSession'
import { ApiError } from '@/utils/adminApi'

const router = useRouter()
const session = useAdminSession()
const current = ref('')
const next = ref('')
const confirmation = ref('')
const error = ref('')
const done = ref(false)
const mismatch = ref(false)
const saving = ref(false)

async function onSubmit() {
  error.value = ''
  done.value = false
  mismatch.value = next.value !== confirmation.value
  if (mismatch.value) {
    error.value = 'A confirmação não é igual à nova senha.'
    return
  }
  saving.value = true
  try {
    await session.changePassword(current.value, next.value)
    current.value = next.value = confirmation.value = ''
    done.value = true
  } catch (cause) {
    if (cause instanceof ApiError && cause.status === 401) {
      session.clear()
      await router.push({ name: 'admin-login' })
      return
    }
    error.value = cause instanceof Error ? cause.message : 'Erro inesperado.'
  } finally {
    saving.value = false
  }
}
</script>

<template>
  <AdminPage
    title="Conta"
    :notice="done ? 'Senha alterada. As outras sessões foram encerradas.' : ''"
  >
    <section class="admin-card max-w-md" aria-labelledby="password-heading">
      <h2 id="password-heading" class="text-lg font-semibold">Trocar senha</h2>
      <form class="mt-4 space-y-4" @submit.prevent="onSubmit">
        <input
          type="email"
          :value="session.user.value?.email"
          autocomplete="username"
          class="hidden"
          readonly
        />
        <div>
          <label for="current-password" class="field-label">Senha atual</label>
          <input
            id="current-password"
            v-model="current"
            type="password"
            autocomplete="current-password"
            class="admin-input"
            required
          />
        </div>
        <div>
          <label for="new-password" class="field-label">Nova senha</label>
          <input
            id="new-password"
            v-model="next"
            type="password"
            autocomplete="new-password"
            class="admin-input"
            minlength="12"
            maxlength="128"
            aria-describedby="new-password-hint"
            required
          />
          <p id="new-password-hint" class="mt-1 text-xs text-muted">De 12 a 128 caracteres.</p>
        </div>
        <div>
          <label for="confirm-password" class="field-label">Repita a nova senha</label>
          <input
            id="confirm-password"
            v-model="confirmation"
            type="password"
            autocomplete="new-password"
            class="admin-input"
            required
            :aria-invalid="mismatch ? 'true' : undefined"
            :aria-describedby="mismatch ? 'password-error' : undefined"
          />
        </div>
        <p v-if="error" id="password-error" role="alert" class="admin-alert">{{ error }}</p>
        <button type="submit" class="admin-button admin-button--primary" :disabled="saving">
          {{ saving ? 'Salvando…' : 'Trocar senha' }}
        </button>
      </form>
    </section>
  </AdminPage>
</template>
