<script setup lang="ts">
withDefaults(defineProps<{ size?: number }>(), { size: 40 })
</script>

<template>
  <!-- Листок календаря с двумя занятиями: «пара» — два академических часа подряд. -->
  <svg :width="size" :height="size" viewBox="0 0 48 48" aria-hidden="true" focusable="false">
    <rect x="4" y="6" width="40" height="38" rx="10" fill="#dee0ff" />
    <rect x="4" y="6" width="40" height="11" rx="10" fill="#4355b9" />
    <rect x="4" y="12" width="40" height="5" fill="#4355b9" />
    <rect x="14" y="2" width="4" height="9" rx="2" fill="#2a3a8f" />
    <rect x="30" y="2" width="4" height="9" rx="2" fill="#2a3a8f" />
    <rect x="11" y="22" width="26" height="7" rx="3.5" fill="#4355b9" />
    <rect x="11" y="32" width="18" height="7" rx="3.5" fill="#2a6b4b" />
  </svg>
</template>
