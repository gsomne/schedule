<script setup lang="ts">
// Обёртка над нативным <dialog>: браузер сам держит фокус внутри окна,
// закрывает его по Esc и делает остальную страницу недоступной.
import { onMounted, ref } from 'vue'
import AppIcon from './AppIcon.vue'

defineProps<{ title: string; wide?: boolean }>()
const emit = defineEmits<{ close: [] }>()
const el = ref<HTMLDialogElement>()

onMounted(() => el.value?.showModal())

function onClick(e: MouseEvent) {
  // Щелчок по затемнению вокруг окна закрывает его.
  if (e.target === el.value) emit('close')
}
</script>

<template>
  <dialog ref="el" class="dialog" :class="{ wide }" :aria-label="title" @cancel.prevent="emit('close')" @click="onClick">
    <div class="dialog-box">
      <header class="dialog-head">
        <h2>{{ title }}</h2>
        <button type="button" class="icon-btn" aria-label="Закрыть" @click="emit('close')">
          <AppIcon name="close" />
        </button>
      </header>
      <div class="dialog-body">
        <slot />
      </div>
      <footer v-if="$slots.actions" class="dialog-actions">
        <slot name="actions" />
      </footer>
    </div>
  </dialog>
</template>

<style scoped>
.dialog {
  width: min(560px, calc(100vw - 32px));
  max-height: calc(100dvh - 48px);
  padding: 0;
  border: 0;
  border-radius: var(--radius-xl);
  background: var(--surface);
  color: var(--on-surface);
  box-shadow: var(--elev-3);
}

.dialog.wide {
  width: min(680px, calc(100vw - 32px));
}

.dialog::backdrop {
  background: rgb(27 27 33 / 0.4);
}

.dialog[open] {
  animation: pop 200ms var(--ease);
}

@keyframes pop {
  from {
    opacity: 0;
    transform: scale(0.96);
  }
}

.dialog-box {
  display: grid;
  grid-template-rows: auto 1fr auto;
  max-height: calc(100dvh - 48px);
}

.dialog-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  padding: 16px 12px 8px 24px;
}

.dialog-head h2 {
  font-size: 22px;
  line-height: 28px;
  font-weight: 400;
}

.dialog-body {
  padding: 8px 24px 16px;
  overflow: auto;
}

.dialog-actions {
  display: flex;
  justify-content: flex-end;
  flex-wrap: wrap;
  gap: 8px;
  padding: 8px 24px 24px;
}

@media (max-width: 600px) {
  .dialog,
  .dialog.wide {
    width: 100vw;
    max-width: 100vw;
    height: 100dvh;
    max-height: 100dvh;
    margin: 0;
    border-radius: 0;
  }

  .dialog-box {
    height: 100dvh;
    max-height: 100dvh;
  }
}
</style>
