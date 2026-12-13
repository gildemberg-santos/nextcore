<script setup lang="ts">
import { computed } from 'vue'

type HeadingTag = 'h1' | 'h2' | 'h3' | 'p'
type HeadingVariant = 'display' | 'page' | 'section' | 'subsection' | 'card' | 'quote'

const props = withDefaults(
  defineProps<{
    as?: HeadingTag
    variant?: HeadingVariant
    muted?: boolean
    balance?: boolean
  }>(),
  {
    as: 'h2',
    variant: 'section',
    muted: false,
    balance: true,
  },
)

const variants: Record<HeadingVariant, string> = {
  display: 'text-[clamp(2.75rem,7.2vw,6.4rem)] leading-[0.98] font-semibold tracking-[-0.045em]',
  page: 'text-[clamp(2.5rem,6vw,5rem)] leading-[1.02] font-semibold tracking-[-0.04em]',
  section: 'text-[clamp(2rem,4.6vw,4rem)] leading-[1.06] font-semibold tracking-[-0.035em]',
  subsection: 'text-[clamp(1.5rem,3vw,2.5rem)] leading-[1.12] font-semibold tracking-[-0.03em]',
  card: 'text-[clamp(1.35rem,2vw,1.7rem)] leading-[1.18] font-semibold tracking-[-0.02em]',
  quote: 'text-[clamp(1.5rem,3.4vw,2.75rem)] leading-[1.25] font-medium tracking-[-0.025em]',
}

const classes = computed(() => [
  variants[props.variant],
  props.muted && 'text-muted',
  props.balance && 'text-balance',
])
</script>

<template>
  <component :is="as" :class="classes">
    <slot />
  </component>
</template>
