// Состояние интерфейса, общее для нескольких компонентов.

import { reactive } from 'vue'

/** Событие установки PWA (есть в Chromium, в стандартных типах DOM его нет). */
export interface InstallPrompt extends Event {
  prompt(): Promise<void>
}

export type EditorKind = 'lesson' | 'announcement' | 'deadline'

export const ui = reactive({
  /** Выбранный день: от него считаются неделя и день в расписании. */
  date: new Date(),
  mode: (window.matchMedia('(max-width: 840px)').matches ? 'day' : 'week') as 'week' | 'day',
  drawerOpen: false,
  /** Открытый редактор старосты и id редактируемой записи (null — новая). */
  installPrompt: null as InstallPrompt | null,
  editor: null as null | { kind: EditorKind; id: number | null; preset?: Record<string, unknown> },
})

export function openEditor(kind: EditorKind, id: number | null = null, preset?: Record<string, unknown>) {
  ui.editor = { kind, id, preset }
}
