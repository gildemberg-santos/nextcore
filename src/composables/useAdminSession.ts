import { readonly, ref } from 'vue'
import type { AdminUser } from '@/types/admin'
import { api } from '@/utils/adminApi'

const user = ref<AdminUser | null>(null)

export function useAdminSession() {
  async function restore() {
    if (user.value) return true
    try {
      user.value = await api<AdminUser>('/auth/me')
      return true
    } catch {
      return false
    }
  }

  async function login(email: string, password: string) {
    user.value = await api<AdminUser>('/auth/login', 'POST', { email, password })
  }

  async function changePassword(currentPassword: string, newPassword: string) {
    await api('/auth/password', 'POST', { currentPassword, newPassword })
  }

  async function logout() {
    await api('/auth/logout', 'POST')
    user.value = null
  }

  function clear() {
    user.value = null
  }

  return { user: readonly(user), restore, login, logout, changePassword, clear }
}
