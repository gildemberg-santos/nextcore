import { onBeforeUnmount, onMounted, readonly, ref } from 'vue'

const QUERY = '(prefers-reduced-motion: reduce)'

export function useReducedMotion() {
  const reduced = ref(false)
  let mediaQuery: MediaQueryList | null = null

  const update = () => {
    reduced.value = mediaQuery?.matches ?? false
  }

  onMounted(() => {
    mediaQuery = window.matchMedia(QUERY)
    update()
    mediaQuery.addEventListener('change', update)
  })

  onBeforeUnmount(() => {
    mediaQuery?.removeEventListener('change', update)
  })

  return readonly(reduced)
}
