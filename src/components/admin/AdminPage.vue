<script setup lang="ts">
import { useSeo } from '@/composables/useSeo'

const props = defineProps<{ title: string; error?: string; loading?: boolean }>()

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
  <p v-else-if="loading" role="status" class="mt-4 text-muted">Carregando…</p>
  <div class="mt-6 space-y-6"><slot /></div>
</template>
