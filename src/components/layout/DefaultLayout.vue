<script setup lang="ts">
import { nextTick, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import AppFooter from './AppFooter.vue'
import AppHeader from './AppHeader.vue'
import CookieBanner from './CookieBanner.vue'
import SkipLink from '@/components/shared/SkipLink.vue'

const route = useRoute()
const main = ref<HTMLElement | null>(null)

watch(
  () => route.fullPath,
  async (_to, from) => {
    if (!from) return
    await nextTick()
    main.value?.focus({ preventScroll: true })
  },
)
</script>

<template>
  <div id="topo" class="min-h-screen bg-ink text-paper">
    <SkipLink />
    <AppHeader />
    <main id="conteudo" ref="main" tabindex="-1" class="focus:outline-none">
      <RouterView />
    </main>
    <AppFooter />
    <CookieBanner />
  </div>
</template>
