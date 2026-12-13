<script setup lang="ts">
import { useSeo } from '@/composables/useSeo'
import { SERVICES } from '@/data/services'
import { SOLUTIONS_PAGE } from '@/data/solutionsPage'
import { organizationNode, serviceNode } from '@/utils/jsonLd'
import { getAbsoluteSiteUrl } from '@/utils/siteUrl'
import BaseButton from '@/components/ui/BaseButton.vue'
import BaseContainer from '@/components/ui/BaseContainer.vue'
import BaseEyebrow from '@/components/ui/BaseEyebrow.vue'
import BaseHeading from '@/components/ui/BaseHeading.vue'
import PageHero from '@/components/ui/PageHero.vue'
import CtaSection from '@/components/sections/CtaSection.vue'
import ProcessTimeline from '@/components/sections/ProcessTimeline.vue'
import ServiceGrid from '@/components/sections/ServiceGrid.vue'

const solutionsJsonLd = {
  '@context': 'https://schema.org',
  '@graph': [
    organizationNode(),
    {
      '@type': 'CollectionPage',
      name: 'Soluções NextCore',
      url: getAbsoluteSiteUrl('/solucoes'),
      inLanguage: 'pt-BR',
      hasPart: SERVICES.map(serviceNode),
    },
  ],
}

useSeo({
  title: 'Soluções',
  description:
    'Sistemas personalizados, plataformas de gestão, desenvolvimento web e APIs, integrações, automações e inteligência artificial.',
  jsonLd: solutionsJsonLd,
})
</script>

<template>
  <div>
    <PageHero
      :eyebrow="SOLUTIONS_PAGE.hero.eyebrow"
      :title="SOLUTIONS_PAGE.hero.title"
      :intro="SOLUTIONS_PAGE.hero.intro"
      title-id="titulo-solucoes"
    >
      <template #actions>
        <BaseButton to="/contato">{{ SOLUTIONS_PAGE.hero.primaryCta }}</BaseButton>
        <BaseButton to="/sobre" variant="secondary" icon="arrow-right">
          {{ SOLUTIONS_PAGE.hero.secondaryCta }}
        </BaseButton>
      </template>
    </PageHero>

    <section class="section-pad" aria-labelledby="titulo-frentes">
      <BaseContainer>
        <div class="grid gap-8 lg:grid-cols-[0.9fr_1.1fr] lg:items-end">
          <div>
            <BaseEyebrow>{{ SOLUTIONS_PAGE.fronts.eyebrow }}</BaseEyebrow>
            <BaseHeading id="titulo-frentes" class="max-w-[14ch]">
              {{ SOLUTIONS_PAGE.fronts.title }}
            </BaseHeading>
          </div>
          <p
            class="max-w-[48ch] text-sm leading-relaxed text-muted md:text-base lg:justify-self-end"
          >
            {{ SOLUTIONS_PAGE.fronts.intro }}
          </p>
        </div>

        <div class="mt-12 md:mt-14">
          <ServiceGrid />
        </div>
      </BaseContainer>
    </section>

    <section
      class="relative overflow-hidden border-y border-line bg-ink-soft py-[var(--section-space)]"
      aria-labelledby="titulo-como-conduzimos"
    >
      <div
        class="pointer-events-none absolute inset-0 bg-[radial-gradient(circle_at_90%_10%,rgba(11,99,246,0.16),transparent_38%)]"
        aria-hidden="true"
      />
      <BaseContainer class="relative">
        <div class="grid gap-14 lg:grid-cols-[0.82fr_1.18fr] lg:gap-20">
          <div class="lg:sticky lg:top-32 lg:self-start">
            <BaseEyebrow>{{ SOLUTIONS_PAGE.process.eyebrow }}</BaseEyebrow>
            <BaseHeading id="titulo-como-conduzimos" class="max-w-[12ch]">
              {{ SOLUTIONS_PAGE.process.title }}
            </BaseHeading>
            <p class="mt-6 max-w-[42ch] text-sm leading-relaxed text-muted md:text-base">
              {{ SOLUTIONS_PAGE.process.intro }}
            </p>
          </div>

          <ProcessTimeline compact />
        </div>
      </BaseContainer>
    </section>

    <CtaSection :title="SOLUTIONS_PAGE.cta.title" :description="SOLUTIONS_PAGE.cta.description" />
  </div>
</template>
