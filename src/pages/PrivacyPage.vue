<script setup lang="ts">
import BaseContainer from '@/components/ui/BaseContainer.vue'
import PageHero from '@/components/ui/PageHero.vue'
import { useConsent } from '@/composables/useConsent'
import { useSeo } from '@/composables/useSeo'
import { PRIVACY_PAGE, PRIVACY_SECTIONS } from '@/data/privacy'
import PAGE_SEO from '@/data/seo.json'
import { getContactLinks } from '@/utils/contact'

useSeo({ ...PAGE_SEO['/privacidade'] })

const { reopen } = useConsent()
const contactLinks = getContactLinks()
</script>

<template>
  <div>
    <PageHero
      :eyebrow="PRIVACY_PAGE.hero.eyebrow"
      :title="PRIVACY_PAGE.hero.title"
      :intro="PRIVACY_PAGE.hero.intro"
      title-id="titulo-privacidade"
    />
    <div class="section-pad">
      <BaseContainer>
        <div class="max-w-[68ch] space-y-10">
          <p class="text-sm text-muted">{{ PRIVACY_PAGE.updatedAt }}</p>
          <section v-for="section in PRIVACY_SECTIONS" :key="section.title">
            <h2 class="text-xl font-semibold">{{ section.title }}</h2>
            <p
              v-for="paragraph in section.paragraphs"
              :key="paragraph"
              class="mt-3 leading-relaxed text-muted-strong"
            >
              {{ paragraph }}
            </p>
            <ul v-if="section.items" class="mt-3 list-disc space-y-1 pl-5 text-muted-strong">
              <li v-for="item in section.items" :key="item">{{ item }}</li>
            </ul>
          </section>
          <button type="button" class="admin-button" @click="reopen">
            {{ PRIVACY_PAGE.preferences }}
          </button>
          <section>
            <h2 class="text-xl font-semibold">{{ PRIVACY_PAGE.contactTitle }}</h2>
            <p class="mt-3 leading-relaxed text-muted-strong">{{ PRIVACY_PAGE.contactIntro }}</p>
            <ul class="mt-2">
              <li v-for="link in contactLinks" :key="link.id">
                <a
                  :href="link.href"
                  :target="link.external ? '_blank' : undefined"
                  :rel="link.external ? 'noopener noreferrer' : undefined"
                  class="inline-flex min-h-[var(--target-min)] items-center break-all underline"
                >
                  {{ link.label }}
                  <span v-if="link.external" class="sr-only">(abre em nova aba)</span>
                </a>
              </li>
            </ul>
          </section>
        </div>
      </BaseContainer>
    </div>
  </div>
</template>
