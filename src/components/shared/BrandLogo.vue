<script setup lang="ts">
import { computed } from 'vue'
import { RouterLink } from 'vue-router'
import BrandMark from './BrandMark.vue'

const props = withDefaults(
  defineProps<{
    size?: 'sm' | 'md' | 'lg'
    tone?: 'dark' | 'light'
    asLink?: boolean
  }>(),
  {
    size: 'md',
    tone: 'dark',
    asLink: true,
  },
)

const markSizes = { sm: 28, md: 36, lg: 48 }
const wordSizes = {
  sm: 'text-[1.0625rem]',
  md: 'text-[1.3rem]',
  lg: 'text-[1.75rem]',
}

const markSize = computed(() => markSizes[props.size])
const wordSize = computed(() => wordSizes[props.size])
const nextTone = computed(() => (props.tone === 'light' ? 'text-ink' : 'text-paper'))
const coreTone = computed(() => (props.tone === 'light' ? 'text-electric' : 'text-electric-soft'))
</script>

<template>
  <component
    :is="asLink ? RouterLink : 'div'"
    :to="asLink ? '/' : undefined"
    class="inline-flex min-h-[var(--target-min)] items-center gap-2.5 no-underline"
    :aria-label="asLink ? 'NextCore — página inicial' : undefined"
  >
    <BrandMark :size="markSize" />
    <span :class="['leading-none font-bold tracking-[-0.055em]', wordSize]">
      <span :class="nextTone">Next</span><span :class="coreTone">Core</span>
    </span>
  </component>
</template>
