<script setup lang="ts">
// Формы старосты: пара в расписании, объявление, дедлайн.
import { computed, reactive, ref } from 'vue'
import { edit, errorText, notify, state } from '../lib/store'
import { ui } from '../lib/ui'
import { PAIRS, iso, addDays, pairTime } from '../lib/week'
import { WEEKDAYS } from '../lib/format'
import ModalDialog from './ModalDialog.vue'

const ed = ui.editor!
const busy = ref(false)
const error = ref('')

const title = computed(() => {
  const isNew = ed.id === null
  return {
    lesson: isNew ? 'Новая пара' : 'Пара в расписании',
    announcement: isNew ? 'Новое объявление' : 'Объявление',
    deadline: isNew ? 'Новый дедлайн' : 'Дедлайн',
  }[ed.kind]
})

const lesson = reactive({ weekday: 1, pair: 1, parity: 'all', kind: 'lecture', subject: '', room: '', teacher: '' })
const announcement = reactive({ title: '', body: '', pinned: false, important: false })
const deadline = reactive({ subject: '', title: '', details: '', date: iso(addDays(new Date(), 7)), time: '23:59' })

if (ed.kind === 'lesson') {
  const src = ed.id ? state.lessons.find((l) => l.id === ed.id) : undefined
  Object.assign(lesson, src ?? {}, ed.preset ?? {})
}
if (ed.kind === 'announcement' && ed.id) {
  const src = state.announcements.find((a) => a.id === ed.id)
  if (src) Object.assign(announcement, { title: src.title, body: src.body, pinned: src.pinned, important: src.important })
}
if (ed.kind === 'deadline' && ed.id) {
  const src = state.deadlines.find((d) => d.id === ed.id)
  if (src) {
    const due = new Date(src.due_at)
    Object.assign(deadline, {
      subject: src.subject,
      title: src.title,
      details: src.details,
      date: iso(due),
      time: `${String(due.getHours()).padStart(2, '0')}:${String(due.getMinutes()).padStart(2, '0')}`,
    })
  }
}

/** Предметы из расписания для подсказок в поле ввода. */
const subjects = computed(() => [...new Set(state.lessons.map((l) => l.subject))].sort((a, b) => a.localeCompare(b, 'ru')))

function close() {
  ui.editor = null
}

async function submit() {
  busy.value = true
  error.value = ''
  try {
    const id = ed.id
    if (ed.kind === 'lesson') {
      const body = { ...lesson, weekday: Number(lesson.weekday), pair: Number(lesson.pair) }
      delete (body as Record<string, unknown>).id
      await edit(id ? 'PUT' : 'POST', id ? `/lessons/${id}` : '/lessons', body)
      notify(id ? 'Пара обновлена' : 'Пара добавлена в расписание')
    } else if (ed.kind === 'announcement') {
      await edit(id ? 'PUT' : 'POST', id ? `/announcements/${id}` : '/announcements', { ...announcement })
      notify(id ? 'Объявление обновлено' : 'Объявление опубликовано')
    } else {
      // Время вводится по местным часам; на сервер уходит момент в UTC.
      const due = new Date(`${deadline.date}T${deadline.time}`)
      await edit(id ? 'PUT' : 'POST', id ? `/deadlines/${id}` : '/deadlines', {
        subject: deadline.subject,
        title: deadline.title,
        details: deadline.details,
        due_at: due.toISOString(),
      })
      notify(id ? 'Дедлайн обновлён' : 'Дедлайн добавлен')
    }
    close()
  } catch (e) {
    error.value = errorText(e)
  } finally {
    busy.value = false
  }
}
</script>

