<script setup lang="ts">
import { CTA } from '@/data/cta'
import BaseButton from '@/components/ui/BaseButton.vue'
import BaseContainer from '@/components/ui/BaseContainer.vue'
import BaseEyebrow from '@/components/ui/BaseEyebrow.vue'
import BaseHeading from '@/components/ui/BaseHeading.vue'
import BrandMark from '@/components/shared/BrandMark.vue'

withDefaults(
  defineProps<{
    title?: string
    description?: string
  }>(),
  {
    title: CTA.title,
    description: CTA.description,
  },
)
</script>

<template>
  <section class="cta-band section-pad" aria-labelledby="titulo-cta">
    <BaseContainer>
      <div class="relative grid items-end gap-10 lg:grid-cols-[minmax(0,1.35fr)_minmax(0,1fr)]">
        <div>
          <BaseEyebrow tone="on-blue">{{ CTA.eyebrow }}</BaseEyebrow>
          <BaseHeading id="titulo-cta" as="h2" variant="page" class="max-w-[17ch] text-white">
            {{ title }}
          </BaseHeading>
          <p class="mt-6 max-w-[50ch] text-base leading-relaxed text-white/90">
            {{ description }}
          </p>
        </div>

        <div class="flex flex-col items-start gap-5 lg:items-end">
          <BaseButton to="/contato" variant="light">{{ CTA.primaryCta }}</BaseButton>
          <RouterLink
            to="/solucoes"
            class="link-underline inline-flex min-h-[var(--target-min)] items-center text-sm text-white/90 hover:text-white"
          >
            {{ CTA.secondaryCta }}
          </RouterLink>
        </div>

        <BrandMark
          :size="230"
          class="pointer-events-none absolute -right-10 -bottom-24 hidden opacity-20 lg:block"
        />
      </div>
    </BaseContainer>
  </section>
</template>
