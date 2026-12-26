<script setup lang="ts">
import { nextTick, ref, watch } from 'vue'
import { RouterLink, RouterView, useRoute, useRouter } from 'vue-router'
import SkipLink from '@/components/shared/SkipLink.vue'
import { useAdminSession } from '@/composables/useAdminSession'
import { ADMIN_NAV } from '@/data/admin'

const route = useRoute()
const router = useRouter()
const session = useAdminSession()
const main = ref<HTMLElement | null>(null)
const error = ref('')

watch(
  () => route.path,
  async () => {
    await nextTick()
    main.value?.focus({ preventScroll: true })
  },
)

async function logout() {
  error.value = ''
  try {
    await session.logout()
    await router.push({ name: 'admin-login' })
  } catch (cause) {
    error.value = cause instanceof Error ? cause.message : 'Erro inesperado.'
  }
}
</script>

<template>
  <div class="min-h-screen bg-ink text-paper">
    <SkipLink />
    <header class="border-b border-line">
      <div class="mx-auto flex max-w-6xl items-center justify-between gap-4 px-4 py-3">
        <p class="font-semibold">NextCore <span class="text-electric-soft">Admin</span></p>
        <div class="flex items-center gap-3">
          <span class="hidden text-sm text-muted sm:inline">{{ session.user.value?.name }}</span>
          <button type="button" class="admin-button" @click="logout">Sair</button>
        </div>
      </div>
      <nav aria-label="Navegação do admin" class="mx-auto max-w-6xl px-4 pb-3">
        <ul class="flex flex-wrap gap-2">
          <li v-for="item in ADMIN_NAV" :key="item.to">
            <RouterLink
              :to="item.to"
              class="admin-button"
              exact-active-class="admin-button--primary"
              >{{ item.label }}</RouterLink
            >
          </li>
        </ul>
      </nav>
    </header>
    <main
      id="conteudo"
      ref="main"
      tabindex="-1"
      class="mx-auto max-w-6xl px-4 py-8 focus:outline-none"
    >
      <p v-if="error" role="alert" class="admin-alert mb-4">{{ error }}</p>
      <RouterView />
    </main>
  </div>
</template>
