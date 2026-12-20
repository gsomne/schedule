<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { api } from '../lib/api'
import { edit, errorText, isStarosta, markRead, notify, state } from '../lib/store'
import { openEditor } from '../lib/ui'
import { plural, when } from '../lib/format'
import AppIcon from '../components/AppIcon.vue'
import ModalDialog from '../components/ModalDialog.vue'

const route = useRoute()
const router = useRouter()

const filter = ref<'all' | 'unread' | 'important'>('all')

const sorted = computed(() =>
  [...state.announcements]
    .filter((a) => filter.value === 'all' || (filter.value === 'unread' ? !state.reads.has(a.id) : a.important))
    .sort((a, b) => Number(b.pinned) - Number(a.pinned) || b.created_at.localeCompare(a.created_at)),
)

const currentId = computed(() => (route.params.id ? Number(route.params.id) : null))
const current = computed(() => state.announcements.find((a) => a.id === currentId.value) ?? null)

// Открытое объявление считается прочитанным. Без сети отметка встанет в очередь.
watch(
  current,
  (a) => {
    if (a && !state.reads.has(a.id)) void markRead(a.id)
  },
  { immediate: true },
)

const students = computed(() => state.members.length)

function open(id: number) {
  void router.push(`/announcements/${id}`)
}

function snippet(body: string): string {
  return body.replace(/\s+/g, ' ').slice(0, 140)
}

async function remove() {
  const a = current.value
  if (!a || !confirm(`Удалить объявление «${a.title}»?`)) return
  try {
    await edit('DELETE', `/announcements/${a.id}`)
    notify('Объявление удалено')
    void router.push('/announcements')
  } catch (e) {
    notify(errorText(e))
  }
}

// Список прочитавших запрашивается с сервера по кнопке: он нужен только старосте.
const readers = ref<null | { user_id: number; name: string; read: boolean }[]>(null)
async function showReaders() {
  if (!current.value || !state.gid) return
  try {
    readers.value = await api('GET', `/api/groups/${state.gid}/announcements/${current.value.id}/reads`)
  } catch (e) {
    notify(errorText(e))
  }
}
</script>

<template>
  <div class="ann" :class="{ 'has-current': current }">
    <section class="list" aria-label="Список объявлений">
      <div class="filters" role="group" aria-label="Фильтр">
        <button type="button" class="filter" :aria-pressed="filter === 'all'" @click="filter = 'all'">Все</button>
        <button type="button" class="filter" :aria-pressed="filter === 'unread'" @click="filter = 'unread'">
          Непрочитанные
        </button>
        <button type="button" class="filter" :aria-pressed="filter === 'important'" @click="filter = 'important'">Важные</button>
      </div>

      <ul v-if="sorted.length" class="items">
        <li v-for="a in sorted" :key="a.id">
          <button type="button" class="item" :class="{ unread: !state.reads.has(a.id), active: a.id === currentId }" @click="open(a.id)">
            <span class="dot" aria-hidden="true" />
            <span class="item-main">
              <span class="item-top">
                <span class="item-title">{{ a.title }}</span>
                <span class="item-time">{{ when(a.created_at) }}</span>
              </span>
              <span class="item-snippet">{{ snippet(a.body) || 'Без текста' }}</span>
              <span v-if="a.pinned || a.important" class="item-chips">
                <span v-if="a.pinned" class="chip chip-pinned"><AppIcon name="push_pin" :size="14" />Закреплено</span>
                <span v-if="a.important" class="chip chip-important"><AppIcon name="priority_high" :size="14" />Важное</span>
              </span>
            </span>
            <span class="visually-hidden">{{ state.reads.has(a.id) ? 'прочитано' : 'не прочитано' }}</span>
          </button>
        </li>
      </ul>
      <div v-else class="empty">
        <AppIcon name="campaign" :size="40" />
        <p>{{ filter === 'all' ? 'Объявлений пока нет' : 'Здесь пусто' }}</p>
      </div>
    </section>

    <article v-if="current" class="detail">
      <header class="detail-head">
        <button type="button" class="icon-btn back" aria-label="К списку" @click="router.push('/announcements')">
          <AppIcon name="arrow_back" />
        </button>
        <span class="spacer" />
        <template v-if="isStarosta">
          <button type="button" class="icon-btn" aria-label="Изменить" :disabled="!state.online" @click="openEditor('announcement', current.id)">
            <AppIcon name="edit" />
          </button>
          <button type="button" class="icon-btn" aria-label="Удалить" :disabled="!state.online" @click="remove">
            <AppIcon name="delete" />
          </button>
        </template>
      </header>
      <h1 class="detail-title">{{ current.title }}</h1>
      <p v-if="current.pinned || current.important" class="item-chips">
        <span v-if="current.pinned" class="chip chip-pinned"><AppIcon name="push_pin" :size="14" />Закреплено</span>
        <span v-if="current.important" class="chip chip-important"><AppIcon name="priority_high" :size="14" />Важное</span>
      </p>
      <p class="byline">
        {{ current.author_name }} · {{ when(current.created_at) }}
        <template v-if="current.updated_at !== current.created_at"> · изменено</template>
      </p>
      <p class="body">{{ current.body }}</p>

      <footer v-if="isStarosta" class="readers">
        <AppIcon name="visibility" :size="20" />
        <span>
          Прочитали {{ current.read_count }} из {{ students }}
          {{ plural(students, 'участника', 'участников', 'участников') }}
        </span>
        <button type="button" class="btn btn-text" :disabled="!state.online" @click="showReaders">Кто прочитал</button>
      </footer>
    </article>
    <div v-else class="detail placeholder">
      <AppIcon name="campaign" :size="48" />
      <p>Выберите объявление слева</p>
    </div>

    <ModalDialog v-if="readers" title="Кто прочитал" @close="readers = null">
      <ul class="reader-list">
        <li v-for="r in readers" :key="r.user_id" :class="{ no: !r.read }">
          <AppIcon :name="r.read ? 'check' : 'schedule'" :size="18" />
          {{ r.name }}
        </li>
      </ul>
    </ModalDialog>
  </div>