<template>
  <ModalDialog :title="title" @close="close">
    <form id="editor-form" class="form" @submit.prevent="submit">
      <p v-if="!state.online" class="error-text">Нет сети. Сохранить можно будет, когда связь восстановится.</p>

      <template v-if="ed.kind === 'lesson'">
        <label class="field">
          <span>Предмет</span>
          <input v-model="lesson.subject" class="input" list="subjects" required maxlength="120" autofocus />
        </label>
        <datalist id="subjects">
          <option v-for="s in subjects" :key="s" :value="s" />
        </datalist>
        <div class="field-row">
          <label class="field">
            <span>День</span>
            <select v-model="lesson.weekday" class="input">
              <option v-for="d in 6" :key="d" :value="d">{{ WEEKDAYS[d - 1] }}</option>
            </select>
          </label>
          <label class="field">
            <span>Пара</span>
            <select v-model="lesson.pair" class="input">
              <option v-for="(_, i) in PAIRS" :key="i" :value="i + 1">{{ i + 1 }} · {{ pairTime(i + 1) }}</option>
            </select>
          </label>
        </div>
        <fieldset class="field plain">
          <legend>Недели</legend>
          <div class="segmented">
            <button type="button" :aria-pressed="lesson.parity === 'all'" @click="lesson.parity = 'all'">Каждую</button>
            <button type="button" :aria-pressed="lesson.parity === 'odd'" @click="lesson.parity = 'odd'">Нечётные</button>
            <button type="button" :aria-pressed="lesson.parity === 'even'" @click="lesson.parity = 'even'">Чётные</button>
          </div>
        </fieldset>
        <fieldset class="field plain">
          <legend>Вид занятия</legend>
          <div class="segmented">
            <button type="button" :aria-pressed="lesson.kind === 'lecture'" @click="lesson.kind = 'lecture'">Лекция</button>
            <button type="button" :aria-pressed="lesson.kind === 'practice'" @click="lesson.kind = 'practice'">Практика</button>
            <button type="button" :aria-pressed="lesson.kind === 'lab'" @click="lesson.kind = 'lab'">Лабораторная</button>
          </div>
        </fieldset>
        <div class="field-row">
          <label class="field">
            <span>Аудитория</span>
            <input v-model="lesson.room" class="input" maxlength="40" placeholder="А-124" />
          </label>
          <label class="field">
            <span>Преподаватель</span>
            <input v-model="lesson.teacher" class="input" maxlength="80" placeholder="Фамилия И. О." />
          </label>
        </div>
      </template>

      <template v-else-if="ed.kind === 'announcement'">
        <label class="field">
          <span>Заголовок</span>
          <input v-model="announcement.title" class="input" required maxlength="140" autofocus />
        </label>
        <label class="field">
          <span>Текст</span>
          <textarea v-model="announcement.body" class="input" maxlength="4000" rows="6" />
        </label>
        <label class="check"><input v-model="announcement.important" type="checkbox" /> Отметить как важное</label>
        <label class="check"><input v-model="announcement.pinned" type="checkbox" /> Закрепить сверху</label>
      </template>

      <template v-else>
        <label class="field">
          <span>Что сдать</span>
          <input v-model="deadline.title" class="input" required maxlength="140" autofocus placeholder="Лабораторная работа № 8" />
        </label>
        <label class="field">
          <span>Предмет</span>
          <input v-model="deadline.subject" class="input" list="subjects" maxlength="120" />
        </label>
        <datalist id="subjects">
          <option v-for="s in subjects" :key="s" :value="s" />
        </datalist>
        <div class="field-row">
          <label class="field">
            <span>Дата</span>
            <input v-model="deadline.date" class="input" type="date" required />
          </label>
          <label class="field">
            <span>Время</span>
            <input v-model="deadline.time" class="input" type="time" required />
          </label>
        </div>
        <label class="field">
          <span>Подробности</span>
          <textarea v-model="deadline.details" class="input" maxlength="2000" rows="3" />
        </label>
      </template>

      <p v-if="error" class="error-text" role="alert">{{ error }}</p>
    </form>
    <template #actions>
      <button type="button" class="btn btn-text" @click="close">Отмена</button>
      <button type="submit" form="editor-form" class="btn btn-filled" :disabled="busy || !state.online">Сохранить</button>
    </template>
  </ModalDialog>
</template>

<style scoped>
.form {
  display: grid;
  gap: 16px;
}

.plain {
  border: 0;
  margin: 0;
  padding: 0;
  min-width: 0;
}

.plain legend {
  padding: 0;
  margin-bottom: 6px;
  font-size: 12px;
  line-height: 16px;
  font-weight: 500;
  color: var(--on-surface-variant);
}

.plain .segmented {
  flex-wrap: wrap;
  width: max-content;
  max-width: 100%;
}
</style>
