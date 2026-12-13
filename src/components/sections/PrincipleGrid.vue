<script setup lang="ts">
import { PRINCIPLES } from '@/data/principles'
import RevealOnScroll from '@/components/shared/RevealOnScroll.vue'

withDefaults(
  defineProps<{
    items?: typeof PRINCIPLES
  }>(),
  { items: () => PRINCIPLES },
)
</script>

<template>
  <ul class="grid gap-x-8 gap-y-10 md:grid-cols-2 lg:grid-cols-4">
    <li v-for="(item, index) in items" :key="item.id">
      <RevealOnScroll :delay="index * 0.06">
        <div class="border-t border-ink/20 pt-5">
          <span class="text-xs font-medium tracking-[0.16em] text-electric">{{ item.order }}</span>
          <h3 class="mt-4 text-lg font-semibold tracking-[-0.02em] text-ink">{{ item.title }}</h3>
          <p class="mt-2 text-sm leading-relaxed text-ink/60">{{ item.description }}</p>
        </div>
      </RevealOnScroll>
    </li>
  </ul>
</template>
