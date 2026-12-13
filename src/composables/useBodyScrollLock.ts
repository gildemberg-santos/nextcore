import { onBeforeUnmount, watch, type Ref } from 'vue'

export function useBodyScrollLock(locked: Ref<boolean>) {
  let previousOverflow = ''

  watch(
    locked,
    (value) => {
      if (value) {
        previousOverflow = document.body.style.overflow
        document.body.style.overflow = 'hidden'
        return
      }
      document.body.style.overflow = previousOverflow
    },
    { immediate: true },
  )

  onBeforeUnmount(() => {
    document.body.style.overflow = previousOverflow
  })
}
