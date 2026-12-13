<script setup lang="ts">
import { NOT_FOUND } from '@/data/notFound'
import BaseButton from '@/components/ui/BaseButton.vue'
import BaseContainer from '@/components/ui/BaseContainer.vue'
import BaseEyebrow from '@/components/ui/BaseEyebrow.vue'
import BaseHeading from '@/components/ui/BaseHeading.vue'
</script>

<template>
  <section class="page-hero flex min-h-[72svh] items-center py-20" aria-labelledby="titulo-404">
    <BaseContainer>
      <BaseEyebrow>{{ NOT_FOUND.eyebrow }}</BaseEyebrow>
      <BaseHeading id="titulo-404" as="h1" variant="display" class="max-w-[10ch]">
        {{ NOT_FOUND.title }}
      </BaseHeading>
      <p class="mt-7 max-w-[48ch] text-base leading-relaxed text-muted md:text-lg">
        {{ NOT_FOUND.intro }}
      </p>
      <div class="mt-9 flex flex-wrap items-center gap-3">
        <BaseButton to="/">{{ NOT_FOUND.primaryCta }}</BaseButton>
        <BaseButton to="/solucoes" variant="secondary" icon="arrow-right">
          {{ NOT_FOUND.secondaryCta }}
        </BaseButton>
      </div>
    </BaseContainer>
  </section>
</template>
