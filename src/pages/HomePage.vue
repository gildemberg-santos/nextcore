<script setup lang="ts">
import { useSeo } from '@/composables/useSeo'
import { BRAND_MEANING } from '@/data/brand'
import { HOME } from '@/data/home'
import { PROJECTS_COPY } from '@/data/projects'
import { SERVICES } from '@/data/services'
import { organizationNode, websiteNode } from '@/utils/jsonLd'
import { getAbsoluteSiteUrl } from '@/utils/siteUrl'
import AppIcon from '@/components/ui/AppIcon.vue'
import BaseBadge from '@/components/ui/BaseBadge.vue'
import BaseButton from '@/components/ui/BaseButton.vue'
import BaseContainer from '@/components/ui/BaseContainer.vue'
import BaseEyebrow from '@/components/ui/BaseEyebrow.vue'
import BaseHeading from '@/components/ui/BaseHeading.vue'
import CapabilityMarquee from '@/components/sections/CapabilityMarquee.vue'
import CtaSection from '@/components/sections/CtaSection.vue'
import HeroCore from '@/components/sections/HeroCore.vue'
import PrincipleGrid from '@/components/sections/PrincipleGrid.vue'
import ProcessTimeline from '@/components/sections/ProcessTimeline.vue'
import ProjectGrid from '@/components/sections/ProjectGrid.vue'
import ServiceGrid from '@/components/sections/ServiceGrid.vue'

const homeJsonLd = {
  '@context': 'https://schema.org',
  '@graph': [
    organizationNode(),
    websiteNode(),
    {
      '@type': 'ItemList',
      name: 'Soluções NextCore',
      itemListElement: SERVICES.map((service, index) => ({
        '@type': 'ListItem',
        position: index + 1,
        name: service.title,
        url: getAbsoluteSiteUrl(`/solucoes/${service.slug}`),
      })),
    },
  ],
}

useSeo({ jsonLd: homeJsonLd })
</script>

