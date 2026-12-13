<script setup lang="ts">
import { reactive } from 'vue'
import { useSeo } from '@/composables/useSeo'
import { CONTACT, HAS_CONTACT, HAS_EMAIL } from '@/constants/site'
import { CONTACT_PAGE } from '@/data/contact'
import { SERVICES } from '@/data/services'
import { getContactLinks, getWhatsAppHref } from '@/utils/contact'
import { organizationNode } from '@/utils/jsonLd'
import { getAbsoluteSiteUrl, organizationId } from '@/utils/siteUrl'
import AppIcon from '@/components/ui/AppIcon.vue'
import BaseButton from '@/components/ui/BaseButton.vue'
import BaseContainer from '@/components/ui/BaseContainer.vue'
import BaseEyebrow from '@/components/ui/BaseEyebrow.vue'
import BaseHeading from '@/components/ui/BaseHeading.vue'
import PageHero from '@/components/ui/PageHero.vue'

const contactLinks = getContactLinks()
const whatsappHref = getWhatsAppHref()
const otherChannels = contactLinks.filter((item) => item.id !== 'whatsapp')

const form = reactive({
  name: '',
  email: '',
  company: '',
  service: '',
  message: '',
})

useSeo({
  title: 'Contato',
  description:
    'Fale com a NextCore. Conte o desafio e descubra como transformar a ideia em direção, estrutura e software.',
  jsonLd: {
    '@context': 'https://schema.org',
    '@graph': [
      organizationNode(),
      {
        '@type': 'ContactPage',
        name: 'Contato — NextCore',
        url: getAbsoluteSiteUrl('/contato'),
        inLanguage: 'pt-BR',
        mainEntity: { '@id': organizationId() },
      },
    ],
  },
})

function submitBriefing() {
  if (!HAS_EMAIL) return

  const subject = `Novo projeto — ${form.name || 'NextCore'}`
  const lines = [
    `Nome: ${form.name}`,
    `E-mail: ${form.email}`,
    form.company ? `Empresa: ${form.company}` : '',
    form.service ? `Solução de interesse: ${form.service}` : '',
    '',
    form.message,
  ].filter(Boolean)

  window.location.href = `mailto:${CONTACT.email}?subject=${encodeURIComponent(subject)}&body=${encodeURIComponent(lines.join('\n'))}`
}
</script>

