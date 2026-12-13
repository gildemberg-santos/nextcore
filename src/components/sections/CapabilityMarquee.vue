<script setup lang="ts">
import { SERVICES } from '@/data/services'

const items = SERVICES.map((service) => service.title)
</script>

<template>
  <div class="marquee border-y border-line py-5 md:py-6" aria-hidden="true">
    <div class="marquee-track">
      <ul v-for="group in 2" :key="group" class="flex shrink-0 items-center">
        <li
          v-for="item in items"
          :key="`${group}-${item}`"
          class="flex items-center gap-8 pr-8 text-[0.6875rem] font-medium tracking-[0.18em] text-muted uppercase md:gap-10 md:pr-10"
        >
          <span>{{ item }}</span>
          <span class="h-1.5 w-1.5 rotate-45 bg-electric-soft/70" />
        </li>
      </ul>
    </div>
  </div>
</template>
