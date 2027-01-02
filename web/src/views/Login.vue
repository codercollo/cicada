<script setup lang="ts">
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import { api, setToken } from '../api'

const router = useRouter()
const mode = ref<'login' | 'register'>('login')
const email = ref('')
const password = ref('')
const error = ref('')
const loading = ref(false)

async function submit() {
  error.value = ''
  loading.value = true
  try {
    if (mode.value === 'register') {
      await api.register(email.value, password.value)
    }
    const res = await api.login(email.value, password.value)
    setToken(res.access_token)
    await router.push('/watches')
  } catch (err) {
    error.value = err instanceof Error ? err.message : 'authentication failed'
  } finally {
    loading.value = false
  }
}
</script>

<template>
  <section class="auth-card">
    <div class="ascii-frame">
      <pre class="ascii-mark" aria-label="Cicada web spider"> /\_/\\
( o.o )
 > ^ &lt; </pre>
    </div>
    <h1>Cicada</h1>
    <form @submit.prevent="submit">
      <label>
        Email
        <input v-model="email" type="email" required autocomplete="email" />
      </label>
      <label>
        Password
        <input
          v-model="password"
          type="password"
          required
          minlength="8"
          autocomplete="current-password"
        />
      </label>
      <p v-if="error" class="error">[ERR: {{ error }}]</p>
      <button type="submit" :disabled="loading">
        {{ loading ? 'Working...' : mode === 'login' ? 'Sign in' : 'Register & sign in' }}
      </button>
    </form>
    <button type="button" class="link" @click="mode = mode === 'login' ? 'register' : 'login'">
      {{ mode === 'login' ? 'Need an account? Register' : 'Already have an account? Sign in' }}
    </button>
  </section>
</template>

