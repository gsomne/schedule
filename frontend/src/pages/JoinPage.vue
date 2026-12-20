<script setup lang="ts">
import { ref } from 'vue'
import { createGroup, errorText, joinGroup, logout, state } from '../lib/store'
import AppLogo from '../components/AppLogo.vue'

const code = ref('')
const name = ref('')
const now = new Date()
const termStart = ref(`${now.getMonth() >= 7 ? now.getFullYear() : now.getFullYear() - 1}-09-01`)
const busy = ref(false)
const error = ref('')

async function run(fn: () => Promise<void>) {
  busy.value = true
  error.value = ''
  try {
    await fn()
  } catch (e) {
    error.value = errorText(e)
  } finally {
    busy.value = false
  }
}
</script>

<template>
  <main class="join">
    <header class="join-head">
      <AppLogo :size="40" />
      <div>
        <h1>Здравствуйте, {{ state.user?.name.split(' ')[0] }}</h1>
        <p class="muted">Осталось присоединиться к группе.</p>
      </div>
    </header>

    <div class="options">
      <form class="card option" @submit.prevent="run(() => joinGroup(code))">
        <h2>У меня есть код</h2>
        <p class="muted">Код выдаёт староста. Регистр и дефис не важны.</p>
        <label class="field">
          <span>Код приглашения</span>
          <input v-model="code" class="input code" required placeholder="ABCD-2345" autocapitalize="characters" spellcheck="false" />
        </label>
        <button type="submit" class="btn btn-filled" :disabled="busy">Вступить</button>
      </form>

      <form class="card option" @submit.prevent="run(() => createGroup(name, termStart))">
        <h2>Я староста</h2>
        <p class="muted">Создайте группу, заполните расписание и раздайте код одногруппникам.</p>
        <label class="field">
          <span>Название группы</span>
          <input v-model="name" class="input" required maxlength="60" placeholder="ИКБО-11-24" />
        </label>
        <label class="field">
          <span>Начало семестра</span>
          <input v-model="termStart" class="input" type="date" required />
        </label>
        <button type="submit" class="btn btn-tonal" :disabled="busy">Создать группу</button>
      </form>
    </div>

    <p v-if="error" class="error-text" role="alert">{{ error }}</p>
    <button type="button" class="btn btn-text" @click="logout">Выйти из аккаунта</button>
  </main>
</template>

<style scoped>
.join {
  display: grid;
  justify-items: start;
  gap: 24px;
  max-width: 880px;
  min-height: 100dvh;
  margin: 0 auto;
  padding: 48px 24px;
  align-content: center;
}

.join-head {
  display: flex;
  gap: 16px;
  align-items: center;
}

.join-head h1 {
  font-size: 28px;
  line-height: 36px;
  font-weight: 400;
}

.muted {
  color: var(--on-surface-variant);
}

.options {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(280px, 1fr));
  gap: 16px;
  width: 100%;
}

.option {
  display: grid;
  gap: 16px;
  align-content: start;
  padding: 24px;
}

.option h2 {
  font-size: 20px;
  line-height: 28px;
  font-weight: 500;
}

.option .btn {
  justify-self: start;
}

.code {
  text-transform: uppercase;
  letter-spacing: 2px;
}
</style>
