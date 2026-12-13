<script setup lang="ts">
import { useSeo } from '@/composables/useSeo'
import { ABOUT } from '@/data/about'
import { BRAND_MEANING, PALETTE } from '@/data/brand'
import { SERVICES } from '@/data/services'
import { SITE } from '@/constants/site'
import { organizationNode } from '@/utils/jsonLd'
import { getAbsoluteSiteUrl, organizationId } from '@/utils/siteUrl'
import AppIcon from '@/components/ui/AppIcon.vue'
import BaseButton from '@/components/ui/BaseButton.vue'
import BaseContainer from '@/components/ui/BaseContainer.vue'
import BaseEyebrow from '@/components/ui/BaseEyebrow.vue'
import BaseHeading from '@/components/ui/BaseHeading.vue'
import PageHero from '@/components/ui/PageHero.vue'
import BrandMark from '@/components/shared/BrandMark.vue'
import CtaSection from '@/components/sections/CtaSection.vue'
import PrincipleGrid from '@/components/sections/PrincipleGrid.vue'

const aboutJsonLd = {
  '@context': 'https://schema.org',
  '@graph': [
    organizationNode(),
    {
      '@type': 'AboutPage',
      name: `Sobre — ${SITE.name}`,
      url: getAbsoluteSiteUrl('/sobre'),
      inLanguage: SITE.lang,
      mainEntity: { '@id': organizationId() },
    },
  ],
}

useSeo({
  title: 'Sobre',
  description:
    'Conheça a NextCore: uma software house que constrói a base tecnológica para o próximo passo dos negócios.',
  jsonLd: aboutJsonLd,
})
</script>

