<script setup lang="ts">
import { computed, ref } from 'vue'
import { edit, errorText, isStarosta, notify, setDone, state } from '../lib/store'
import { openEditor } from '../lib/ui'
import { dueText, plural } from '../lib/format'
import type { Deadline } from '../lib/types'
import AppIcon from '../components/AppIcon.vue'

const now = ref(Date.now())
const WEEK = 7 * 86_400_000

const groups = computed(() => {
  const list = [...state.deadlines].sort((a, b) => a.due_at.localeCompare(b.due_at))
  const done = (d: Deadline) => state.marks.get(d.id) === true
  const t = (d: Deadline) => new Date(d.due_at).getTime()
  return [
    { key: 'overdue', title: 'Просрочено', items: list.filter((d) => !done(d) && t(d) < now.value) },
    { key: 'week', title: 'Ближайшие 7 дней', items: list.filter((d) => !done(d) && t(d) >= now.value && t(d) < now.value + WEEK) },
    { key: 'later', title: 'Позже', items: list.filter((d) => !done(d) && t(d) >= now.value + WEEK) },
    { key: 'done', title: 'Сдано', items: list.filter(done).reverse() },
  ].filter((g) => g.items.length)
})

const doneCount = computed(() => state.deadlines.filter((d) => state.marks.get(d.id)).length)
const total = computed(() => state.deadlines.length)

async function remove(d: Deadline) {
  if (!confirm(`Удалить дедлайн «${d.title}»?`)) return
  try {
    await edit('DELETE', `/deadlines/${d.id}`)
    notify('Дедлайн удалён')
  } catch (e) {
    notify(errorText(e))
  }
}
</script>

<template>
  <div class="deadlines">
    <header v-if="total" class="summary">
      <div>
        <p class="summary-title">Сдано {{ doneCount }} из {{ total }}</p>
        <p class="summary-sub">Отметки видите только вы. Без сети они сохранятся и уйдут на сервер позже.</p>
      </div>
      <div class="progress" role="progressbar" :aria-valuenow="doneCount" aria-valuemin="0" :aria-valuemax="total" aria-label="Сдано работ">
        <span :style="{ width: `${(doneCount / total) * 100}%` }" />
      </div>
    </header>

    <section v-for="g in groups" :key="g.key" class="group" :class="g.key">
      <h2>
        {{ g.title }} <span class="count">{{ g.items.length }}</span>
      </h2>
      <ul>
        <li v-for="d in g.items" :key="d.id" class="row">
          <label class="tick">
            <input
              type="checkbox"
              :checked="state.marks.get(d.id) === true"
              :aria-label="`Сдано: ${d.title}`"
              @change="setDone(d.id, ($event.target as HTMLInputElement).checked)"
            />
          </label>
          <div class="row-main">
            <p class="row-title">{{ d.title }}</p>
            <p class="row-sub">
              <span v-if="d.subject">{{ d.subject }}</span>
              <span class="due" :class="{ late: g.key === 'overdue' }">
                <AppIcon name="schedule" :size="16" />
                {{ dueText(d.due_at) }}
              </span>
            </p>
            <p v-if="d.details" class="row-details">{{ d.details }}</p>
          </div>
          <div v-if="isStarosta" class="row-actions">
            <button type="button" class="icon-btn" :aria-label="`Изменить: ${d.title}`" :disabled="!state.online" @click="openEditor('deadline', d.id)">
              <AppIcon name="edit" :size="20" />
            </button>
            <button type="button" class="icon-btn" :aria-label="`Удалить: ${d.title}`" :disabled="!state.online" @click="remove(d)">
              <AppIcon name="delete" :size="20" />
            </button>
          </div>
        </li>
      </ul>
    </section>

    <div v-if="!total" class="empty">
      <AppIcon name="assignment" :size="40" />
      <p>Дедлайнов нет. {{ isStarosta ? 'Добавьте первый через «Создать».' : 'Когда староста их добавит, они появятся здесь.' }}</p>
    </div>
    <p v-else-if="!groups.some((g) => g.key !== 'done')" class="all-done">
      Всё сдано — {{ total }} {{ plural(total, 'работа', 'работы', 'работ') }}.
    </p>
  </div>
</template>

<style scoped>
.deadlines {
  max-width: 860px;
  padding: 16px 24px 32px;
}

.summary {
  display: grid;
  gap: 12px;
  padding: 20px 24px;
  border-radius: var(--radius-l);
  background: var(--surface-container);
  margin-bottom: 8px;
}

.summary-title {
  font-size: 22px;
  line-height: 28px;
}

.summary-sub {
  margin-top: 4px;
  color: var(--on-surface-variant);
}

.progress {
  height: 4px;
  border-radius: 2px;
  background: var(--outline-variant);
  overflow: hidden;
}

.progress span {
  display: block;
  height: 100%;
  background: var(--primary);
  border-radius: 2px;
  transition: width 300ms var(--ease);
}

.group h2 {
  display: flex;
  align-items: center;
  gap: 8px;
  margin: 24px 0 8px;
  font-size: 14px;
  font-weight: 500;
  color: var(--on-surface-variant);
}

.group.overdue h2 {
  color: var(--error);
}

.count {
  display: inline-grid;
  place-items: center;
  min-width: 22px;
  height: 22px;
  padding: 0 6px;
  border-radius: 11px;
  background: var(--surface-high);
  color: var(--on-surface-variant);
  font-size: 12px;
}

.group ul {
  list-style: none;
  margin: 0;
  padding: 0;
  border: 1px solid var(--outline-variant);
  border-radius: var(--radius-m);
  overflow: hidden;
}

.row {
  display: flex;
  gap: 4px;
  padding: 8px 8px 8px 4px;
  background: var(--surface);
}

.row + .row {
  border-top: 1px solid var(--outline-variant);
}

.tick {
  display: grid;
  place-items: center;
  width: 48px;
  height: 48px;
  flex: none;
  border-radius: 50%;
  cursor: pointer;
}

.tick:hover {
  background: rgb(67 85 185 / 0.08);
}

.tick input {
  width: 20px;
  height: 20px;
  margin: 0;
  accent-color: var(--primary);
  cursor: pointer;
}

.row-main {
  flex: 1;
  min-width: 0;
  padding: 6px 0;
}

.row-title {
  font-size: 16px;
  line-height: 24px;
}

.done .row-title {
  text-decoration: line-through;
  color: var(--on-surface-variant);
}

.row-sub {
  display: flex;
  flex-wrap: wrap;
  gap: 4px 16px;
  margin-top: 2px;
  color: var(--on-surface-variant);
}

.due {
  display: inline-flex;
  align-items: center;
  gap: 4px;
}

.due.late {
  color: var(--error);
  font-weight: 500;
}

.row-details {
  margin-top: 6px;
  color: var(--on-surface-variant);
}

.row-actions {
  display: flex;
  align-items: flex-start;
}

.all-done {
  margin-top: 16px;
  color: var(--success);
  font-weight: 500;
}

@media (max-width: 600px) {
  .deadlines {
    padding: 12px 12px 24px;
  }
}
</style>
