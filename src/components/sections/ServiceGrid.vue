<script setup lang="ts">
import { SERVICES } from '@/data/services'
import type { Service } from '@/types/content'
import RevealOnScroll from '@/components/shared/RevealOnScroll.vue'
import ServiceCard from './ServiceCard.vue'

withDefaults(
  defineProps<{
    services?: Service[]
  }>(),
  { services: () => SERVICES },
)
</script>

<template>
  <ul class="grid gap-4 md:grid-cols-2 lg:grid-cols-3">
    <li v-for="(service, index) in services" :key="service.id" class="h-full">
      <RevealOnScroll :delay="index * 0.05" class="h-full">
        <ServiceCard :service="service" />
      </RevealOnScroll>
    </li>
  </ul>
</template>
