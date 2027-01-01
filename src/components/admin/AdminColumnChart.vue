<script setup lang="ts">
import { computed, ref } from 'vue'
import { formatMoney, formatMonth, formatMonthShort } from '@/utils/format'

type Series = { label: string; color: string; values: number[] }

const props = defineProps<{
  title: string
  months: string[]
  series: Series[]
  emptyText: string
  note?: string
  /** Read out the last month, not the first, while nothing is pointed at. */
  latestFirst?: boolean
}>()

const id = computed(() => `chart-${props.title.toLowerCase().replace(/\W+/g, '-')}`)
const values = computed(() => props.series.flatMap((s) => s.values))
const isEmpty = computed(() => values.value.every((v) => v === 0))
const top = computed(() => Math.max(0, ...values.value))
const span = computed(() => top.value - Math.min(0, ...values.value) || 1)
const zero = computed(() => (top.value / span.value) * 100)

function barStyle(value: number, color: string) {
  const height = (Math.abs(value) / span.value) * 100
  return {
    top: `${value >= 0 ? zero.value - height : zero.value}%`,
    height: `${height}%`,
    backgroundColor: color,
  }
}

const active = ref<number | null>(null)

const shown = computed(() => active.value ?? (props.latestFirst ? props.months.length - 1 : 0))

function describe(index: number) {
  const parts = props.series.map((s) => `${s.label} ${formatMoney(s.values[index] ?? 0)}`)
  return `${formatMonth(props.months[index] ?? '')}: ${parts.join(', ')}`
}
</script>

<template>
  <section class="admin-card min-w-0" :aria-labelledby="id">
    <h2 :id="id" class="text-lg font-semibold">{{ title }}</h2>
    <p v-if="note" class="text-sm text-muted">{{ note }}</p>
    <p v-if="isEmpty" class="mt-3 text-muted">{{ emptyText }}</p>
    <template v-else>
      <ul v-if="series.length > 1" class="mt-2 flex flex-wrap gap-4 text-sm text-muted-strong">
        <li v-for="s in series" :key="s.label" class="flex items-center gap-2">
          <span
            class="size-3 rounded-sm"
            :style="{ backgroundColor: s.color }"
            aria-hidden="true"
          />
          {{ s.label }}
        </li>
      </ul>
      <!-- Readout for the month under the pointer or keyboard focus. -->
      <p class="mt-3 min-h-10 text-sm text-muted-strong tabular-nums" aria-hidden="true">
        {{ describe(shown) }}
      </p>
      <p class="text-xs text-muted tabular-nums">Máximo: {{ formatMoney(top) }}</p>
      <ul class="mt-1 flex border-t border-line" @mouseleave="active = null">
        <li v-for="(month, index) in months" :key="month" class="min-w-0 flex-1">
          <button
            type="button"
            class="block w-full rounded-md py-2 hover:bg-paper/5"
            :class="[shown === index && 'bg-paper/5']"
            :aria-label="describe(index)"
            @mouseenter="active = index"
            @focus="active = index"
            @click="active = index"
          >
            <span class="relative flex h-40 justify-center gap-0.5 px-1">
              <span
                class="absolute inset-x-0 h-px bg-muted/50"
                :style="{ top: `${zero}%` }"
                aria-hidden="true"
              />
              <span v-for="s in series" :key="s.label" class="relative w-full max-w-5">
                <span
                  class="absolute inset-x-0"
                  :class="[(s.values[index] ?? 0) >= 0 ? 'rounded-t' : 'rounded-b']"
                  :style="barStyle(s.values[index] ?? 0, s.color)"
                />
              </span>
            </span>
            <span class="mt-2 block text-xs text-muted">{{ formatMonthShort(month) }}</span>
          </button>
        </li>
      </ul>
      <details class="mt-2">
        <summary class="flex min-h-[var(--target-min)] cursor-pointer items-center text-sm">
          Ver em tabela
        </summary>
        <div class="overflow-x-auto">
          <table class="w-full text-left text-sm tabular-nums">
            <caption class="sr-only">
              {{
                title
              }}
            </caption>
            <thead class="text-muted">
              <tr>
                <th scope="col" class="py-1 pr-3 font-medium">Mês</th>
                <th v-for="s in series" :key="s.label" scope="col" class="py-1 pr-3 font-medium">
                  {{ s.label }}
                </th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="(month, index) in months" :key="month" class="border-t border-line">
                <th scope="row" class="py-1 pr-3 font-normal">{{ formatMonthShort(month) }}</th>
                <td v-for="s in series" :key="s.label" class="py-1 pr-3">
                  {{ formatMoney(s.values[index] ?? 0) }}
                </td>
              </tr>
            </tbody>
          </table>
        </div>
      </details>
    </template>
  </section>
</template>
