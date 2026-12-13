<script setup lang="ts">
import { computed } from 'vue'
import { useRoute } from 'vue-router'
import { useSeo } from '@/composables/useSeo'
import { getRelatedServices, getServiceBySlug } from '@/data/services'
import { SOLUTION_DETAIL } from '@/data/solutionDetail'
import { breadcrumbNode, organizationNode, serviceNode } from '@/utils/jsonLd'
import AppIcon from '@/components/ui/AppIcon.vue'
import BaseButton from '@/components/ui/BaseButton.vue'
import BaseContainer from '@/components/ui/BaseContainer.vue'
import BaseEyebrow from '@/components/ui/BaseEyebrow.vue'
import BaseHeading from '@/components/ui/BaseHeading.vue'
import NotFoundContent from '@/components/shared/NotFoundContent.vue'
import CtaSection from '@/components/sections/CtaSection.vue'
import ProcessTimeline from '@/components/sections/ProcessTimeline.vue'
import ServiceCard from '@/components/sections/ServiceCard.vue'

const route = useRoute()
const service = computed(() => getServiceBySlug(String(route.params.slug ?? '')))
const related = computed(() => (service.value ? getRelatedServices(service.value) : []))

const detailJsonLd = computed(() => {
  if (!service.value) return undefined
  return {
    '@context': 'https://schema.org',
    '@graph': [
      organizationNode(),
      serviceNode(service.value),
      breadcrumbNode([
        { name: 'Início', path: '/' },
        { name: 'Soluções', path: '/solucoes' },
        { name: service.value.title, path: `/solucoes/${service.value.slug}` },
      ]),
    ],
  }
})

useSeo(
  computed(() => {
    if (!service.value) {
      return {
        title: 'Solução não encontrada',
        description: 'A solução procurada não existe ou foi movida.',
        noindex: true,
      }
    }

    return {
      title: service.value.title,
      description: service.value.subtitle,
      jsonLd: detailJsonLd.value,
    }
  }),
)
</script>

