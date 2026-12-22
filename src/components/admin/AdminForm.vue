<script setup lang="ts">
import { onMounted, reactive, ref, useId } from 'vue'
import type { FormField, FormValues } from '@/types/admin'

const props = defineProps<{
  title: string
  fields: FormField[]
  initial: FormValues
  submit: (values: FormValues) => Promise<void>
}>()
const emit = defineEmits<{ cancel: [] }>()

const id = useId()
const values = reactive<FormValues>({ ...props.initial })
const error = ref('')
const saving = ref(false)
const heading = ref<HTMLElement | null>(null)

onMounted(() => heading.value?.focus())

async function onSubmit() {
  saving.value = true
  error.value = ''
  try {
    await props.submit({ ...values })
  } catch (cause) {
    error.value = cause instanceof Error ? cause.message : 'Erro inesperado.'
  } finally {
    saving.value = false
  }
}
</script>

<template>
  <section class="admin-card" :aria-labelledby="`${id}-heading`">
    <h2 :id="`${id}-heading`" ref="heading" tabindex="-1" class="text-lg font-semibold">
      {{ title }}
    </h2>
    <form class="mt-4 grid gap-4 sm:grid-cols-2" @submit.prevent="onSubmit">
      <div
        v-for="field in fields"
        :key="field.key"
        :class="[field.type === 'textarea' && 'sm:col-span-2']"
      >
        <label :for="`${id}-${field.key}`" class="field-label">{{ field.label }}</label>
        <select
          v-if="field.type === 'select'"
          :id="`${id}-${field.key}`"
          v-model="values[field.key]"
          class="admin-input"
          :required="field.required"
        >
          <option v-if="field.required" value="" disabled>Selecione</option>
          <option v-for="option in field.options" :key="option.value" :value="option.value">
            {{ option.label }}
          </option>
        </select>
        <textarea
          v-else-if="field.type === 'textarea'"
          :id="`${id}-${field.key}`"
          v-model="values[field.key]"
          class="admin-input"
          rows="3"
        />
        <input
          v-else
          :id="`${id}-${field.key}`"
          :value="values[field.key]"
          class="admin-input"
          :type="field.type === 'money' ? 'text' : field.type"
          :inputmode="field.type === 'money' ? 'decimal' : undefined"
          :required="field.required"
          :aria-describedby="field.hint ? `${id}-${field.key}-hint` : undefined"
          @input="values[field.key] = ($event.target as HTMLInputElement).value"
        />
        <p v-if="field.hint" :id="`${id}-${field.key}-hint`" class="mt-1 text-xs text-muted">
          {{ field.hint }}
        </p>
      </div>
      <p v-if="error" role="alert" class="admin-alert sm:col-span-2">{{ error }}</p>
      <div class="flex flex-wrap gap-3 sm:col-span-2">
        <button type="submit" class="admin-button admin-button--primary" :disabled="saving">
          {{ saving ? 'Salvando…' : 'Salvar' }}
        </button>
        <button type="button" class="admin-button" @click="emit('cancel')">Cancelar</button>
      </div>
    </form>
  </section>
</template>