<template>
  <div>
    <PageHero
      :eyebrow="ABOUT.hero.eyebrow"
      :title="ABOUT.hero.title"
      :intro="ABOUT.hero.intro"
      title-id="titulo-sobre"
    >
      <template #actions>
        <BaseButton to="/contato">{{ ABOUT.hero.primaryCta }}</BaseButton>
        <BaseButton to="/solucoes" variant="secondary" icon="arrow-right">
          {{ ABOUT.hero.secondaryCta }}
        </BaseButton>
      </template>
    </PageHero>

    <section class="section-pad" aria-labelledby="titulo-marca">
      <BaseContainer>
        <div class="grid gap-12 lg:grid-cols-[0.9fr_1.1fr] lg:items-center lg:gap-20">
          <div
            class="relative aspect-square w-full max-w-[26rem] justify-self-start overflow-hidden rounded-[2rem] border border-line bg-gradient-to-br from-navy/50 via-ink-soft to-ink"
            aria-hidden="true"
          >
            <div class="bg-grid absolute inset-0 opacity-45" />
            <div
              class="absolute inset-0 bg-[radial-gradient(circle_at_50%_45%,rgba(11,99,246,0.36),transparent_62%)]"
            />
            <div class="absolute inset-0 grid place-items-center">
              <BrandMark :size="210" />
            </div>
            <div class="absolute inset-x-6 bottom-6 flex items-center justify-between">
              <span class="text-[0.625rem] tracking-[0.18em] text-muted uppercase">
                {{ ABOUT.story.caption }}
              </span>
              <span class="text-[0.625rem] tracking-[0.18em] text-electric-pale uppercase">
                {{ ABOUT.story.code }}
              </span>
            </div>
          </div>

          <div>
            <BaseEyebrow>{{ ABOUT.story.eyebrow }}</BaseEyebrow>
            <BaseHeading id="titulo-marca" class="max-w-[14ch]">
              {{ ABOUT.story.title }}
            </BaseHeading>
            <div
              class="mt-7 grid max-w-[56ch] gap-5 text-sm leading-relaxed text-muted md:text-base"
            >
              <p v-for="paragraph in ABOUT.story.paragraphs" :key="paragraph">
                {{ paragraph }}
              </p>
            </div>
          </div>
        </div>

        <div class="mt-16 grid gap-4 sm:grid-cols-2">
          <div
            v-for="pillar in BRAND_MEANING.pillars"
            :key="pillar.id"
            class="rounded-[var(--radius-card)] border border-line bg-ink-soft p-6 md:p-8"
          >
            <span class="text-[0.625rem] tracking-[0.2em] text-electric-pale uppercase">
              {{ pillar.label }}
            </span>
            <h3 class="mt-3 text-2xl font-semibold tracking-[-0.02em] text-paper">
              {{ pillar.title }}
            </h3>
            <p class="mt-3 max-w-[38ch] text-sm leading-relaxed text-muted">
              {{ pillar.description }}
            </p>
          </div>
        </div>
      </BaseContainer>
    </section>

    <section
      class="border-y border-line bg-ink-soft py-[var(--section-space)]"
      aria-labelledby="titulo-posicionamento"
    >
      <BaseContainer>
        <div class="grid gap-8 lg:grid-cols-[0.9fr_1.1fr] lg:items-end">
          <div>
            <BaseEyebrow>{{ ABOUT.positioning.eyebrow }}</BaseEyebrow>
            <BaseHeading id="titulo-posicionamento" class="max-w-[14ch]">
              {{ ABOUT.positioning.title }}
            </BaseHeading>
          </div>
          <p
            class="max-w-[48ch] text-sm leading-relaxed text-muted md:text-base lg:justify-self-end"
          >
            {{ ABOUT.positioning.intro }}
          </p>
        </div>

        <ul class="mt-12 grid gap-3 md:grid-cols-2">
          <li v-for="service in SERVICES" :key="service.id">
            <RouterLink
              :to="`/solucoes/${service.slug}`"
              class="group flex min-h-[4.5rem] items-center justify-between gap-6 rounded-xl border border-line bg-ink/40 px-5 py-4 transition-colors hover:border-electric-soft/40 hover:bg-electric/5"
            >
              <span class="flex items-center gap-4">
                <span class="text-[0.625rem] tracking-[0.16em] text-muted">{{
                  service.order
                }}</span>
                <span class="text-base font-medium text-paper">{{ service.title }}</span>
              </span>
              <AppIcon
                name="arrow-up-right"
                :size="17"
                class="text-muted transition-colors group-hover:text-electric-pale"
              />
            </RouterLink>
          </li>
        </ul>
      </BaseContainer>
    </section>

    <section class="light-section section-pad" aria-labelledby="titulo-principios-sobre">
      <BaseContainer>
        <div class="grid gap-8 lg:grid-cols-[0.9fr_1.1fr] lg:items-end">
          <div>
            <BaseEyebrow tone="light">{{ ABOUT.principles.eyebrow }}</BaseEyebrow>
            <BaseHeading id="titulo-principios-sobre" class="max-w-[12ch] text-ink">
              {{ ABOUT.principles.title }}
            </BaseHeading>
          </div>
          <p
            class="max-w-[48ch] text-sm leading-relaxed text-ink/60 md:text-base lg:justify-self-end"
          >
            {{ ABOUT.principles.intro }}
          </p>
        </div>
        <div class="mt-12 md:mt-16">
          <PrincipleGrid />
        </div>
      </BaseContainer>
    </section>

    <section class="section-pad" aria-labelledby="titulo-identidade">
      <BaseContainer>
        <div class="grid gap-12 lg:grid-cols-[1.05fr_0.95fr] lg:gap-20">
          <div>
            <BaseEyebrow>{{ ABOUT.identity.eyebrow }}</BaseEyebrow>
            <BaseHeading id="titulo-identidade" class="max-w-[13ch]">
              {{ ABOUT.identity.title }}
            </BaseHeading>
            <p class="mt-6 max-w-[52ch] text-sm leading-relaxed text-muted md:text-base">
              {{ ABOUT.identity.intro }}
            </p>

            <div class="mt-10 grid grid-cols-2 gap-3 sm:grid-cols-4">
              <div v-for="tone in PALETTE" :key="tone.id">
                <div
                  class="h-24 rounded-xl border"
                  :class="tone.onLight ? 'border-ink/15' : 'border-white/10'"
                  :style="{ backgroundColor: tone.hex }"
                />
                <p class="mt-3 text-sm font-medium text-paper">{{ tone.name }}</p>
                <code class="text-[0.6875rem] tracking-[0.08em] text-electric-pale">
                  {{ tone.hex }}
                </code>
                <p class="mt-1 text-xs leading-relaxed text-muted">{{ tone.meaning }}</p>
              </div>
            </div>
          </div>

          <div class="grid gap-4">
            <div class="rounded-[var(--radius-card)] border border-line bg-ink-soft p-6 md:p-8">
              <span class="text-[0.625rem] tracking-[0.18em] text-muted uppercase">
                {{ ABOUT.identity.typography.label }}
              </span>
              <p class="mt-5 text-6xl leading-none font-semibold tracking-[-0.05em]">Aa</p>
              <h3 class="mt-5 text-xl font-semibold text-paper">
                {{ ABOUT.identity.typography.name }}
              </h3>
              <p class="mt-2 text-sm leading-relaxed text-muted">
                {{ ABOUT.identity.typography.description }}
              </p>
              <p class="mt-6 text-xl leading-snug text-paper/80">
                {{ SITE.slogan }}
              </p>
            </div>

            <div
              class="flex items-center gap-5 rounded-[var(--radius-card)] border border-line p-6"
            >
              <BrandMark :size="92" />
              <div>
                <span class="text-[0.625rem] tracking-[0.18em] text-muted uppercase">
                  {{ ABOUT.identity.symbol.label }}
                </span>
                <h3 class="mt-2 text-xl font-semibold text-paper">
                  {{ ABOUT.identity.symbol.name }}
                </h3>
                <p class="mt-2 text-sm leading-relaxed text-muted">
                  {{ ABOUT.identity.symbol.description }}
                </p>
              </div>
            </div>
          </div>
        </div>
      </BaseContainer>
    </section>

    <CtaSection />
  </div>
</template>
