<script setup lang="ts">
import { computed, ref } from 'vue'
import { api } from '../lib/api'
import { errorText, isStarosta, logout, notify, state, syncNow } from '../lib/store'
import { ui } from '../lib/ui'
import { avatarColor, initials, plural, when } from '../lib/format'
import { parityOf, parseISO, weekNumber } from '../lib/week'
import AppIcon from '../components/AppIcon.vue'

const week = computed(() => (state.group ? weekNumber(state.group.term_start, new Date()) : 0))
const parity = computed(() => (state.group ? parityOf(state.group.term_start, new Date()) : 'odd'))
const termStart = computed(() => (state.group ? parseISO(state.group.term_start).toLocaleDateString('ru-RU', { day: 'numeric', month: 'long', year: 'numeric' }) : ''))
const members = computed(() => [...state.members].sort((a, b) => (a.role === b.role ? a.name.localeCompare(b.name, 'ru') : a.role === 'starosta' ? -1 : 1)))

async function copyCode() {
  if (!state.group?.invite_code) return
  try {
    await navigator.clipboard.writeText(state.group.invite_code)
    notify('Код скопирован')
  } catch {
    notify('Не удалось скопировать, выделите код вручную')
  }
}

const regenerating = ref(false)
async function regenerate() {
  if (!state.gid || !confirm('Старый код перестанет работать. Создать новый?')) return
  regenerating.value = true
  try {
    await api('POST', `/api/groups/${state.gid}/invite`, {})
    await syncNow()
    notify('Новый код создан')
  } catch (e) {
    notify(errorText(e))
  } finally {
    regenerating.value = false
  }
}

async function install() {
  const p = ui.installPrompt
  if (!p) return
  await p.prompt()
  ui.installPrompt = null
}

const kb = (n: number) => (n / 1024).toLocaleString('ru-RU', { maximumFractionDigits: 1 })
</script>

<template>
  <div class="group-page">
    <section class="card hero">
      <div>
        <h1>{{ state.group?.name }}</h1>
        <p class="sub">
          Идёт {{ week }}-я неделя, {{ parity === 'odd' ? 'нечётная' : 'чётная' }} · семестр с {{ termStart }}
        </p>
      </div>
      <div v-if="isStarosta && state.group?.invite_code" class="invite">
        <p class="label">Код приглашения</p>
        <p class="code">{{ state.group.invite_code }}</p>
        <div class="invite-actions">
          <button type="button" class="btn btn-tonal has-icon" @click="copyCode"><AppIcon name="content_copy" :size="18" />Копировать</button>
          <button type="button" class="btn btn-text has-icon" :disabled="regenerating || !state.online" @click="regenerate">
            <AppIcon name="refresh" :size="18" />Новый код
          </button>
        </div>
      </div>
    </section>

    <div class="cols">
      <section class="card members">
        <h2>{{ members.length }} {{ plural(members.length, 'участник', 'участника', 'участников') }}</h2>
        <ul>
          <li v-for="m in members" :key="m.user_id">
            <span class="avatar" :style="{ background: avatarColor(m.name) }" aria-hidden="true">{{ initials(m.name) }}</span>
            <span class="m-name">{{ m.name }}<template v-if="m.user_id === state.user?.id"> (вы)</template></span>
            <span v-if="m.role === 'starosta'" class="chip chip-pinned">староста</span>
          </li>
        </ul>
      </section>

      <div class="side">
        <section class="card account">
          <h2>Аккаунт</h2>
          <p class="who">
            <span class="avatar big" :style="{ background: avatarColor(state.user?.name ?? '') }" aria-hidden="true">{{ initials(state.user?.name ?? '') }}</span>
            <span>
              <strong>{{ state.user?.name }}</strong><br />
              <span class="muted">{{ state.user?.login }} · {{ isStarosta ? 'староста' : 'студент' }}</span>
            </span>
          </p>
          <div class="account-actions">
            <button v-if="ui.installPrompt" type="button" class="btn btn-tonal has-icon" @click="install">
              <AppIcon name="install_desktop" :size="18" />Установить приложение
            </button>
            <button type="button" class="btn btn-outlined has-icon" @click="logout"><AppIcon name="logout" :size="18" />Выйти</button>
          </div>
        </section>

        <section class="card data">
          <h2>Данные на этом устройстве</h2>
          <dl>
            <div>
              <dt>Последняя синхронизация</dt>
              <dd>{{ state.syncedAt ? when(new Date(state.syncedAt).toISOString()) : 'ещё не было' }}</dd>
            </div>
            <div>
              <dt>Получено в последний раз</dt>
              <dd>{{ state.lastSyncBytes ? `${kb(state.lastSyncBytes)} КБ` : 'без изменений' }}</dd>
            </div>
            <div>
              <dt>Ждут отправки</dt>
              <dd>{{ state.pending ? `${state.pending} ${plural(state.pending, 'отметка', 'отметки', 'отметок')}` : 'ничего' }}</dd>
            </div>
          </dl>
          <p class="muted note">Расписание, объявления и дедлайны хранятся в браузере, поэтому приложение открывается без интернета. При выходе они стираются.</p>
        </section>
      </div>
    </div>
  </div>
