<script setup lang="ts">
import { computed } from 'vue'
import { useSeo } from '@/composables/useSeo'

const props = defineProps<{ title: string; error?: string; notice?: string; loading?: boolean }>()

const status = computed(() => (props.loading && !props.error ? 'Carregando…' : props.notice))

useSeo(() => ({
  title: `${props.title} · Admin`,
  description: 'Área administrativa da NextCore.',
  noindex: true,
}))
</script>

<template>
  <div class="flex flex-wrap items-center justify-between gap-4">
    <h1 class="text-2xl font-semibold tracking-tight sm:text-3xl">{{ title }}</h1>
    <slot name="actions" />
  </div>
  <p v-if="error" role="alert" class="admin-alert mt-4">{{ error }}</p>
  <!-- Always rendered so screen readers announce each change. -->
  <p role="status" :class="[status ? 'admin-notice mt-4' : 'sr-only']">{{ status }}</p>
  <div class="mt-6 space-y-6"><slot /></div>
</template>
