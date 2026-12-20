<script setup lang="ts">
import { computed } from 'vue'
import { state, syncNow } from '../lib/store'
import { time, when } from '../lib/format'
import AppIcon from './AppIcon.vue'
import type { IconName } from '../lib/icons'

defineProps<{ compact?: boolean }>()

const info = computed<{ icon: IconName; text: string; tone: string }>(() => {
  const at = state.syncedAt ? new Date(state.syncedAt) : null
  const queued = state.pending ? ` · в очереди ${state.pending}` : ''
  switch (state.sync) {
    case 'syncing':
      return { icon: 'sync', text: 'Синхронизация…', tone: 'busy' }
    case 'offline':
      return { icon: 'cloud_off', text: (at ? `Офлайн · данные ${when(at.toISOString())}` : 'Офлайн') + queued, tone: 'offline' }
    case 'error':
      return { icon: 'error', text: 'Сервер не отвечает', tone: 'offline' }
    default:
      return { icon: 'cloud_done', text: (at ? `Обновлено в ${time(at)}` : 'Нет данных') + queued, tone: 'ok' }
  }
})
</script>

<template>
  <button
    type="button"
    class="sync-chip"
    :class="[info.tone, { compact }]"
    :title="`${info.text}. Нажмите, чтобы обновить`"
    :aria-label="`${info.text}. Обновить`"
    @click="syncNow()"
  >
    <AppIcon :name="info.icon" :size="18" :class="{ spin: state.sync === 'syncing' }" />
    <span v-if="!compact" class="sync-text" aria-live="polite">{{ info.text }}</span>
    <span v-else-if="state.pending" class="pending" aria-hidden="true">{{ state.pending }}</span>
  </button>
</template>

<style scoped>
.sync-chip {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  height: 32px;
  padding: 0 12px 0 8px;
  border: 1px solid var(--outline-variant);
  border-radius: var(--radius-s);
  background: var(--surface);
  color: var(--on-surface-variant);
  font-size: 13px;
  font-weight: 500;
  white-space: nowrap;
}

.sync-chip:hover {
  background: var(--surface-container);
}

.sync-chip.compact {
  width: 40px;
  height: 40px;
  padding: 0;
  justify-content: center;
  border: 0;
  border-radius: 50%;
  background: transparent;
}

.sync-chip.ok :deep(svg) {
  color: var(--success);
}

.sync-chip.offline {
  border-color: transparent;
  background: var(--error-container);
  color: var(--on-error-container);
}

.sync-chip.compact.offline {
  color: var(--error);
  background: transparent;
}

.pending {
  position: absolute;
  top: 2px;
  right: 2px;
  min-width: 16px;
  height: 16px;
  padding: 0 4px;
  border-radius: 8px;
  background: var(--error);
  color: #ffffff;
  font-size: 11px;
  line-height: 16px;
  font-weight: 600;
}

.sync-chip.compact {
  position: relative;
}

.spin {
  animation: spin 1s linear infinite;
}

@keyframes spin {
  to {
    transform: rotate(-360deg);
  }
}
</style>
