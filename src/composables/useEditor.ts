import { ref, type Ref } from 'vue'
import type { FormField, FormValues } from '@/types/admin'
import { api } from '@/utils/adminApi'
import { moneyInput, parseMoney } from '@/utils/format'

type Identified = { id: string }

type AdminState = {
  error: Ref<string>
  notice: Ref<string>
  run: (action: () => Promise<unknown>, message?: string) => Promise<boolean>
  reload: () => Promise<void>
}

/** Create, edit and delete state for one resource. */
export function useEditor(
  path: string,
  fields: () => FormField[],
  defaults: () => FormValues,
  { error, notice, run, reload }: AdminState,
) {
  const editing = ref<{ id: string; values: FormValues } | null>(null)

  function create() {
    editing.value = { id: '', values: defaults() }
  }

  function edit(item: Identified) {
    const source = item as unknown as Record<string, string | number>
    const values: FormValues = {}
    for (const field of fields()) {
      const value = source[field.key] ?? ''
      values[field.key] = field.type === 'money' ? moneyInput(Number(value)) : String(value)
    }
    editing.value = { id: item.id, values }
  }

  async function submit(values: FormValues) {
    const body: Record<string, string | number> = {}
    for (const field of fields()) {
      const value = values[field.key] ?? ''
      if (field.type === 'money') {
        const cents = parseMoney(value)
        if (cents === null) throw new Error(`${field.label}: use um valor como 1.500,00.`)
        body[field.key] = cents
      } else {
        body[field.key] = field.type === 'number' ? Number(value) : value
      }
    }
    const id = editing.value?.id
    await api(id ? `${path}/${id}` : path, id ? 'PUT' : 'POST', body)
    editing.value = null
    await reload()
    if (!error.value) notice.value = id ? 'Alterações salvas.' : 'Cadastro criado.'
  }

  async function remove(item: Identified, name: string) {
    if (!window.confirm(`Excluir “${name}”?`)) return
    await run(() => api(`${path}/${item.id}`, 'DELETE'), `“${name}” excluído.`)
  }

  return { editing, create, edit, submit, remove }
}
