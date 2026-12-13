<script setup lang="ts">
withDefaults(
  defineProps<{
    as?: 'div' | 'section' | 'header' | 'footer' | 'nav'
  }>(),
  { as: 'div' },
)
</script>

<template>
  <component :is="as" class="mx-auto w-full max-w-[var(--content-max)] px-[var(--page-gutter)]">
    <slot />
  </component>
</template>
