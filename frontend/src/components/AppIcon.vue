<script setup lang="ts">
import { computed } from 'vue'
import { ICONS, type IconName } from '../lib/icons'

const props = withDefaults(defineProps<{ name: IconName; size?: number }>(), { size: 24 })

// В исходных файлах заданы размер 48 и чёрная заливка; меняем на размер
// из пропса и currentColor, чтобы иконка брала цвет текста.
const svg = computed(() =>
  ICONS[props.name].replace(/ width="\d+" height="\d+"/, ` width="${props.size}" height="${props.size}" fill="currentColor" aria-hidden="true" focusable="false"`),
)
</script>

<template>
  <span class="icon" v-html="svg" />
</template>

<style scoped>
.icon {
  display: inline-flex;
  flex: none;
  line-height: 0;
}
</style>
