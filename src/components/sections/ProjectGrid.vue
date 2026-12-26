<script setup lang="ts">
import { PROJECTS } from '@/data/projects'
import type { Project } from '@/types/content'
import RevealOnScroll from '@/components/shared/RevealOnScroll.vue'
import ProjectCard from './ProjectCard.vue'

withDefaults(
  defineProps<{
    projects?: Project[]
  }>(),
  { projects: () => PROJECTS },
)
</script>

<template>
  <ul class="grid gap-4 md:grid-cols-2 lg:grid-cols-3">
    <li v-for="(project, index) in projects" :key="project.id" class="h-full">
      <RevealOnScroll :delay="index * 0.05" class="h-full">
        <ProjectCard :project="project" />
      </RevealOnScroll>
    </li>
  </ul>
</template>