</template>

<style scoped>
.ann {
  display: grid;
  grid-template-columns: minmax(300px, 400px) 1fr;
  height: 100%;
}

.list {
  border-right: 1px solid var(--outline-variant);
  overflow-y: auto;
}

.filters {
  display: flex;
  gap: 8px;
  padding: 16px;
  flex-wrap: wrap;
}

.filter {
  height: 32px;
  padding: 0 16px;
  border: 1px solid var(--outline);
  border-radius: var(--radius-s);
  background: transparent;
  font-weight: 500;
  font-size: 14px;
  color: var(--on-surface-variant);
}

.filter:hover {
  background: rgb(27 27 33 / 0.06);
}

.filter[aria-pressed='true'] {
  border-color: transparent;
  background: var(--secondary-container);
  color: var(--on-secondary-container);
}

.items {
  list-style: none;
  margin: 0;
  padding: 0 8px 16px;
}

.item {
  display: flex;
  gap: 12px;
  width: 100%;
  padding: 12px 16px 12px 8px;
  border: 0;
  border-radius: var(--radius-l);
  background: transparent;
  text-align: left;
}

.item:hover {
  background: var(--surface-container);
}

.item.active {
  background: var(--secondary-container);
}

.dot {
  flex: none;
  width: 8px;
  height: 8px;
  margin-top: 6px;
  border-radius: 50%;
}

.item.unread .dot {
  background: var(--primary);
}

.item-main {
  display: grid;
  grid-template-columns: minmax(0, 1fr);
  gap: 2px;
  min-width: 0;
  flex: 1;
}

.item-top {
  display: flex;
  gap: 8px;
  align-items: baseline;
}

.item-title {
  flex: 1;
  min-width: 0;
  font-size: 15px;
  line-height: 20px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.item.unread .item-title {
  font-weight: 700;
}

.item-time {
  flex: none;
  font-size: 12px;
  color: var(--on-surface-variant);
}

.item-snippet {
  color: var(--on-surface-variant);
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
  overflow: hidden;
}

.item-chips {
  display: flex;
  gap: 6px;
  margin-top: 4px;
}

.detail {
  padding: 8px 32px 32px;
  overflow-y: auto;
  max-width: 820px;
}

.detail-head {
  display: flex;
  align-items: center;
  gap: 4px;
  min-height: 48px;
}

.back {
  display: none;
}

.spacer {
  flex: 1;
}

.detail-title {
  font-size: 28px;
  line-height: 36px;
  font-weight: 400;
  margin: 4px 0 8px;
}

.byline {
  margin-top: 12px;
  color: var(--on-surface-variant);
}

.body {
  margin-top: 20px;
  font-size: 16px;
  line-height: 26px;
  white-space: pre-wrap;
  overflow-wrap: anywhere;
}

.readers {
  display: flex;
  align-items: center;
  gap: 12px;
  margin-top: 32px;
  padding: 8px 8px 8px 16px;
  border-radius: var(--radius-m);
  background: var(--surface-container);
  color: var(--on-surface-variant);
}

.readers span {
  flex: 1;
}

.placeholder {
  display: grid;
  place-content: center;
  justify-items: center;
  gap: 12px;
  max-width: none;
  color: var(--on-surface-variant);
}

.reader-list {
  list-style: none;
  margin: 0;
  padding: 0;
  display: grid;
  gap: 4px;
}

.reader-list li {
  display: flex;
  align-items: center;
  gap: 12px;
  min-height: 36px;
}

.reader-list li :deep(.icon) {
  color: var(--success);
}

.reader-list li.no {
  color: var(--on-surface-variant);
}

.reader-list li.no :deep(.icon) {
  color: var(--on-surface-variant);
}

@media (max-width: 840px) {
  .ann {
    grid-template-columns: 1fr;
  }

  .list {
    border-right: 0;
  }

  .ann.has-current .list,
  .placeholder {
    display: none;
  }

  .detail {
    padding: 4px 16px 24px;
  }

  .back {
    display: inline-grid;
  }

  .detail-title {
    font-size: 24px;
    line-height: 32px;
  }
}
</style>
