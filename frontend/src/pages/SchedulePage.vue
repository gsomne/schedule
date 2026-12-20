<script setup lang="ts">
import { computed, ref } from 'vue'
import { useRouter } from 'vue-router'
import { state } from '../lib/store'
import { openEditor, ui } from '../lib/ui'
import { addDays, dayOccurrences, mondayOf, sameDay, type Occurrence } from '../lib/week'
import { WEEKDAYS_SHORT, plural } from '../lib/format'
import WeekGrid from '../components/WeekGrid.vue'
import LessonDialog from '../components/LessonDialog.vue'

const router = useRouter()
const selected = ref<Occurrence | null>(null)

const weekDays = computed(() => {
  const m = mondayOf(ui.date)
  return Array.from({ length: 6 }, (_, i) => addDays(m, i))
})
const days = computed(() => (ui.mode === 'week' ? weekDays.value : [ui.date]))

const today = new Date()

/** Сколько пар в день — подпись под числом в ленте дней на телефоне. */
function count(d: Date): number {
  if (!state.group) return 0
  return dayOccurrences(d, state.group.term_start, state.lessons, state.changes).filter((o) => o.status !== 'cancelled' && o.status !== 'moved-out').length
}

function pickDay(d: Date) {
  ui.date = d
  ui.mode = 'day'
}
</script>

<template>
  <div class="schedule">
    <nav v-if="ui.mode === 'day'" class="strip" aria-label="Дни недели">
      <button
        v-for="d in weekDays"
        :key="d.getTime()"
        type="button"
        class="strip-day"
        :class="{ active: sameDay(d, ui.date), today: sameDay(d, today) }"
        :aria-pressed="sameDay(d, ui.date)"
        @click="ui.date = d"
      >
        <span class="s-dow">{{ WEEKDAYS_SHORT[d.getDay() === 0 ? 6 : d.getDay() - 1] }}</span>
        <span class="s-date">{{ d.getDate() }}</span>
        <span class="s-count">{{ count(d) ? `${count(d)} ${plural(count(d), 'пара', 'пары', 'пар')}` : '—' }}</span>
      </button>
    </nav>

    <div v-if="!state.lessons.length" class="empty">
      <p>В расписании пока ничего нет.</p>
      <p v-if="state.group?.role === 'starosta'">Нажмите «Создать», чтобы добавить первую пару, или щёлкните по пустой клетке.</p>
      <p v-else>Его заполняет староста группы.</p>
    </div>

    <div class="scroller">
      <WeekGrid
        :days="days"
        @select="selected = $event"
        @create="openEditor('lesson', null, $event)"
        @pick-day="pickDay"
        @deadline="router.push('/deadlines')"
      />
    </div>

    <LessonDialog v-if="selected" :occ="selected" @close="selected = null" />
  </div>
</template>

<style scoped>
.schedule {
  display: flex;
  flex-direction: column;
  min-height: 100%;
}

.scroller {
  overflow-x: auto;
  padding: 0 16px 24px 0;
}

.strip {
  display: grid;
  grid-template-columns: repeat(6, 1fr);
  gap: 4px;
  padding: 12px 12px 4px;
}

.strip-day {
  display: grid;
  justify-items: center;
  gap: 2px;
  padding: 8px 0;
  border: 0;
  border-radius: var(--radius-l);
  background: transparent;
}

.strip-day:hover {
  background: rgb(27 27 33 / 0.06);
}

.strip-day.active {
  background: var(--secondary-container);
  color: var(--on-secondary-container);
}

.s-dow {
  font-size: 11px;
  font-weight: 500;
  letter-spacing: 0.6px;
  text-transform: uppercase;
  color: var(--on-surface-variant);
}

.strip-day.today .s-dow,
.strip-day.today .s-date {
  color: var(--primary);
}

.s-date {
  font-size: 20px;
  line-height: 28px;
  font-weight: 500;
}

.s-count {
  font-size: 11px;
  color: var(--on-surface-variant);
  white-space: nowrap;
}

.empty {
  padding: 24px 16px 0;
}
</style>
