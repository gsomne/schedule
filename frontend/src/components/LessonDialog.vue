<script setup lang="ts">
import { computed, ref } from 'vue'
import { edit, errorText, isStarosta, notify, state } from '../lib/store'
import { openEditor } from '../lib/ui'
import { PAIRS, addDays, iso, pairTime, parseISO, type Occurrence } from '../lib/week'
import { KIND_LABEL, PARITY_LABEL, WEEKDAYS } from '../lib/format'
import ModalDialog from './ModalDialog.vue'
import AppIcon from './AppIcon.vue'

const props = defineProps<{ occ: Occurrence }>()
const emit = defineEmits<{ close: [] }>()

const l = computed(() => props.occ.lesson)
const date = computed(() => parseISO(props.occ.date))
const dateText = computed(() => date.value.toLocaleDateString('ru-RU', { weekday: 'long', day: 'numeric', month: 'long' }))

/** Какое изменение староста сейчас оформляет. */
const mode = ref<null | 'cancel' | 'room' | 'move'>(null)
const newRoom = ref('')
const newDate = ref(iso(addDays(date.value, 1)))
const newPair = ref(l.value.pair)
const note = ref('')
const busy = ref(false)
const error = ref('')

const changeText = computed(() => {
  const c = props.occ.change
  if (!c) return ''
  if (c.action === 'cancel') return 'Пара отменена'
  if (c.action === 'room') return `Аудитория изменена: ${c.new_room}`
  if (c.new_date && c.new_pair) {
    const d = parseISO(c.new_date).toLocaleDateString('ru-RU', { weekday: 'long', day: 'numeric', month: 'long' })
    return props.occ.status === 'moved-in'
      ? `Перенесена с ${parseISO(c.date).toLocaleDateString('ru-RU', { day: 'numeric', month: 'long' })}`
      : `Перенесена на ${d}, ${c.new_pair} пару`
  }
  return ''
})

async function run(fn: () => Promise<unknown>, done: string) {
  busy.value = true
  error.value = ''
  try {
    await fn()
    notify(done)
    emit('close')
  } catch (e) {
    error.value = errorText(e)
  } finally {
    busy.value = false
  }
}

function submitChange() {
  if (!mode.value) return
  const body = {
    lesson_id: l.value.id,
    date: props.occ.date,
    action: mode.value,
    new_room: newRoom.value,
    new_date: mode.value === 'move' ? newDate.value : null,
    new_pair: mode.value === 'move' ? Number(newPair.value) : null,
    note: note.value,
  }
  const done = { cancel: 'Пара отменена', room: 'Аудитория изменена', move: 'Пара перенесена' }[mode.value]
  void run(() => edit('POST', '/changes', body), done)
}

function revert() {
  const c = props.occ.change
  if (c) void run(() => edit('DELETE', `/changes/${c.id}`), 'Изменение отменено')
}

function removeLesson() {
  if (!confirm(`Убрать «${l.value.subject}» из расписания совсем?`)) return
  void run(() => edit('DELETE', `/lessons/${l.value.id}`), 'Пара удалена из расписания')
}

function editLesson() {
  emit('close')
  openEditor('lesson', l.value.id)
}
</script>

