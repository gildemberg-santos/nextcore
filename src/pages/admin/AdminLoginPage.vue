<script setup lang="ts">
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import BrandLogo from '@/components/shared/BrandLogo.vue'
import { useAdminSession } from '@/composables/useAdminSession'
import { useSeo } from '@/composables/useSeo'

useSeo({ title: 'Entrar · Admin', description: 'Acesso restrito da NextCore.', noindex: true })

const router = useRouter()
const session = useAdminSession()
const email = ref('')
const password = ref('')
const error = ref('')
const sending = ref(false)

async function onSubmit() {
  sending.value = true
  error.value = ''
  try {
    await session.login(email.value, password.value)
    await router.push({ name: 'admin-dashboard' })
  } catch (cause) {
    error.value = cause instanceof Error ? cause.message : 'Erro inesperado.'
  } finally {
    sending.value = false
  }
}
</script>

<template>
  <main class="grid min-h-screen place-items-center bg-ink px-5 py-10 text-paper">
    <div class="admin-card w-full max-w-sm">
      <BrandLogo />
      <h1 class="mt-6 text-2xl font-semibold">Entrar no Admin</h1>
      <form class="mt-6 space-y-4" @submit.prevent="onSubmit">
        <div>
          <label for="login-email" class="field-label">E-mail</label>
          <input
            id="login-email"
            v-model="email"
            class="admin-input"
            type="email"
            autocomplete="username"
            required
            :aria-invalid="error ? 'true' : undefined"
            :aria-describedby="error ? 'login-error' : undefined"
          />
        </div>
        <div>
          <label for="login-password" class="field-label">Senha</label>
          <input
            id="login-password"
            v-model="password"
            class="admin-input"
            type="password"
            autocomplete="current-password"
            required
            :aria-invalid="error ? 'true' : undefined"
            :aria-describedby="error ? 'login-error' : undefined"
          />
        </div>
        <p v-if="error" id="login-error" role="alert" class="admin-alert">{{ error }}</p>
        <button type="submit" class="admin-button admin-button--primary w-full" :disabled="sending">
          {{ sending ? 'Entrando…' : 'Entrar' }}
        </button>
      </form>
    </div>
  </main>
</template>
