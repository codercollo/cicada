<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { api, type AlertEventDTO, type WatchDTO } from '../api'

const watches = ref<WatchDTO[]>([])
const events = ref<AlertEventDTO[]>([])
const selectedWatchId = ref<number>(0)
const kind = ref<'price_below' | 'back_in_stock'>('price_below')
const thresholdDollars = ref<string>('45.00')
const currency = ref<string>('USD')
const statusMsg = ref('')
const error = ref('')

async function refresh() {
  const [wRes, eRes] = await Promise.all([api.listWatches(), api.listAlertEvents()])
  watches.value = wRes.watches
  events.value = eRes.events
  const firstWatch = watches.value[0]
  if (firstWatch && selectedWatchId.value === 0) {
    selectedWatchId.value = firstWatch.id
  }
}

async function createAlert() {
  error.value = ''
  statusMsg.value = ''
  try {
    const thresholdMinor =
      kind.value === 'price_below' ? Math.round(Number(thresholdDollars.value) * 100) : undefined
    await api.createAlert({
      watch_id: selectedWatchId.value,
      kind: kind.value,
      threshold_minor: thresholdMinor,
      currency: currency.value,
    })
    statusMsg.value = 'Alert created'
    await refresh()
  } catch (err) {
    error.value = err instanceof Error ? err.message : 'failed to create alert'
  }
}

onMounted(async () => {
  try {
    await refresh()
  } catch (err) {
    error.value = err instanceof Error ? err.message : 'failed to load alerts'
  }
})
</script>

<template>
  <section>
    <h2>Alerts</h2>
    <p v-if="error" class="error">{{ error }}</p>
    <p v-if="statusMsg" class="ok">{{ statusMsg }}</p>

    <form class="alert-form" @submit.prevent="createAlert">
      <label>
        Watch
        <select v-model.number="selectedWatchId" required>
          <option v-for="w in watches" :key="w.id" :value="w.id">
            Watch #{{ w.id }} (Page #{{ w.page_id }})
          </option>
        </select>
      </label>
      <label>
        Kind
        <select v-model="kind">
          <option value="price_below">price_below</option>
          <option value="back_in_stock">back_in_stock</option>
        </select>
      </label>
      <label v-if="kind === 'price_below'">
        Threshold
        <input v-model="thresholdDollars" type="number" step="0.01" min="0" required />
      </label>
      <label>
        Currency
        <input v-model="currency" type="text" maxlength="3" />
      </label>
      <button type="submit">Create Alert</button>
    </form>

    <h3>Recent Alert Events</h3>
    <ul>
      <li v-for="ev in events" :key="ev.id">
        Alert #{{ ev.alert_id }} — {{ ev.status }} ({{ new Date(ev.created_at).toLocaleString() }})
      </li>
    </ul>
  </section>
</template>

<style scoped>
.alert-form {
  display: flex;
  flex-wrap: wrap;
  gap: 0.75rem;
  align-items: end;
  margin-bottom: 1.5rem;
}
label {
  display: flex;
  flex-direction: column;
  gap: 0.25rem;
}
.error {
  color: #b91c1c;
}
.ok {
  color: #15803d;
}
</style>