<template>
  <ModalDialog :title="l.subject" @close="emit('close')">
    <div class="facts">
      <p class="when">
        <AppIcon name="schedule" :size="20" />
        <span>
          <span class="cap">{{ dateText }}</span>, {{ occ.pair }} пара · {{ pairTime(occ.pair) }}
        </span>
      </p>
      <p>
        <AppIcon name="location_on" :size="20" />
        <span :class="{ changed: occ.status === 'room' }">{{ occ.room || 'Аудитория не указана' }}</span>
      </p>
      <p v-if="l.teacher">
        <AppIcon name="person" :size="20" />
        <span>{{ l.teacher }}</span>
      </p>
      <p>
        <AppIcon name="calendar_month" :size="20" />
        <span>{{ KIND_LABEL[l.kind] }} · {{ WEEKDAYS[l.weekday - 1]?.toLowerCase() }}, {{ PARITY_LABEL[l.parity].toLowerCase() }}</span>
      </p>
    </div>

    <div v-if="occ.change" class="change" :class="occ.change.action">
      <AppIcon :name="occ.change.action === 'cancel' ? 'event_busy' : occ.change.action === 'room' ? 'meeting_room' : 'swap_horiz'" :size="20" />
      <div>
        <strong>{{ changeText }}</strong>
        <p v-if="occ.change.note">{{ occ.change.note }}</p>
      </div>
    </div>

    <template v-if="isStarosta">
      <p v-if="!state.online" class="offline-note">Без сети расписание можно только смотреть.</p>

      <form v-else-if="mode" class="change-form" @submit.prevent="submitChange">
        <h3>
          {{ mode === 'cancel' ? 'Отменить пару' : mode === 'room' ? 'Сменить аудиторию' : 'Перенести пару' }}
          {{ date.toLocaleDateString('ru-RU', { day: 'numeric', month: 'long' }) }}
        </h3>
        <label v-if="mode === 'room'" class="field">
          <span>Новая аудитория</span>
          <input v-model="newRoom" class="input" required maxlength="40" placeholder="Например, И-102" />
        </label>
        <div v-if="mode === 'move'" class="field-row">
          <label class="field">
            <span>Новая дата</span>
            <input v-model="newDate" class="input" type="date" required />
          </label>
          <label class="field">
            <span>Пара</span>
            <select v-model="newPair" class="input">
              <option v-for="(_, i) in PAIRS" :key="i" :value="i + 1">{{ i + 1 }} пара, {{ pairTime(i + 1) }}</option>
            </select>
          </label>
        </div>
        <label class="field">
          <span>Комментарий для группы</span>
          <input v-model="note" class="input" maxlength="200" placeholder="Необязательно" />
        </label>
        <p v-if="error" class="error-text" role="alert">{{ error }}</p>
        <div class="row-actions">
          <button type="button" class="btn btn-text" @click="mode = null">Назад</button>
          <button type="submit" class="btn btn-filled" :disabled="busy">Сохранить</button>
        </div>
      </form>

      <div v-else class="starosta-actions">
        <p class="section-label">Только {{ date.toLocaleDateString('ru-RU', { day: 'numeric', month: 'long' }) }}</p>
        <div v-if="occ.change" class="chips">
          <button type="button" class="btn btn-tonal has-icon" :disabled="busy" @click="revert"><AppIcon name="refresh" :size="18" />Вернуть как было</button>
        </div>
        <div v-else class="chips">
          <button type="button" class="btn btn-outlined has-icon" @click="mode = 'cancel'"><AppIcon name="event_busy" :size="18" />Отменить</button>
          <button type="button" class="btn btn-outlined has-icon" @click="mode = 'room'"><AppIcon name="meeting_room" :size="18" />Другая аудитория</button>
          <button type="button" class="btn btn-outlined has-icon" @click="mode = 'move'"><AppIcon name="swap_horiz" :size="18" />Перенести</button>
        </div>
        <p class="section-label">Во всём расписании</p>
        <div class="chips">
          <button type="button" class="btn btn-text has-icon" @click="editLesson"><AppIcon name="edit" :size="18" />Изменить</button>
          <button type="button" class="btn btn-text btn-danger has-icon" :disabled="busy" @click="removeLesson"><AppIcon name="delete" :size="18" />Удалить</button>
        </div>
        <p v-if="error" class="error-text" role="alert">{{ error }}</p>
      </div>
    </template>
  </ModalDialog>
</template>

<style scoped>
.facts {
  display: grid;
  gap: 12px;
}

.facts p {
  display: flex;
  gap: 16px;
  align-items: flex-start;
  font-size: 15px;
  line-height: 20px;
}

.facts :deep(.icon) {
  color: var(--on-surface-variant);
}

.cap {
  display: inline-block;
}

.cap::first-letter {
  text-transform: uppercase;
}

.changed {
  font-weight: 600;
}

.change {
  display: flex;
  gap: 12px;
  margin-top: 16px;
  padding: 12px 16px;
  border-radius: var(--radius-m);
  background: var(--surface-container);
}

.change.cancel {
  background: var(--error-container);
  color: var(--on-error-container);
}

.change p {
  margin-top: 2px;
}

.offline-note {
  margin-top: 16px;
  color: var(--on-surface-variant);
}

.starosta-actions,
.change-form {
  display: grid;
  gap: 12px;
  margin-top: 20px;
  padding-top: 16px;
  border-top: 1px solid var(--outline-variant);
}

.change-form h3 {
  font-size: 16px;
  font-weight: 500;
}

.section-label {
  font-size: 12px;
  font-weight: 500;
  color: var(--on-surface-variant);
}

.chips {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}

.row-actions {
  display: flex;
  justify-content: flex-end;
  gap: 8px;
}
</style>
