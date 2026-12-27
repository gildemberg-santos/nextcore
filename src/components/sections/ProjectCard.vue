<script setup lang="ts">
import { PROJECT_KIND_LABEL, PROJECTS_COPY } from '@/data/projects'
import type { Project } from '@/types/content'
import AppIcon from '@/components/ui/AppIcon.vue'

defineProps<{
  project: Project
}>()
</script>

<template>
  <article class="service-card flex h-full flex-col rounded-[var(--radius-card)] p-6 md:p-7">
    <div class="mb-6 grid gap-3">
      <img
        v-for="image in [project.image, ...(project.extraImages ?? [])]"
        :key="image.base"
        :src="`${image.base}-640.webp`"
        :srcset="`${image.base}-640.webp 640w, ${image.base}-1280.webp 1280w`"
        sizes="(min-width: 1024px) 400px, (min-width: 768px) 45vw, 90vw"
        :width="PROJECTS_COPY.card.imageWidth"
        :height="PROJECTS_COPY.card.imageHeight"
        :alt="image.alt"
        loading="lazy"
        decoding="async"
        class="aspect-[8/5] w-full rounded-[calc(var(--radius-card)-0.5rem)] border border-line object-cover object-top"
      />
    </div>
    <div class="flex flex-wrap items-center justify-between gap-3">
      <span class="text-[0.625rem] tracking-[0.18em] text-electric-pale uppercase">
        {{ PROJECT_KIND_LABEL[project.kind] }}
      </span>
      <span class="text-xs tracking-[0.12em] text-muted/80">{{ project.category }}</span>
    </div>

    <h3 class="mt-6 text-[1.35rem] leading-tight font-semibold tracking-[-0.02em] text-paper">
      {{ project.name }}
    </h3>
    <p class="mt-3 text-sm leading-relaxed text-muted">{{ project.summary }}</p>

    <ul class="mt-6 grid gap-2.5">
      <li
        v-for="item in project.highlights"
        :key="item"
        class="flex gap-2.5 text-sm leading-relaxed text-muted-strong"
      >
        <AppIcon name="check" :size="16" class="mt-0.5 shrink-0 text-electric-soft" />
        {{ item }}
      </li>
    </ul>

    <div class="mt-auto pt-8">
      <p class="sr-only">{{ PROJECTS_COPY.card.stackLabel }}</p>
      <ul class="flex flex-wrap gap-2">
        <li
          v-for="tech in project.stack"
          :key="tech"
          class="rounded-full border border-line px-3 py-1 text-[0.6875rem] text-muted"
        >
          {{ tech }}
        </li>
      </ul>

      <a
        :href="project.url"
        target="_blank"
        rel="noopener noreferrer"
        class="link-underline mt-6 inline-flex min-h-[var(--target-min)] items-center gap-2 text-[0.6875rem] font-medium tracking-[0.16em] text-electric-pale uppercase"
      >
        {{ PROJECTS_COPY.card.visit }}
        <span class="sr-only">: {{ project.name }} (abre em nova aba)</span>
        <AppIcon name="arrow-up-right" :size="15" :stroke-width="1.8" />
      </a>
    </div>
  </article>
</template>
