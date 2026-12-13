<script setup lang="ts">
withDefaults(
  defineProps<{
    tone?: 'dark' | 'light' | 'electric'
  }>(),
  { tone: 'dark' },
)
</script>

<template>
  <span
    :class="[
      'inline-flex min-h-8 items-center gap-2 rounded-full border px-3 py-1 text-[0.6875rem] tracking-[0.14em] uppercase',
      tone === 'light' && 'border-ink/15 text-ink/70',
      tone === 'dark' && 'border-line text-muted-strong',
      tone === 'electric' && 'border-electric-soft/30 bg-electric/10 text-electric-pale',
    ]"
  >
    <slot />
  </span>
</template>