<template>
  <div>
    <PageHero
      :eyebrow="CONTACT_PAGE.hero.eyebrow"
      :title="CONTACT_PAGE.hero.title"
      :intro="CONTACT_PAGE.hero.intro"
      title-id="titulo-contato"
    >
      <template #actions>
        <BaseButton :href="whatsappHref" external icon="whatsapp">
          {{ CONTACT_PAGE.whatsapp.cta }}
        </BaseButton>
        <BaseButton to="/solucoes" variant="secondary" icon="arrow-right">
          {{ CONTACT_PAGE.channels.linkLabel }}
        </BaseButton>
      </template>
    </PageHero>

    <section class="pb-[var(--section-space)]" aria-labelledby="titulo-proximo-passo">
      <BaseContainer>
        <div class="grid gap-12 lg:grid-cols-[0.9fr_1.1fr] lg:gap-20">
          <div>
            <BaseEyebrow>{{ CONTACT_PAGE.steps.eyebrow }}</BaseEyebrow>
            <BaseHeading id="titulo-proximo-passo" class="max-w-[12ch]">
              {{ CONTACT_PAGE.steps.title }}
            </BaseHeading>

            <ol class="mt-8 border-t border-line">
              <li
                v-for="step in CONTACT_PAGE.steps.items"
                :key="step.id"
                class="grid gap-2 border-b border-line py-5 sm:grid-cols-[3rem_minmax(0,1fr)] sm:gap-6"
              >
                <span class="text-xs tracking-[0.16em] text-electric-soft">{{ step.order }}</span>
                <div>
                  <h3 class="text-base font-semibold text-paper">{{ step.title }}</h3>
                  <p class="mt-2 max-w-[46ch] text-sm leading-relaxed text-muted">
                    {{ step.description }}
                  </p>
                </div>
              </li>
            </ol>

            <div class="mt-8 rounded-[var(--radius-card)] border border-line bg-ink-soft p-6">
              <h3 class="text-sm font-semibold tracking-[0.02em] text-paper">
                {{ CONTACT_PAGE.steps.tipsTitle }}
              </h3>
              <ul class="mt-4 grid gap-2.5">
                <li
                  v-for="tip in CONTACT_PAGE.steps.tips"
                  :key="tip"
                  class="flex items-start gap-2.5 text-sm leading-relaxed text-muted"
                >
                  <span class="mt-1.5 h-1 w-1 shrink-0 rotate-45 bg-electric-soft" />
                  {{ tip }}
                </li>
              </ul>
            </div>
          </div>

          <div class="lg:pt-4">
            <div
              v-if="HAS_EMAIL"
              class="rounded-[var(--radius-card)] border border-line bg-ink-soft p-6 md:p-8"
            >
              <BaseEyebrow :spacing="false">{{ CONTACT_PAGE.form.eyebrow }}</BaseEyebrow>
              <h2 class="mt-4 text-2xl font-semibold tracking-[-0.03em] text-paper">
                {{ CONTACT_PAGE.form.title }}
              </h2>
              <p class="mt-3 text-sm leading-relaxed text-muted">
                {{ CONTACT_PAGE.form.intro }}
              </p>

              <form class="mt-7 grid gap-5" @submit.prevent="submitBriefing">
                <div class="grid gap-5 sm:grid-cols-2">
                  <div>
                    <label for="contact-name" class="field-label">
                      {{ CONTACT_PAGE.form.fields.name.label }}
                    </label>
                    <input
                      id="contact-name"
                      v-model="form.name"
                      class="field-input"
                      type="text"
                      name="name"
                      autocomplete="name"
                      :placeholder="CONTACT_PAGE.form.fields.name.placeholder"
                      required
                    />
                  </div>
                  <div>
                    <label for="contact-email" class="field-label">
                      {{ CONTACT_PAGE.form.fields.email.label }}
                    </label>
                    <input
                      id="contact-email"
                      v-model="form.email"
                      class="field-input"
                      type="email"
                      name="email"
                      autocomplete="email"
                      :placeholder="CONTACT_PAGE.form.fields.email.placeholder"
                      required
                    />
                  </div>
                </div>

                <div>
                  <label for="contact-company" class="field-label">
                    {{ CONTACT_PAGE.form.fields.company.label }}
                  </label>
                  <input
                    id="contact-company"
                    v-model="form.company"
                    class="field-input"
                    type="text"
                    name="company"
                    autocomplete="organization"
                    :placeholder="CONTACT_PAGE.form.fields.company.placeholder"
                  />
                </div>

                <div>
                  <label for="contact-service" class="field-label">
                    {{ CONTACT_PAGE.form.fields.service.label }}
                  </label>
                  <select
                    id="contact-service"
                    v-model="form.service"
                    class="field-input"
                    name="service"
                  >
                    <option value="">{{ CONTACT_PAGE.form.fields.service.placeholder }}</option>
                    <option v-for="service in SERVICES" :key="service.id" :value="service.title">
                      {{ service.title }}
                    </option>
                  </select>
                </div>

                <div>
                  <label for="contact-message" class="field-label">
                    {{ CONTACT_PAGE.form.fields.message.label }}
                  </label>
                  <textarea
                    id="contact-message"
                    v-model="form.message"
                    class="field-input"
                    name="message"
                    rows="4"
                    :placeholder="CONTACT_PAGE.form.fields.message.placeholder"
                    required
                  />
                </div>

                <BaseButton type="submit" block icon="mail">
                  {{ CONTACT_PAGE.form.submit }}
                </BaseButton>
                <p class="text-xs leading-relaxed text-muted/80">
                  {{ CONTACT_PAGE.form.privacy }}
                </p>
              </form>
            </div>

            <div
              v-else-if="HAS_CONTACT"
              class="rounded-[var(--radius-card)] border border-line bg-ink-soft p-6 md:p-8"
            >
              <BaseEyebrow :spacing="false">{{ CONTACT_PAGE.whatsapp.eyebrow }}</BaseEyebrow>
              <h2 class="mt-4 text-2xl font-semibold tracking-[-0.03em] text-paper">
                {{ CONTACT_PAGE.whatsapp.title }}
              </h2>
              <p class="mt-3 max-w-[46ch] text-sm leading-relaxed text-muted">
                {{ CONTACT_PAGE.whatsapp.description }}
              </p>

              <BaseButton :href="whatsappHref" external icon="whatsapp" block class="mt-7">
                {{ CONTACT_PAGE.whatsapp.cta }}
              </BaseButton>

              <div v-if="otherChannels.length" class="mt-7 border-t border-line pt-6">
                <p class="text-[0.625rem] tracking-[0.18em] text-muted uppercase">
                  {{ CONTACT_PAGE.channels.eyebrow }}
                </p>
                <ul class="mt-4 grid gap-3">
                  <li v-for="item in otherChannels" :key="item.id">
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
              </div>

              <div class="mt-7 border-t border-line pt-6">
                <BaseButton to="/solucoes" variant="secondary" icon="arrow-right">
                  {{ CONTACT_PAGE.channels.linkLabel }}
                </BaseButton>
              </div>
            </div>

            <div
              v-else
              class="rounded-[var(--radius-card)] border border-line bg-ink-soft p-6 md:p-8"
            >
              <span
                class="inline-flex items-center gap-2 rounded-full border border-electric-soft/30 bg-electric/10 px-3 py-1 text-[0.625rem] tracking-[0.14em] text-electric-pale uppercase"
              >
                <span class="h-1.5 w-1.5 rounded-full bg-electric-soft" />
                {{ CONTACT_PAGE.launch.badge }}
              </span>
              <h2 class="mt-5 text-2xl font-semibold tracking-[-0.03em] text-paper">
                {{ CONTACT_PAGE.launch.title }}
              </h2>
              <p class="mt-3 max-w-[46ch] text-sm leading-relaxed text-muted">
                {{ CONTACT_PAGE.launch.description }}
              </p>

              <BaseButton to="/solucoes" variant="secondary" icon="arrow-right" class="mt-7">
                {{ CONTACT_PAGE.channels.linkLabel }}
              </BaseButton>
            </div>

            <div
              v-if="HAS_EMAIL && contactLinks.length"
              class="mt-4 rounded-[var(--radius-card)] border border-line p-6"
            >
              <p class="text-[0.625rem] tracking-[0.18em] text-muted uppercase">
                {{ CONTACT_PAGE.channels.eyebrow }}
              </p>
              <ul class="mt-4 grid gap-3">
                <li v-for="item in contactLinks" :key="item.id">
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
            </div>
          </div>
        </div>
      </BaseContainer>
    </section>

    <section
      class="border-y border-line bg-ink-soft py-[var(--section-space)]"
      aria-labelledby="titulo-faq"
    >
      <BaseContainer>
        <div class="grid gap-10 lg:grid-cols-[0.8fr_1.2fr] lg:gap-20">
          <div>
            <BaseEyebrow>{{ CONTACT_PAGE.faq.eyebrow }}</BaseEyebrow>
            <BaseHeading id="titulo-faq" class="max-w-[10ch]">
              {{ CONTACT_PAGE.faq.title }}
            </BaseHeading>
          </div>

          <div class="border-t border-line">
            <details
              v-for="item in CONTACT_PAGE.faq.items"
              :key="item.id"
              class="group border-b border-line py-5"
            >
              <summary
                class="flex cursor-pointer list-none items-center justify-between gap-4 text-base font-medium text-paper marker:content-none"
              >
                {{ item.question }}
                <span class="relative h-5 w-5 shrink-0" aria-hidden="true">
                  <span class="absolute top-1/2 left-0 h-px w-full bg-electric-soft" />
                  <span
                    class="absolute top-0 left-1/2 h-full w-px bg-electric-soft transition-transform duration-300 group-open:scale-y-0"
                  />
                </span>
              </summary>
              <p class="mt-3 max-w-[62ch] text-sm leading-relaxed text-muted">
                {{ item.answer }}
              </p>
            </details>
          </div>
        </div>
      </BaseContainer>
    </section>
  </div>
</template>
