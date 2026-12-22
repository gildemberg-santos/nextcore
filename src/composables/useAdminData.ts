import { onMounted, ref, shallowRef } from 'vue'
import { useRouter } from 'vue-router'
import { useAdminSession } from './useAdminSession'
import { ApiError } from '@/utils/adminApi'

/** Loads page data and turns API failures into a message or a redirect to login. */
export function useAdminData<T>(load: () => Promise<T>) {
  const router = useRouter()
  const session = useAdminSession()
  const data = shallowRef<T | null>(null)
  const error = ref('')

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
    try {
      data.value = await load()
    } catch (cause) {
      await fail(cause)
    }
  }

  async function run(action: () => Promise<unknown>) {
    error.value = ''
    try {
      await action()
    } catch (cause) {
      await fail(cause)
      return false
    }
    await reload()
    return true
  }

  onMounted(reload)

  return { data, error, reload, run }
}
