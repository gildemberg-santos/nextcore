<script setup lang="ts">
withDefaults(
  defineProps<{
    tone?: 'dark' | 'light' | 'on-blue'
    spacing?: boolean
  }>(),
  {
    tone: 'dark',
    spacing: true,
  },
)
</script>

<template>
  <p
    :class="[
      'flex items-center gap-3 text-[0.6875rem] font-medium tracking-[0.2em] uppercase',
      tone === 'light' && 'text-ink/60',
      tone === 'dark' && 'text-muted',
      tone === 'on-blue' && 'text-white/90',
      spacing && 'mb-5',
    ]"
  >
    <span
      :class="[
        'h-px w-7',
        tone === 'light' && 'bg-ink/25',
        tone === 'dark' && 'bg-electric-soft/60',
        tone === 'on-blue' && 'bg-white/60',
      ]"
      aria-hidden="true"
    />
    <slot />
  </p>
</template>