</template>

<style scoped>
.group-page {
  display: grid;
  gap: 16px;
  max-width: 1080px;
  padding: 16px 24px 32px;
}

.card {
  padding: 20px 24px;
}

.card h2 {
  font-size: 16px;
  line-height: 24px;
  font-weight: 500;
  margin-bottom: 12px;
}

.hero {
  display: flex;
  flex-wrap: wrap;
  gap: 24px;
  justify-content: space-between;
  align-items: flex-start;
  background: var(--primary-container);
  border-color: transparent;
  color: var(--on-primary-container);
}

.hero h1 {
  font-size: 32px;
  line-height: 40px;
  font-weight: 400;
}

.sub {
  margin-top: 4px;
  font-size: 15px;
}

.invite {
  display: grid;
  gap: 4px;
}

.label {
  font-size: 12px;
  font-weight: 500;
}

.code {
  font-size: 28px;
  line-height: 36px;
  font-weight: 600;
  letter-spacing: 3px;
  font-variant-numeric: tabular-nums;
  user-select: all;
}

.invite-actions {
  display: flex;
  gap: 4px;
  flex-wrap: wrap;
  margin-top: 4px;
}

.invite-actions .btn-text {
  color: var(--on-primary-container);
}

.cols {
  display: grid;
  grid-template-columns: 1fr 380px;
  gap: 16px;
  align-items: start;
}

.members ul {
  list-style: none;
  margin: 0;
  padding: 0;
  columns: 2 260px;
  column-gap: 24px;
}

.members li {
  display: flex;
  align-items: center;
  gap: 12px;
  min-height: 44px;
  break-inside: avoid;
}

.m-name {
  flex: 1;
}

.avatar {
  display: inline-grid;
  place-items: center;
  width: 32px;
  height: 32px;
  flex: none;
  border-radius: 50%;
  color: #ffffff;
  font-size: 13px;
  font-weight: 600;
}

.avatar.big {
  width: 44px;
  height: 44px;
  font-size: 16px;
}

.side {
  display: grid;
  gap: 16px;
}

.who {
  display: flex;
  gap: 12px;
  align-items: center;
}

.muted {
  color: var(--on-surface-variant);
}

.account-actions {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  margin-top: 16px;
}

.data dl {
  display: grid;
  gap: 8px;
  margin: 0;
}

.data dl div {
  display: flex;
  justify-content: space-between;
  gap: 16px;
}

.data dt {
  color: var(--on-surface-variant);
}

.data dd {
  margin: 0;
  text-align: right;
  font-weight: 500;
}

.note {
  margin-top: 12px;
  font-size: 13px;
}

@media (max-width: 900px) {
  .cols {
    grid-template-columns: 1fr;
  }
}

@media (max-width: 600px) {
  .group-page {
    padding: 12px 12px 24px;
  }

  .card {
    padding: 16px;
  }

  .hero h1 {
    font-size: 26px;
    line-height: 32px;
  }
}
</style>
