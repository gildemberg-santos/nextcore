<script setup lang="ts">
import { nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { RouterLink, useRoute } from 'vue-router'
import { NAV_ITEMS, SITE } from '@/constants/site'
import { useBodyScrollLock } from '@/composables/useBodyScrollLock'
import { useScrolled } from '@/composables/useScrolled'
import type { NavItem } from '@/types/content'
import BrandLogo from '@/components/shared/BrandLogo.vue'
import AppIcon from '@/components/ui/AppIcon.vue'
import BaseButton from '@/components/ui/BaseButton.vue'
import BaseContainer from '@/components/ui/BaseContainer.vue'

const route = useRoute()
const scrolled = useScrolled(16)
const mobileOpen = ref(false)
const closeButton = ref<HTMLButtonElement | null>(null)
const menuButton = ref<HTMLButtonElement | null>(null)
const drawer = ref<HTMLElement | null>(null)

useBodyScrollLock(mobileOpen)

watch(
  () => route.fullPath,
  () => {
    mobileOpen.value = false
  },
)

watch(mobileOpen, async (open, wasOpen) => {
  if (open) {
    await nextTick()
    closeButton.value?.focus()
    return
  }
  if (wasOpen && !window.matchMedia('(min-width: 768px)').matches) menuButton.value?.focus()
})

const FOCUSABLE =
  'a[href], button:not([disabled]), input:not([disabled]), select:not([disabled]), textarea:not([disabled]), [tabindex]:not([tabindex="-1"])'

const onKeydown = (event: KeyboardEvent) => {
  if (event.key === 'Escape') {
    mobileOpen.value = false
    return
  }
  if (event.key !== 'Tab' || !drawer.value) return

  const focusable = Array.from(drawer.value.querySelectorAll<HTMLElement>(FOCUSABLE))
  if (!focusable.length) return

  const first = focusable[0]!
  const last = focusable[focusable.length - 1]!
  const active = document.activeElement

  if (event.shiftKey && (active === first || !drawer.value.contains(active))) {
    event.preventDefault()
    last.focus()
    return
  }
  if (!event.shiftKey && active === last) {
    event.preventDefault()
    first.focus()
  }
}

watch(mobileOpen, (open) => {
  if (open) document.addEventListener('keydown', onKeydown)
  else document.removeEventListener('keydown', onKeydown)
})

let desktopQuery: MediaQueryList | null = null

const closeOnDesktop = (event: MediaQueryListEvent) => {
  if (event.matches) mobileOpen.value = false
}

onMounted(() => {
  desktopQuery = window.matchMedia('(min-width: 768px)')
  desktopQuery.addEventListener('change', closeOnDesktop)
})

onBeforeUnmount(() => {
  desktopQuery?.removeEventListener('change', closeOnDesktop)
  document.removeEventListener('keydown', onKeydown)
})

function isActive(item: NavItem) {
  if (item.to === '/') return route.path === '/'
  return route.path === item.to || route.path.startsWith(`${item.to}/`)
}
</script>

<template>
  <header
    :class="[
      'sticky top-0 z-50 border-b transition-colors duration-300',
      scrolled || mobileOpen
        ? 'border-line bg-ink/85 backdrop-blur-xl'
        : 'border-transparent bg-transparent',
    ]"
  >
    <BaseContainer class="flex h-[var(--header-height)] items-center justify-between gap-4">
      <BrandLogo />

      <nav class="hidden items-center gap-1 md:flex" aria-label="Navegação principal">
        <RouterLink
          v-for="item in NAV_ITEMS"
          :key="item.to"
          :to="item.to"
          :aria-current="isActive(item) ? 'page' : undefined"
          :class="[
            'inline-flex min-h-[var(--target-min)] items-center rounded-full px-4 text-sm transition-colors',
            isActive(item)
              ? 'bg-paper/8 text-paper'
              : 'text-muted hover:bg-paper/5 hover:text-paper',
          ]"
        >
          {{ item.label }}
        </RouterLink>
      </nav>

      <div class="hidden md:block">
        <BaseButton to="/contato" class="px-5 py-2.5 text-[0.8125rem]">Iniciar projeto</BaseButton>
      </div>

      <button
        ref="menuButton"
        type="button"
        class="inline-flex min-h-[var(--target-min)] min-w-[var(--target-min)] items-center justify-center rounded-full border border-line text-paper md:hidden"
        aria-controls="site-nav-mobile"
        :aria-expanded="mobileOpen"
        :aria-label="mobileOpen ? 'Fechar menu' : 'Abrir menu'"
        @click="mobileOpen = !mobileOpen"
      >
        <AppIcon :name="mobileOpen ? 'close' : 'menu'" :size="20" />
      </button>
    </BaseContainer>

    <div
      :class="['fixed inset-0 z-[60] md:hidden', mobileOpen ? '' : 'pointer-events-none']"
      :aria-hidden="!mobileOpen"
      :inert="mobileOpen ? undefined : true"
    >
      <button
        type="button"
        tabindex="-1"
        aria-hidden="true"
        class="absolute inset-0 bg-ink-deep/80 backdrop-blur-sm transition-opacity duration-300"
        :class="mobileOpen ? 'opacity-100' : 'opacity-0'"
        @click="mobileOpen = false"
      />

      <aside
        id="site-nav-mobile"
        ref="drawer"
        role="dialog"
        aria-modal="true"
        aria-label="Menu de navegação"
        :class="[
          'absolute top-0 right-0 flex h-full w-[min(22rem,88vw)] flex-col overflow-y-auto overscroll-contain border-l border-line bg-ink-deep p-6 shadow-2xl transition-transform duration-300',
          mobileOpen ? 'translate-x-0' : 'translate-x-full',
        ]"
      >
        <div class="flex items-center justify-between gap-4">
          <BrandLogo size="sm" />
          <button
            ref="closeButton"
            type="button"
            class="inline-flex min-h-[var(--target-min)] min-w-[var(--target-min)] items-center justify-center rounded-full border border-line text-paper"
            aria-label="Fechar menu"
            @click="mobileOpen = false"
          >
            <AppIcon name="close" :size="20" />
          </button>
        </div>

        <nav class="mt-12 grid gap-1" aria-label="Navegação principal mobile">
          <RouterLink
            v-for="(item, index) in NAV_ITEMS"
            :key="item.to"
            :to="item.to"
            :aria-current="isActive(item) ? 'page' : undefined"
            :class="[
              'flex min-h-[3.5rem] items-center justify-between gap-4 border-b border-line/70 text-2xl font-medium tracking-[-0.02em] no-underline',
              isActive(item) ? 'text-electric-pale' : 'text-paper',
            ]"
            @click="mobileOpen = false"
          >
            <span>{{ item.label }}</span>
            <span class="text-[0.625rem] tracking-[0.16em] text-muted">0{{ index + 1 }}</span>
          </RouterLink>
        </nav>

        <div class="mt-auto pt-10">
          <BaseButton to="/contato" block @click="mobileOpen = false"> Iniciar projeto </BaseButton>
          <p class="mt-5 text-xs leading-relaxed text-muted">{{ SITE.slogan }}</p>
        </div>
      </aside>
    </div>
  </header>
</template>
