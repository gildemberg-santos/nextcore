import { onBeforeUnmount, onMounted, readonly, ref } from 'vue'

export function useScrolled(threshold = 12) {
  const scrolled = ref(false)

  const update = () => {
    scrolled.value = window.scrollY > threshold
  }

  onMounted(() => {
    update()
    window.addEventListener('scroll', update, { passive: true })
  })

  onBeforeUnmount(() => {
    window.removeEventListener('scroll', update)
  })

  return readonly(scrolled)
}
