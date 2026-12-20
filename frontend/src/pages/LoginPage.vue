<script setup lang="ts">
import { ref } from 'vue'
import { errorText, login, register } from '../lib/store'
import AppLogo from '../components/AppLogo.vue'

const mode = ref<'login' | 'register'>('login')
const loginName = ref('')
const name = ref('')
const password = ref('')
const busy = ref(false)
const error = ref('')

async function submit() {
  busy.value = true
  error.value = ''
  try {
    if (mode.value === 'login') await login(loginName.value, password.value)
    else await register(loginName.value, name.value, password.value)
  } catch (e) {
    error.value = errorText(e)
  } finally {
    busy.value = false
  }
}
</script>

<template>
  <main class="auth">
    <section class="auth-card">
      <div class="brand">
        <AppLogo :size="48" />
        <h1>Пара</h1>
      </div>
      <p class="lead">Расписание, объявления и дедлайны группы. Открывается и без интернета.</p>

      <div class="segmented tabs" role="group" aria-label="Вход или регистрация">
        <button type="button" :aria-pressed="mode === 'login'" @click="mode = 'login'">Вход</button>
        <button type="button" :aria-pressed="mode === 'register'" @click="mode = 'register'">Регистрация</button>
      </div>

      <form class="form" @submit.prevent="submit">
        <label class="field">
          <span>Логин</span>
          <input v-model="loginName" class="input" autocomplete="username" required autocapitalize="off" spellcheck="false" />
        </label>
        <label v-if="mode === 'register'" class="field">
          <span>Имя и фамилия</span>
          <input v-model="name" class="input" autocomplete="name" required maxlength="80" />
        </label>
        <label class="field">
          <span>Пароль</span>
          <input
            v-model="password"
            class="input"
            type="password"
            :autocomplete="mode === 'login' ? 'current-password' : 'new-password'"
            required
            :minlength="mode === 'register' ? 8 : undefined"
          />
        </label>
        <p v-if="error" class="error-text" role="alert">{{ error }}</p>
        <button type="submit" class="btn btn-filled submit" :disabled="busy">
          {{ mode === 'login' ? 'Войти' : 'Создать аккаунт' }}
        </button>
      </form>

      <p class="demo">Демо: <code>student</code> или <code>starosta</code>, пароль <code>para2026</code></p>
    </section>
  </main>
</template>

<style scoped>
.auth {
  display: grid;
  place-items: center;
  min-height: 100dvh;
  padding: 24px 16px;
  background: var(--bg);
}

.auth-card {
  display: grid;
  gap: 20px;
  width: min(420px, 100%);
  padding: 40px 32px 32px;
  border-radius: var(--radius-xl);
  background: var(--surface);
  box-shadow: var(--elev-1);
}

.brand {
  display: flex;
  align-items: center;
  gap: 12px;
}

.brand h1 {
  font-size: 32px;
  line-height: 40px;
  font-weight: 500;
}

.lead {
  font-size: 16px;
  line-height: 24px;
  color: var(--on-surface-variant);
}

.tabs {
  display: flex;
}

.tabs button {
  flex: 1;
  justify-content: center;
}

.form {
  display: grid;
  gap: 16px;
}

.submit {
  margin-top: 4px;
  min-height: 48px;
}

.demo {
  font-size: 13px;
  color: var(--on-surface-variant);
  text-align: center;
}

code {
  font-family: inherit;
  font-weight: 600;
  color: var(--on-surface);
}

@media (max-width: 480px) {
  .auth-card {
    padding: 28px 20px 24px;
    box-shadow: none;
  }
}
</style>
