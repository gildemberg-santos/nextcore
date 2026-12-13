<script setup lang="ts">
import { HOME } from '@/data/home'
import BrandMark from '@/components/shared/BrandMark.vue'

const chipVariants = ['a', 'b', 'c', 'd'] as const
</script>

<template>
  <div class="core-scene" aria-hidden="true">
    <div class="core-grid" />
    <div class="core-ring core-ring--outer" />
    <div class="core-ring core-ring--mid" />
    <div class="core-ring core-ring--inner" />
    <div class="core-crosshair" />
    <div class="core-orbit" />

    <div class="core-tile">
      <BrandMark :size="110" />
    </div>

    <span
      v-for="(chip, index) in HOME.hero.coreChips"
      :key="chip"
      :class="['core-chip', `core-chip--${chipVariants[index]}`]"
    >
      {{ chip }}
    </span>
  </div>
</template>
