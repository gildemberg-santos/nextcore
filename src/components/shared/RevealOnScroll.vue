<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { useReducedMotion } from '@/composables/useReducedMotion'

const props = withDefaults(
  defineProps<{
    delay?: number
    distance?: number
  }>(),
  {
    delay: 0,
    distance: 24,
  },
)

const root = ref<HTMLElement | null>(null)
const visible = ref(false)
const reduced = useReducedMotion()
let observer: IntersectionObserver | null = null

onMounted(() => {
  if (reduced.value || typeof IntersectionObserver === 'undefined') {
    visible.value = true
    return
  }

  observer = new IntersectionObserver(
    ([entry]) => {
      if (entry?.isIntersecting) {
        visible.value = true
        observer?.disconnect()
      }
    },
    { rootMargin: '0px 0px -80px 0px' },
  )

  if (root.value) observer.observe(root.value)
})

onBeforeUnmount(() => {
  observer?.disconnect()
})

const style = computed(() => {
  if (reduced.value) return undefined
  return {
    opacity: visible.value ? 1 : 0,
    transform: visible.value ? 'none' : `translateY(${props.distance}px)`,
    transition: `opacity 0.65s cubic-bezier(0.22, 1, 0.36, 1) ${props.delay}s, transform 0.65s cubic-bezier(0.22, 1, 0.36, 1) ${props.delay}s`,
  }
})
</script>

<template>
  <div ref="root" :style="style">
    <slot />
  </div>
</template>