<template>
  <NotFoundContent v-if="!service" />

  <div v-else>
    <section class="page-hero pt-8 pb-20 md:pb-28" :aria-labelledby="`titulo-${service.slug}`">
      <BaseContainer>
        <nav :aria-label="SOLUTION_DETAIL.breadcrumb.label">
          <ol class="flex flex-wrap items-center gap-2 text-xs text-muted">
            <li>
              <RouterLink
                to="/"
                class="inline-flex min-h-[var(--target-min)] items-center hover:text-paper"
              >
                {{ SOLUTION_DETAIL.breadcrumb.home }}
              </RouterLink>
            </li>
            <li aria-hidden="true" class="text-muted/50">/</li>
            <li>
              <RouterLink
                to="/solucoes"
                class="inline-flex min-h-[var(--target-min)] items-center hover:text-paper"
              >
                {{ SOLUTION_DETAIL.breadcrumb.solutions }}
              </RouterLink>
            </li>
            <li aria-hidden="true" class="text-muted/50">/</li>
            <li>
              <span aria-current="page" class="inline-flex min-h-[2rem] items-center text-paper/80">
                {{ service.title }}
              </span>
            </li>
          </ol>
        </nav>

        <div class="mt-10 grid gap-12 lg:grid-cols-[1.05fr_0.95fr] lg:items-end">
          <div>
            <BaseEyebrow
              >{{ service.order }} — {{ SOLUTION_DETAIL.hero.eyebrowSuffix }}</BaseEyebrow
            >
            <BaseHeading :id="`titulo-${service.slug}`" as="h1" variant="page" class="max-w-[14ch]">
              {{ service.title }}
            </BaseHeading>
            <p class="mt-6 max-w-[52ch] text-lg leading-relaxed text-muted">
              {{ service.subtitle }}
            </p>
            <div class="mt-8 flex flex-wrap items-center gap-3">
              <BaseButton to="/contato">{{ SOLUTION_DETAIL.hero.primaryCta }}</BaseButton>
              <BaseButton to="/solucoes" variant="secondary" icon="arrow-right">
                {{ SOLUTION_DETAIL.hero.secondaryCta }}
              </BaseButton>
            </div>
          </div>

          <div
            class="relative aspect-square w-full max-w-[24rem] justify-self-start overflow-hidden rounded-[2rem] border border-line bg-gradient-to-br from-navy/45 via-ink-soft to-ink lg:justify-self-end"
            aria-hidden="true"
          >
            <div class="bg-grid absolute inset-0 opacity-40" />
            <div
              class="absolute inset-0 bg-[radial-gradient(circle_at_50%_45%,rgba(11,99,246,0.3),transparent_60%)]"
            />
            <div class="absolute inset-0 grid place-items-center">
              <AppIcon
                :name="service.icon"
                :size="92"
                :stroke-width="1.1"
                class="text-electric-soft"
              />
            </div>
            <div class="absolute inset-x-6 bottom-6 flex items-center justify-between">
              <span class="text-[0.625rem] tracking-[0.18em] text-muted uppercase">
                {{ SOLUTION_DETAIL.hero.badge }} / {{ service.order }}
              </span>
              <span class="h-1.5 w-1.5 rounded-full bg-electric-soft" />
            </div>
          </div>
        </div>
      </BaseContainer>
    </section>

    <section class="section-pad" aria-labelledby="titulo-escopo">
      <BaseContainer>
        <div class="grid gap-14 lg:grid-cols-[0.95fr_1.05fr] lg:gap-20">
          <div>
            <BaseEyebrow>{{ SOLUTION_DETAIL.scope.eyebrow }}</BaseEyebrow>
            <BaseHeading id="titulo-escopo" class="max-w-[13ch]">
              {{ SOLUTION_DETAIL.scope.title }}
            </BaseHeading>
            <p class="mt-6 max-w-[50ch] text-sm leading-relaxed text-muted md:text-base">
              {{ service.description }}
            </p>

            <ul class="mt-8 grid gap-3">
              <li
                v-for="item in service.deliverables"
                :key="item"
                class="flex items-start gap-3 text-sm text-muted-strong"
              >
                <span
                  class="mt-0.5 inline-flex h-5 w-5 shrink-0 items-center justify-center rounded-full border border-electric-soft/30 bg-electric/10 text-electric-pale"
                >
                  <AppIcon name="check" :size="11" :stroke-width="2.2" />
                </span>
                {{ item }}
              </li>
            </ul>
          </div>

          <div class="lg:pt-14">
            <div class="rounded-[var(--radius-card)] border border-line bg-ink-soft p-6 md:p-8">
              <h2 class="text-xl font-semibold tracking-[-0.02em] text-paper">
                {{ SOLUTION_DETAIL.scope.fitTitle }}
              </h2>
              <ol class="mt-6 grid gap-5">
                <li v-for="(item, index) in service.fit" :key="item" class="flex gap-4">
                  <span class="text-[0.625rem] tracking-[0.16em] text-electric-soft">
                    0{{ index + 1 }}
                  </span>
                  <p class="text-sm leading-relaxed text-muted">{{ item }}</p>
                </li>
              </ol>
            </div>

            <div class="mt-4 rounded-[var(--radius-card)] border border-line p-6">
              <p class="text-sm leading-relaxed text-muted">
                {{ SOLUTION_DETAIL.scope.note }}
              </p>
              <RouterLink
                to="/contato"
                class="link-underline mt-4 inline-flex min-h-[var(--target-min)] items-center gap-2 text-sm text-electric-pale"
              >
                {{ SOLUTION_DETAIL.scope.linkLabel }}
                <AppIcon name="arrow-up-right" :size="15" />
              </RouterLink>
            </div>
          </div>
        </div>
      </BaseContainer>
    </section>

    <section
      class="border-y border-line bg-ink-soft py-[var(--section-space)]"
      aria-labelledby="titulo-processo-solucao"
    >
      <BaseContainer>
        <div class="grid gap-14 lg:grid-cols-[0.82fr_1.18fr] lg:gap-20">
          <div class="lg:sticky lg:top-32 lg:self-start">
            <BaseEyebrow>{{ SOLUTION_DETAIL.process.eyebrow }}</BaseEyebrow>
            <BaseHeading id="titulo-processo-solucao" class="max-w-[12ch]">
              {{ SOLUTION_DETAIL.process.title }}
            </BaseHeading>
            <p class="mt-6 max-w-[42ch] text-sm leading-relaxed text-muted md:text-base">
              {{ SOLUTION_DETAIL.process.intro }}
            </p>
          </div>
          <ProcessTimeline compact />
        </div>
      </BaseContainer>
    </section>

    <section v-if="related.length" class="section-pad" aria-labelledby="titulo-relacionadas">
      <BaseContainer>
        <div class="grid gap-8 lg:grid-cols-[0.9fr_1.1fr] lg:items-end">
          <div>
            <BaseEyebrow>{{ SOLUTION_DETAIL.related.eyebrow }}</BaseEyebrow>
            <BaseHeading id="titulo-relacionadas" class="max-w-[14ch]">
              {{ SOLUTION_DETAIL.related.title }}
            </BaseHeading>
          </div>
          <p
            class="max-w-[46ch] text-sm leading-relaxed text-muted md:text-base lg:justify-self-end"
          >
            {{ SOLUTION_DETAIL.related.intro }}
          </p>
        </div>

        <ul class="mt-12 grid gap-4 md:grid-cols-2 lg:grid-cols-3">
          <li v-for="item in related" :key="item.id" class="h-full">
            <ServiceCard :service="item" />
          </li>
        </ul>
      </BaseContainer>
    </section>

    <CtaSection />
  </div>
</template>
