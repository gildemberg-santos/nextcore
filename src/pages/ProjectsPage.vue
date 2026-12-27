<script setup lang="ts">
import { useSeo } from '@/composables/useSeo'
import { PROJECTS, PROJECTS_COPY } from '@/data/projects'
import { organizationNode } from '@/utils/jsonLd'
import { getAbsoluteSiteUrl } from '@/utils/siteUrl'
import BaseButton from '@/components/ui/BaseButton.vue'
import BaseContainer from '@/components/ui/BaseContainer.vue'
import BaseEyebrow from '@/components/ui/BaseEyebrow.vue'
import BaseHeading from '@/components/ui/BaseHeading.vue'
import PageHero from '@/components/ui/PageHero.vue'
import CtaSection from '@/components/sections/CtaSection.vue'
import ProjectGrid from '@/components/sections/ProjectGrid.vue'

const projectsJsonLd = {
  '@context': 'https://schema.org',
  '@graph': [
    organizationNode(),
    {
      '@type': 'CollectionPage',
      name: 'Projetos NextCore',
      url: getAbsoluteSiteUrl('/projetos'),
      inLanguage: 'pt-BR',
      hasPart: PROJECTS.map((project) => ({
        '@type': 'SoftwareApplication',
        name: project.name,
        description: project.summary,
        applicationCategory: 'BusinessApplication',
        operatingSystem: 'Web',
        url: project.url,
      })),
    },
  ],
}

useSeo({
  title: 'Projetos',
  description:
    'Projetos publicados pela NextCore: Cardápio, Agenda, Oficina Mecânica, Brocados Lanches, Esquina da Panelada e o portfólio de Matheus Oliveira.',
  jsonLd: projectsJsonLd,
})
</script>

<template>
  <div>
    <PageHero
      :eyebrow="PROJECTS_COPY.hero.eyebrow"
      :title="PROJECTS_COPY.hero.title"
      :intro="PROJECTS_COPY.hero.intro"
      title-id="titulo-projetos"
    >
      <template #actions>
        <BaseButton to="/contato">{{ PROJECTS_COPY.hero.primaryCta }}</BaseButton>
        <BaseButton to="/solucoes" variant="secondary" icon="arrow-right">
          {{ PROJECTS_COPY.hero.secondaryCta }}
        </BaseButton>
      </template>
    </PageHero>

    <section class="section-pad" aria-labelledby="titulo-portfolio">
      <BaseContainer>
        <div class="grid gap-8 lg:grid-cols-[0.9fr_1.1fr] lg:items-end">
          <div>
            <BaseEyebrow>{{ PROJECTS_COPY.list.eyebrow }}</BaseEyebrow>
            <BaseHeading id="titulo-portfolio" class="max-w-[14ch]">
              {{ PROJECTS_COPY.list.title }}
            </BaseHeading>
          </div>
          <p
            class="max-w-[48ch] text-sm leading-relaxed text-muted md:text-base lg:justify-self-end"
          >
            {{ PROJECTS_COPY.list.intro }}
          </p>
        </div>

        <div class="mt-12 md:mt-14">
          <ProjectGrid />
        </div>
      </BaseContainer>
    </section>

    <CtaSection :title="PROJECTS_COPY.cta.title" :description="PROJECTS_COPY.cta.description" />
  </div>
</template>
