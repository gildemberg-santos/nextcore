<script setup lang="ts">
import { RouterLink } from 'vue-router'
import { ADMIN_NAV } from '@/data/admin'

defineProps<{ userName?: string }>()
const emit = defineEmits<{ navigate: []; logout: [] }>()
</script>

<template>
  <nav aria-label="Navegação do admin">
    <ul class="grid gap-1">
      <li v-for="item in ADMIN_NAV" :key="item.to">
        <RouterLink :to="item.to" class="admin-nav-link" @click="emit('navigate')">
          {{ item.label }}
        </RouterLink>
      </li>
    </ul>
  </nav>
  <div class="mt-auto border-t border-line pt-4">
    <p v-if="userName" class="mb-3 text-sm break-words text-muted">{{ userName }}</p>
    <button type="button" class="admin-button w-full" @click="emit('logout')">Sair</button>
  </div>
</template>
