<script setup lang="ts">
import { RouterLink } from 'vue-router'
import { HAS_CONTACT, SITE } from '@/constants/site'
import { CONTACT_PAGE } from '@/data/contact'
import { FOOTER_COMPANY, FOOTER_COPY, FOOTER_SOLUTIONS } from '@/data/navigation'
import { useConsent } from '@/composables/useConsent'
import { getContactLinks } from '@/utils/contact'
import AppIcon from '@/components/ui/AppIcon.vue'
import BaseContainer from '@/components/ui/BaseContainer.vue'
import BaseEyebrow from '@/components/ui/BaseEyebrow.vue'
import BrandLogo from '@/components/shared/BrandLogo.vue'

const contactItems = getContactLinks()
const { reopen } = useConsent()
</script>

<template>
  <footer class="border-t border-line bg-ink-deep">
    <BaseContainer class="pt-16 pb-8">
      <div class="grid gap-12 lg:grid-cols-[1.3fr_0.9fr_0.7fr_1fr]">
        <div>
          <BrandLogo />
          <p class="mt-6 max-w-[28ch] text-lg leading-snug text-paper">
            {{ SITE.slogan }}
          </p>
          <p class="mt-4 max-w-[38ch] text-sm leading-relaxed text-muted">
            {{ FOOTER_COPY.intro }}
          </p>
          <span
            class="mt-6 inline-flex items-center gap-2 rounded-full border border-line px-3 py-1.5 text-[0.625rem] tracking-[0.14em] text-muted uppercase"
          >
            <span class="h-1.5 w-1.5 rounded-full bg-electric-soft" />
            {{ SITE.segment }}
          </span>
        </div>

        <nav aria-labelledby="footer-solucoes">
          <h2 id="footer-solucoes" class="text-[0.6875rem] tracking-[0.18em] text-muted uppercase">
            {{ FOOTER_COPY.solutionsTitle }}
          </h2>
          <ul class="mt-5 grid gap-2.5">
            <li v-for="item in FOOTER_SOLUTIONS" :key="item.to">
              <RouterLink
                :to="item.to"
                class="link-underline inline-flex min-h-[var(--target-min)] items-center text-sm text-muted-strong hover:text-paper"
              >
                {{ item.label }}
              </RouterLink>
            </li>
          </ul>
        </nav>

        <nav aria-labelledby="footer-empresa">
          <h2 id="footer-empresa" class="text-[0.6875rem] tracking-[0.18em] text-muted uppercase">
            {{ FOOTER_COPY.companyTitle }}
          </h2>
          <ul class="mt-5 grid gap-2.5">
            <li v-for="item in FOOTER_COMPANY" :key="item.to">
              <RouterLink
                :to="item.to"
                class="link-underline inline-flex min-h-[var(--target-min)] items-center text-sm text-muted-strong hover:text-paper"
              >
                {{ item.label }}
              </RouterLink>
            </li>
          </ul>
        </nav>

        <div>
          <BaseEyebrow :spacing="false">{{ FOOTER_COPY.contactTitle }}</BaseEyebrow>
          <template v-if="HAS_CONTACT">
            <ul class="mt-5 grid gap-3">
              <li v-for="item in contactItems" :key="item.id">
                <a
                  :href="item.href"
                  :target="item.external ? '_blank' : undefined"
                  :rel="item.external ? 'noopener noreferrer' : undefined"
                  class="inline-flex min-h-[var(--target-min)] items-center gap-2.5 text-sm text-muted-strong hover:text-paper"
                >
                  <AppIcon :name="item.icon" :size="16" />
                  {{ item.label }}
                  <span v-if="item.external" class="sr-only">(abre em nova aba)</span>
                </a>
              </li>
            </ul>
          </template>
          <template v-else>
            <div class="mt-5 rounded-xl border border-line bg-ink/50 p-4">
              <p class="text-sm font-medium text-paper">{{ CONTACT_PAGE.launch.title }}</p>
              <p class="mt-2 text-xs leading-relaxed text-muted">
                {{ CONTACT_PAGE.launch.description }}
              </p>
            </div>
          </template>
        </div>
      </div>

      <div
        class="mt-14 flex flex-col gap-4 border-t border-line pt-6 text-xs text-muted md:flex-row md:items-center md:justify-between"
      >
        <p>{{ SITE.copyright }}</p>
        <p class="flex flex-wrap items-center gap-x-4 gap-y-2">
          <RouterLink
            to="/privacidade"
            class="inline-flex min-h-[var(--target-min)] items-center text-muted-strong hover:text-paper"
          >
            {{ FOOTER_COPY.privacy }}
          </RouterLink>
          <button
            type="button"
            class="inline-flex min-h-[var(--target-min)] items-center text-muted-strong hover:text-paper"
            @click="reopen"
          >
            {{ FOOTER_COPY.cookies }}
          </button>
          <span>{{ FOOTER_COPY.madeWith }}</span>
          <a
            href="#topo"
            class="inline-flex min-h-[var(--target-min)] items-center gap-1.5 text-muted-strong hover:text-paper"
          >
            {{ FOOTER_COPY.backToTop }}
            <AppIcon name="arrow-up" :size="14" />
          </a>
        </p>
      </div>
    </BaseContainer>

    <div class="overflow-hidden px-[var(--page-gutter)]" aria-hidden="true">
      <p class="footer-wordmark text-paper/[0.055]">
        <span>Next</span><span class="text-electric/20">Core</span>
      </p>
    </div>
  </footer>
</template>
