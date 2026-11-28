<script setup lang="ts">
import { onMounted } from 'vue'
import { useAuthStore } from '@/store/auth'
import { useThemeStore } from '@/store/theme'
import { useUiStore } from '@/store/ui'
import { UiConfirmHost, UiToastHost } from '@/components/ui'

const authStore = useAuthStore()
useThemeStore()
useUiStore()

onMounted(() => {
  authStore.restoreAuth()
})
</script>

<template>
  <RouterView />
  <UiToastHost />
  <UiConfirmHost />
</template>
