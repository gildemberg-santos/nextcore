<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { RouterView, useRoute, useRouter } from 'vue-router'
import AdminNav from '@/components/admin/AdminNav.vue'
import SkipLink from '@/components/shared/SkipLink.vue'
import AppIcon from '@/components/ui/AppIcon.vue'
import { useAdminSession } from '@/composables/useAdminSession'
import { useBodyScrollLock } from '@/composables/useBodyScrollLock'
import { ADMIN_NAV } from '@/data/admin'

const route = useRoute()
const router = useRouter()
const session = useAdminSession()
const main = ref<HTMLElement | null>(null)
const error = ref('')

// A modal <dialog> traps focus, closes on Escape and returns focus to the menu button.
const drawer = ref<HTMLDialogElement | null>(null)
const menuOpen = ref(false)
useBodyScrollLock(menuOpen)

const pageName = computed(() => ADMIN_NAV.find((item) => item.to === route.path)?.label)

function openMenu() {
  drawer.value?.showModal()
  menuOpen.value = true
}

function closeMenu() {
  drawer.value?.close()
  menuOpen.value = false
}

// The sidebar replaces the drawer at this width (Tailwind `lg`).
let desktop: MediaQueryList | null = null
const closeOnDesktop = (event: MediaQueryListEvent) => {
  if (event.matches) closeMenu()
}

onMounted(() => {
  desktop = window.matchMedia('(min-width: 1024px)')
  desktop.addEventListener('change', closeOnDesktop)
})
onBeforeUnmount(() => desktop?.removeEventListener('change', closeOnDesktop))

watch(
  () => route.path,
  async () => {
    closeMenu()
    await nextTick()
    main.value?.focus({ preventScroll: true })
  },
)

async function logout() {
  closeMenu()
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
  <div class="min-h-screen bg-ink text-paper lg:flex">
    <SkipLink />

    <header
      class="sticky top-0 z-40 flex items-center justify-between gap-4 border-b border-line bg-ink px-4 py-3 lg:hidden"
    >
      <p class="min-w-0 font-semibold">
        NextCore <span class="text-electric-soft">Admin</span>
        <span v-if="pageName" class="block truncate text-xs font-normal text-muted">
          {{ pageName }}
        </span>
      </p>
      <button
        type="button"
        class="admin-button gap-2"
        aria-haspopup="dialog"
        aria-controls="admin-menu"
        :aria-expanded="menuOpen"
        @click="openMenu"
      >
        <AppIcon name="menu" :size="18" />
        Menu
      </button>
    </header>

    <aside
      class="sticky top-0 hidden h-dvh w-60 shrink-0 flex-col gap-6 overflow-y-auto border-r border-line p-4 lg:flex"
    >
      <p class="px-3 pt-2 font-semibold">NextCore <span class="text-electric-soft">Admin</span></p>
      <AdminNav :user-name="session.user.value?.name" @logout="logout" />
    </aside>

    <dialog
      id="admin-menu"
      ref="drawer"
      aria-label="Menu do admin"
      class="m-0 ml-auto h-dvh max-h-none w-[min(20rem,88vw)] max-w-none border-l border-line bg-ink-deep text-paper backdrop:bg-ink-deep/80"
      @close="menuOpen = false"
      @click.self="closeMenu"
    >
      <div class="flex min-h-full flex-col gap-6 p-4 pb-[max(1rem,env(safe-area-inset-bottom))]">
        <div class="flex items-center justify-between gap-4">
          <p class="px-3 font-semibold">Menu</p>
          <button
            type="button"
            class="admin-button min-w-[var(--target-min)]"
            aria-label="Fechar menu"
            autofocus
            @click="closeMenu"
          >
            <AppIcon name="close" :size="18" />
          </button>
        </div>
        <AdminNav :user-name="session.user.value?.name" @navigate="closeMenu" @logout="logout" />
      </div>
    </dialog>

    <div class="min-w-0 flex-1">
      <main
        id="conteudo"
        ref="main"
        tabindex="-1"
        class="mx-auto max-w-6xl px-4 py-8 focus:outline-none lg:px-8"
      >
        <p v-if="error" role="alert" class="admin-alert mb-4">{{ error }}</p>
        <RouterView />
      </main>
    </div>
  </div>
</template>
