<script setup lang="ts">
import type { IconName } from '@/types/icons'

withDefaults(
  defineProps<{
    name: IconName
    size?: number
    strokeWidth?: number
  }>(),
  {
    size: 24,
    strokeWidth: 1.6,
  },
)
</script>

<template>
  <svg
    :width="size"
    :height="size"
    viewBox="0 0 24 24"
    fill="none"
    stroke="currentColor"
    :stroke-width="strokeWidth"
    stroke-linecap="round"
    stroke-linejoin="round"
    aria-hidden="true"
    focusable="false"
  >
    <template v-if="name === 'systems'">
      <path d="M12 3 3 7.5 12 12l9-4.5L12 3Z" />
      <path d="m3 12 9 4.5 9-4.5" />
      <path d="m3 16.5 9 4.5 9-4.5" />
    </template>

    <template v-else-if="name === 'platform'">
      <rect x="3" y="4" width="18" height="16" rx="2" />
      <path d="M3 9h18" />
      <path d="M9 9v11" />
    </template>

    <template v-else-if="name === 'code'">
      <path d="m8 8-4 4 4 4" />
      <path d="m16 8 4 4-4 4" />
      <path d="m14 4-4 16" />
    </template>

    <template v-else-if="name === 'integrations'">
      <circle cx="6" cy="6" r="2.5" />
      <circle cx="18" cy="18" r="2.5" />
      <path d="M8.5 6H15a3 3 0 0 1 3 3v6.5" />
      <path d="M15.5 18H9a3 3 0 0 1-3-3V8.5" />
    </template>

    <template v-else-if="name === 'automation'">
      <path d="M20 12a8 8 0 0 1-13.6 5.7" />
      <path d="M4 12a8 8 0 0 1 13.6-5.7" />
      <path d="M20 4v4h-4" />
      <path d="M4 20v-4h4" />
    </template>

    <template v-else-if="name === 'ai'">
      <path d="M12 2.5 13.9 9.1 20.5 11l-6.6 1.9L12 19.5l-1.9-6.6L3.5 11l6.6-1.9L12 2.5Z" />
    </template>

    <template v-else-if="name === 'arrow-up-right'">
      <path d="M7 17 17 7" />
      <path d="M8 7h9v9" />
    </template>

    <template v-else-if="name === 'arrow-right'">
      <path d="M4 12h16" />
      <path d="m14 6 6 6-6 6" />
    </template>

    <template v-else-if="name === 'arrow-up'">
      <path d="M12 20V4" />
      <path d="m6 10 6-6 6 6" />
    </template>

    <template v-else-if="name === 'check'">
      <path d="m4 12.5 5 5L20 6.5" />
    </template>

    <template v-else-if="name === 'menu'">
      <path d="M4 7h16" />
      <path d="M4 12h16" />
      <path d="M4 17h16" />
    </template>

    <template v-else-if="name === 'close'">
      <path d="m6 6 12 12" />
      <path d="m18 6-12 12" />
    </template>

    <template v-else-if="name === 'mail'">
      <rect x="3" y="5" width="18" height="14" rx="2" />
      <path d="m3 7 9 6 9-6" />
    </template>

    <template v-else-if="name === 'whatsapp'">
      <path d="M20.5 11.6a8.5 8.5 0 0 1-12.6 7.5L3.5 20.5l1.4-4.3A8.5 8.5 0 1 1 20.5 11.6Z" />
      <path
        d="M8.8 8.6c.3-.6.6-.5.9-.5h.6c.2 0 .4 0 .6.4l.7 1.6c.1.2 0 .4-.1.6l-.5.6c-.2.2-.2.3 0 .6.5.9 1.2 1.6 2.1 2.1.3.2.5.2.7 0l.6-.6c.2-.2.4-.2.6-.1l1.6.8c.2.1.3.2.3.5 0 .9-.5 1.7-1.3 2-1.9.7-5.9-1.1-7.5-4-.5-1-.6-2.4.2-3.5Z"
      />
    </template>

    <template v-else-if="name === 'linkedin'">
      <rect x="3" y="3" width="18" height="18" rx="3" />
      <path d="M8 10v7" />
      <path d="M8 7.5v.01" />
      <path d="M12 17v-4a2.5 2.5 0 0 1 5 0v4" />
      <path d="M12 10v7" />
    </template>
  </svg>
</template>
