<template>
  <svg class="theme-flyout-icon" viewBox="0 0 16 16" aria-hidden="true">
    <template v-if="mode === 'light'">
      <circle cx="8" cy="8" r="2.4" fill="none" stroke="currentColor" stroke-width="1.4" />
      <path
        d="M8 1.4v1.7M8 12.9v1.7M1.4 8h1.7M12.9 8h1.7M3.3 3.3l1.2 1.2M11.5 11.5l1.2 1.2M12.7 3.3l-1.2 1.2M4.5 11.5l-1.2 1.2"
        fill="none"
        stroke="currentColor"
        stroke-width="1.4"
        stroke-linecap="round"
      />
    </template>
    <path
      v-else-if="mode === 'dark'"
      d="M9.1 2.1a5.1 5.1 0 1 0 4.7 7.5A4.3 4.3 0 0 1 9.1 2.1z"
      fill="none"
      stroke="currentColor"
      stroke-width="1.4"
      stroke-linejoin="round"
    />
    <template v-else>
      <rect x="2" y="2.4" width="12" height="8.2" rx="1.2" fill="none" stroke="currentColor" stroke-width="1.4" />
      <path d="M6 13.6h4M8 10.6v3" fill="none" stroke="currentColor" stroke-width="1.4" stroke-linecap="round" />
    </template>
  </svg>
</template>

<script setup lang="ts">
defineProps<{
  mode: 'light' | 'dark' | 'system'
}>()
</script>