<template>
  <div>
    <section
      class="hero-shell relative pt-12 pb-16 md:pt-16 md:pb-20 lg:flex lg:min-h-[calc(100svh-var(--header-height))] lg:items-center lg:py-20"
      aria-labelledby="titulo-inicio"
    >
      <div
        class="bg-grid mask-radial pointer-events-none absolute inset-0 opacity-60"
        aria-hidden="true"
      />

      <BaseContainer class="relative">
        <div
          class="grid gap-16 lg:grid-cols-[minmax(0,1.12fr)_minmax(0,0.88fr)] lg:items-center lg:gap-10"
        >
          <div>
            <div class="flex flex-wrap items-center gap-3">
              <BaseBadge tone="electric">
                <span class="h-1.5 w-1.5 rounded-full bg-electric-soft" aria-hidden="true" />
                {{ HOME.hero.badge }}
              </BaseBadge>
              <span class="text-[0.625rem] tracking-[0.18em] text-muted uppercase">
                {{ HOME.hero.eyebrow }}
              </span>
            </div>

            <BaseHeading id="titulo-inicio" as="h1" variant="display" class="mt-8 max-w-[13ch]">
              <span
                v-for="(line, index) in HOME.hero.titleLines"
                :key="line.id"
                class="block"
                :class="line.tone === 'blue' ? 'text-gradient-blue' : 'text-paper'"
              >
                {{ line.text }}{{ index < HOME.hero.titleLines.length - 1 ? ' ' : '' }}
              </span>
            </BaseHeading>

            <p class="mt-8 max-w-[55ch] text-base leading-relaxed text-muted md:text-lg">
              {{ HOME.hero.intro }}
            </p>

            <div class="mt-9 flex flex-wrap items-center gap-3">
              <BaseButton to="/contato">{{ HOME.hero.primaryCta }}</BaseButton>
              <BaseButton to="/solucoes" variant="secondary" icon="arrow-right">
                {{ HOME.hero.secondaryCta }}
              </BaseButton>
            </div>

            <ul
              class="mt-12 flex flex-wrap items-center gap-x-5 gap-y-3 text-[0.625rem] tracking-[0.16em] text-muted uppercase"
            >
              <template v-for="(item, index) in HOME.hero.highlights" :key="item">
                <li
                  v-if="index > 0"
                  class="h-1 w-1 rotate-45 bg-electric-soft/60"
                  aria-hidden="true"
                />
                <li>{{ item }}</li>
              </template>
            </ul>
          </div>

          <div class="relative">
            <HeroCore />
            <p class="mt-8 text-center text-[0.5625rem] tracking-[0.22em] text-muted/80 uppercase">
              {{ HOME.hero.coreCaption }}
            </p>
          </div>
        </div>

        <div class="mt-16 hidden items-center gap-4 lg:flex" aria-hidden="true">
          <span class="h-10 w-px bg-gradient-to-b from-electric-soft to-transparent" />
          <span class="text-[0.5625rem] tracking-[0.22em] text-muted uppercase">
            {{ HOME.hero.scrollLabel }}
          </span>
        </div>
      </BaseContainer>
    </section>

    <CapabilityMarquee />

    <section id="solucoes" class="section-pad" aria-labelledby="titulo-solucoes">
      <BaseContainer>
        <div class="grid gap-8 lg:grid-cols-2 lg:items-end">
          <div>
            <BaseEyebrow>{{ HOME.solutions.eyebrow }}</BaseEyebrow>
            <BaseHeading id="titulo-solucoes" class="max-w-[15ch]">
              {{ HOME.solutions.title }}
            </BaseHeading>
          </div>
          <div class="lg:justify-self-end">
            <p class="max-w-[46ch] text-sm leading-relaxed text-muted md:text-base">
              {{ HOME.solutions.intro }}
            </p>
            <RouterLink
              to="/solucoes"
              class="link-underline mt-5 inline-flex min-h-[var(--target-min)] items-center gap-2 text-sm text-electric-pale"
            >
              {{ HOME.solutions.linkLabel }}
              <AppIcon name="arrow-right" :size="15" />
            </RouterLink>
          </div>
        </div>

        <div class="mt-12 md:mt-14">
          <ServiceGrid />
        </div>
      </BaseContainer>
    </section>

    <section
      class="relative overflow-hidden border-y border-white/10 bg-navy py-[var(--section-space)]"
      aria-labelledby="titulo-manifesto"
    >
      <div
        class="pointer-events-none absolute inset-0 bg-[radial-gradient(circle_at_20%_10%,rgba(11,99,246,0.38),transparent_42%)]"
        aria-hidden="true"
      />
      <div
        class="pointer-events-none absolute top-1/2 right-0 -translate-y-1/2 text-[clamp(14rem,32vw,30rem)] leading-none font-bold text-white/[0.035] select-none"
        aria-hidden="true"
      >
        N
      </div>

      <BaseContainer class="relative">
        <div class="grid gap-12 lg:grid-cols-[0.95fr_1.05fr] lg:gap-20">
          <div>
            <BaseEyebrow tone="on-blue">{{ BRAND_MEANING.eyebrow }}</BaseEyebrow>
            <BaseHeading id="titulo-manifesto" as="h2" class="max-w-[13ch] text-white">
              {{ BRAND_MEANING.titleParts.lead }}
              <span class="text-electric-pale"> {{ BRAND_MEANING.titleParts.accent }}</span>
            </BaseHeading>
          </div>

          <div class="grid gap-8">
            <p class="max-w-[54ch] text-base leading-relaxed text-white/75 md:text-lg">
              {{ BRAND_MEANING.intro }}
            </p>

            <div class="grid gap-4 sm:grid-cols-2">
              <div
                v-for="pillar in BRAND_MEANING.pillars"
                :key="pillar.id"
                class="rounded-[var(--radius-card)] border border-white/15 bg-white/[0.04] p-6 backdrop-blur-sm"
              >
                <span class="text-[0.625rem] tracking-[0.2em] text-electric-pale uppercase">
                  {{ pillar.label }}
                </span>
                <h3 class="mt-3 text-2xl font-semibold tracking-[-0.02em] text-white">
                  {{ pillar.title }}
                </h3>
                <p class="mt-3 text-sm leading-relaxed text-white/65">
                  {{ pillar.description }}
                </p>
              </div>
            </div>

            <RouterLink
              to="/sobre"
              class="link-underline inline-flex min-h-[var(--target-min)] w-fit items-center gap-2 text-sm text-white/80 hover:text-white"
            >
              {{ BRAND_MEANING.linkLabel }}
              <AppIcon name="arrow-right" :size="15" />
            </RouterLink>
          </div>
        </div>
      </BaseContainer>
    </section>

    <section id="processo" class="section-pad" aria-labelledby="titulo-processo">
      <BaseContainer>
        <div class="grid gap-14 lg:grid-cols-[0.82fr_1.18fr] lg:gap-20">
          <div class="lg:sticky lg:top-32 lg:self-start">
            <BaseEyebrow>{{ HOME.process.eyebrow }}</BaseEyebrow>
            <BaseHeading id="titulo-processo" class="max-w-[13ch]">
              {{ HOME.process.title }}
            </BaseHeading>
            <p class="mt-6 max-w-[42ch] text-sm leading-relaxed text-muted md:text-base">
              {{ HOME.process.intro }}
            </p>
            <BaseButton to="/contato" variant="secondary" class="mt-8">
              {{ HOME.process.cta }}
            </BaseButton>
          </div>

          <ProcessTimeline />
        </div>
      </BaseContainer>
    </section>

    <section class="light-section section-pad" aria-labelledby="titulo-principios">
      <BaseContainer>
        <div class="grid gap-8 lg:grid-cols-[0.9fr_1.1fr] lg:items-end">
          <div>
            <BaseEyebrow tone="light">{{ HOME.principles.eyebrow }}</BaseEyebrow>
            <BaseHeading id="titulo-principios" class="max-w-[11ch] text-ink">
              {{ HOME.principles.title }}
            </BaseHeading>
          </div>
          <p
            class="max-w-[48ch] text-sm leading-relaxed text-ink/60 md:text-base lg:justify-self-end"
          >
            {{ HOME.principles.intro }}
          </p>
        </div>

        <div class="mt-12 md:mt-16">
          <PrincipleGrid />
        </div>
      </BaseContainer>
    </section>

    <section id="projetos" class="section-pad" aria-labelledby="titulo-projetos-home">
      <BaseContainer>
        <div class="grid gap-8 lg:grid-cols-2 lg:items-end">
          <div>
            <BaseEyebrow>{{ PROJECTS_COPY.home.eyebrow }}</BaseEyebrow>
            <BaseHeading id="titulo-projetos-home" class="max-w-[15ch]">
              {{ PROJECTS_COPY.home.title }}
            </BaseHeading>
          </div>
          <div class="lg:justify-self-end">
            <p class="max-w-[46ch] text-sm leading-relaxed text-muted md:text-base">
              {{ PROJECTS_COPY.home.intro }}
            </p>
            <RouterLink
              to="/projetos"
              class="link-underline mt-5 inline-flex min-h-[var(--target-min)] items-center gap-2 text-sm text-electric-pale"
            >
              {{ PROJECTS_COPY.home.linkLabel }}
              <AppIcon name="arrow-right" :size="15" />
            </RouterLink>
          </div>
        </div>

        <div class="mt-12 md:mt-14">
          <ProjectGrid />
        </div>
      </BaseContainer>
    </section>

    <CtaSection />
  </div>
</template>
