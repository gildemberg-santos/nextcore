<script setup lang="ts">
import type { Service } from '@/types/content'
import AppIcon from '@/components/ui/AppIcon.vue'

defineProps<{
  service: Service
}>()
</script>

<template>
  <RouterLink
    :to="`/solucoes/${service.slug}`"
    class="service-card group flex h-full flex-col rounded-[var(--radius-card)] p-6 md:p-7"
    :aria-label="`Explorar solução: ${service.title}`"
  >
    <div class="mb-8 flex items-start justify-between gap-4">
      <span
        class="inline-flex h-12 w-12 items-center justify-center rounded-xl border border-line bg-ink/60 text-electric-soft transition-colors duration-300 group-hover:border-electric-soft/40 group-hover:text-electric-pale"
      >
        <AppIcon :name="service.icon" :size="23" />
      </span>
      <span class="text-xs tracking-[0.16em] text-muted/80">{{ service.order }}</span>
    </div>

    <h3 class="text-[1.35rem] leading-tight font-semibold tracking-[-0.02em] text-paper">
      {{ service.title }}
    </h3>
    <p class="mt-3 flex-1 text-sm leading-relaxed text-muted">{{ service.summary }}</p>

    <span
      class="mt-8 inline-flex items-center gap-2 text-[0.6875rem] font-medium tracking-[0.16em] text-electric-pale uppercase"
    >
      Explorar
      <AppIcon name="arrow-up-right" :size="15" :stroke-width="1.8" class="service-card__arrow" />
    </span>
  </RouterLink>
</template>
