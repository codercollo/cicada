<script setup lang="ts">
import { computed } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { getToken, setToken } from './api'

const route = useRoute()
const router = useRouter()

const isAuthed = computed(() => Boolean(getToken()))

function logout() {
  setToken(null)
  router.push('/login')
}
</script>

<template>
  <div class="shell">
    <header v-if="route.name !== 'login'" class="topbar">
      <nav class="nav">
        <RouterLink to="/watches">Watches</RouterLink>
        <RouterLink to="/alerts">Alerts</RouterLink>
      </nav>
      <button v-if="isAuthed" type="button" @click="logout">Sign out</button>
    </header>
    <main class="content">
      <RouterView />
    </main>
  </div>
</template>

<style scoped>
.shell {
  font-family:
    system-ui,
    -apple-system,
    sans-serif;
  max-width: 960px;
  margin: 0 auto;
  padding: 1.5rem;
}
.topbar {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 1.5rem;
  border-bottom: 1px solid #e5e7eb;
  padding-bottom: 0.75rem;
}
.nav {
  display: flex;
  gap: 1rem;
}
</style>
