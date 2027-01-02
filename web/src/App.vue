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
      <div class="ascii-frame">
        <pre class="ascii-mark" aria-label="Cicada web spider"> /\_/\\
( o.o )
 > ^ &lt; </pre>
      </div>
      <nav class="nav">
        <RouterLink to="/watches">[WATCHES]</RouterLink>
        <RouterLink to="/alerts">[ALERTS]</RouterLink>
        <button v-if="isAuthed" type="button" @click="logout">[SIGN OUT]</button>
      </nav>
    </header>
    <main class="content">
      <RouterView />
    </main>
  </div>
</template>

