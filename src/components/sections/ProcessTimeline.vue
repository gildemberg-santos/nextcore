<script setup lang="ts">
import { PROCESS_STEPS } from '@/data/process'
import type { ProcessStep } from '@/types/content'

withDefaults(
  defineProps<{
    steps?: ProcessStep[]
    compact?: boolean
  }>(),
  {
    steps: () => PROCESS_STEPS,
    compact: false,
  },
)
</script>

<template>
  <ol class="border-t border-line">
    <li
      v-for="step in steps"
      :key="step.id"
      class="group grid gap-3 border-b border-line py-6 md:grid-cols-[4rem_minmax(0,1fr)] md:gap-8 md:py-7"
    >
      <span
        class="text-xs font-medium tracking-[0.16em] text-electric-soft/80 transition-colors group-hover:text-electric-pale"
      >
        {{ step.order }}
      </span>
      <div>
        <h3 class="text-xl font-semibold tracking-[-0.02em] text-paper md:text-2xl">
          {{ step.title }}
        </h3>
        <p class="mt-2 max-w-[56ch] text-sm leading-relaxed text-muted md:text-base">
          {{ step.description }}
        </p>
        <p v-if="!compact" class="mt-3 max-w-[60ch] text-sm leading-relaxed text-muted/75">
          {{ step.detail }}
        </p>
      </div>
    </li>
  </ol>
</template>
