<script setup lang="ts">
import { computed } from 'vue'
import { RouterLink, type RouteLocationRaw } from 'vue-router'
import type { IconName } from '@/types/icons'
import AppIcon from './AppIcon.vue'

type Variant = 'primary' | 'secondary' | 'ghost' | 'inverse' | 'light' | 'outline-dark'

const props = withDefaults(
  defineProps<{
    variant?: Variant
    to?: RouteLocationRaw
    href?: string
    external?: boolean
    type?: 'button' | 'submit'
    disabled?: boolean
    icon?: IconName | null
    arrow?: boolean
    block?: boolean
  }>(),
  {
    variant: 'primary',
    to: undefined,
    href: undefined,
    type: 'button',
    icon: 'arrow-up-right',
    arrow: true,
    block: false,
  },
)

const variants: Record<Variant, string> = {
  primary:
    'bg-electric text-white shadow-[0_0_2.5rem_rgba(11,99,246,0.28)] hover:bg-electric-soft hover:shadow-[0_0_3rem_rgba(77,141,255,0.4)]',
  secondary:
    'border border-paper/25 bg-transparent text-paper hover:border-electric-soft/70 hover:text-electric-pale',
  ghost: 'bg-transparent text-paper hover:text-electric-pale',
  inverse: 'bg-paper text-ink hover:bg-white',
  light: 'bg-white text-ink hover:bg-paper',
  'outline-dark': 'border border-ink/20 bg-transparent text-ink hover:border-ink',
}

const classes = computed(() => [
  'inline-flex min-h-[var(--target-min)] items-center justify-center gap-2 rounded-full px-6 py-3 text-sm font-medium no-underline transition duration-300 disabled:pointer-events-none disabled:opacity-45',
  variants[props.variant],
  props.block && 'w-full',
])

const componentType = computed(() => {
  if (props.to) return RouterLink
  if (props.href) return 'a'
  return 'button'
})

const linkAttrs = computed(() => {
  if (props.to) return { to: props.to }
  if (props.href) {
    return {
      href: props.href,
      target: props.external ? '_blank' : undefined,
      rel: props.external ? 'noopener noreferrer' : undefined,
    }
  }
  return { type: props.type, disabled: props.disabled }
})
</script>

<template>
  <component :is="componentType" v-bind="linkAttrs" :class="classes">
    <slot />
    <span v-if="external && href" class="sr-only">(abre em nova aba)</span>
    <AppIcon v-if="arrow && icon" :name="icon" :size="17" :stroke-width="1.8" class="shrink-0" />
  </component>
</template>
