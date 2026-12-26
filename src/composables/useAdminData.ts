import { nextTick, onMounted, ref, shallowRef } from 'vue'
import { useRouter } from 'vue-router'
import { useAdminSession } from './useAdminSession'
import { ApiError } from '@/utils/adminApi'

/**
 * Loads page data and turns API failures into a message or a redirect to login.
 * `notice` holds the last success message, announced by AdminPage.
 */
export function useAdminData<T>(load: () => Promise<T>) {
  const router = useRouter()
  const session = useAdminSession()
  const data = shallowRef<T | null>(null)
  const error = ref('')
  const notice = ref('')

  async function fail(cause: unknown) {
    if (cause instanceof ApiError && cause.status === 401) {
      session.clear()
      await router.push({ name: 'admin-login' })
      return
    }
    error.value = cause instanceof Error ? cause.message : 'Erro inesperado.'
  }

  async function reload() {
    error.value = ''
    notice.value = ''
    try {
      data.value = await load()
    } catch (cause) {
      await fail(cause)
    }
  }

  async function run(action: () => Promise<unknown>, message = '') {
    error.value = ''
    notice.value = ''
    try {
      await action()
    } catch (cause) {
      await fail(cause)
      return false
    }
    await reload()
    if (!error.value) notice.value = message
    await keepFocus()
    return true
  }

  /** The control that was clicked can disappear after a reload; move focus to the page instead. */
  async function keepFocus() {
    await nextTick()
    if (document.activeElement === document.body) {
      document.getElementById('conteudo')?.focus({ preventScroll: true })
    }
  }

  onMounted(reload)

  return { data, error, notice, reload, run }
}
