<script setup lang="ts">
import { useSeo } from '@/composables/useSeo'
import NotFoundContent from '@/components/shared/NotFoundContent.vue'

useSeo({
  title: 'Página não encontrada',
  description: 'O endereço não existe ou foi movido.',
  noindex: true,
})
</script>

<template>
  <NotFoundContent />
</template>
