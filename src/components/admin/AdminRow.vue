<script setup lang="ts">
defineProps<{ title: string; badge?: string; amount?: string; tone?: 'danger' | 'ok' }>()
</script>

<template>
  <li class="admin-card flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
    <div class="min-w-0">
      <p class="font-medium break-words">{{ title }}</p>
      <p class="text-sm break-words text-muted"><slot /></p>
    </div>
    <div class="flex flex-wrap items-center gap-2 sm:justify-end">
      <span v-if="badge" class="admin-badge" :class="[tone && `admin-badge--${tone}`]">
        {{ badge }}
      </span>
      <span v-if="amount" class="mr-2 font-semibold tabular-nums">{{ amount }}</span>
      <slot name="actions" />
    </div>
  </li>
</template>
