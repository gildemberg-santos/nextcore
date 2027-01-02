<script setup lang="ts">
import { nextTick, ref, watch } from 'vue'
import { RouterLink } from 'vue-router'
import { useConsent } from '@/composables/useConsent'
import { CONSENT_BANNER } from '@/data/privacy'

const { bannerOpen, reopened, choose } = useConsent()
const banner = ref<HTMLElement | null>(null)

watch(reopened, async (value) => {
  if (!value) return
  await nextTick()
  banner.value?.focus()
})
</script>

<template>
  <section
    v-if="bannerOpen"
    ref="banner"
    tabindex="-1"
    :aria-label="CONSENT_BANNER.label"
    class="fixed inset-x-3 bottom-3 z-40 mx-auto max-w-3xl rounded-2xl border border-line bg-ink-deep p-4 pb-[max(1rem,env(safe-area-inset-bottom))] shadow-2xl md:flex md:items-center md:gap-6 md:p-5"
  >
    <p class="text-sm leading-relaxed text-muted-strong">
      {{ CONSENT_BANNER.text }}
      <RouterLink
        to="/privacidade"
        class="inline-flex min-h-[var(--target-min)] items-center text-paper underline"
      >
        {{ CONSENT_BANNER.policyLink }}
      </RouterLink>
    </p>
    <div class="mt-3 grid shrink-0 grid-cols-2 gap-3 md:mt-0">
      <button type="button" class="admin-button" @click="choose('denied')">
        {{ CONSENT_BANNER.decline }}
      </button>
      <button type="button" class="admin-button" @click="choose('granted')">
        {{ CONSENT_BANNER.accept }}
      </button>
    </div>
  </section>
</template>
