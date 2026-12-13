<script setup lang="ts">
import { useId } from 'vue'
import BaseContainer from './BaseContainer.vue'
import BaseEyebrow from './BaseEyebrow.vue'
import BaseHeading from './BaseHeading.vue'

withDefaults(
  defineProps<{
    eyebrow: string
    title: string
    titleId?: string
    intro?: string
  }>(),
  {
    titleId: 'titulo-pagina',
    intro: undefined,
  },
)

const headingId = useId()
</script>

<template>
  <section class="page-hero pt-14 pb-20 md:pt-20 md:pb-28" :aria-labelledby="titleId">
    <BaseContainer>
      <BaseEyebrow>{{ eyebrow }}</BaseEyebrow>
      <BaseHeading
        :id="titleId"
        as="h1"
        variant="page"
        class="max-w-[19ch] text-paper"
        :aria-describedby="intro ? `${headingId}-intro` : undefined"
      >
        {{ title }}
      </BaseHeading>
      <p
        v-if="intro"
        :id="`${headingId}-intro`"
        class="mt-7 max-w-[58ch] text-base leading-relaxed text-muted md:text-lg"
      >
        {{ intro }}
      </p>
      <div v-if="$slots.actions" class="mt-9 flex flex-wrap items-center gap-3">
        <slot name="actions" />
      </div>
    </BaseContainer>
  </section>
</template>
