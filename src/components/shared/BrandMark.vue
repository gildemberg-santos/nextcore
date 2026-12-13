<script setup lang="ts">
import { useId } from 'vue'

withDefaults(
  defineProps<{
    size?: number
    title?: string
  }>(),
  { size: 40, title: undefined },
)

const gradientId = useId()
</script>

<template>
  <svg
    :width="size"
    :height="size"
    viewBox="0 0 64 64"
    :role="title ? 'img' : undefined"
    :aria-label="title"
    :aria-hidden="title ? undefined : 'true'"
    focusable="false"
  >
    <rect
      x="1"
      y="1"
      width="62"
      height="62"
      rx="16"
      fill="#0B0B0B"
      stroke="rgba(245,247,250,0.16)"
    />
    <rect
      x="7"
      y="7"
      width="50"
      height="50"
      rx="11"
      fill="#0B0B0B"
      stroke="rgba(245,247,250,0.05)"
    />
    <defs>
      <linearGradient
        :id="gradientId"
        x1="18"
        y1="16"
        x2="46"
        y2="48"
        gradientUnits="userSpaceOnUse"
      >
        <stop stop-color="#A9C7FF" />
        <stop offset="0.45" stop-color="#4D8DFF" />
        <stop offset="1" stop-color="#0B63F6" />
      </linearGradient>
    </defs>
    <path
      d="M19 46V18h7.6l10.8 18.6V18H45v28h-7.6L26.6 27.4V46H19Z"
      :fill="`url(#${gradientId})`"
    />
  </svg>
</template>
