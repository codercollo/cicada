<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useRoute } from 'vue-router'
import { api, formatMoney, type ObservationDTO } from '../api'

const route = useRoute()
const pageId = Number(route.params.id)
const observations = ref<ObservationDTO[]>([])
const error = ref('')

onMounted(async () => {
  try {
    const res = await api.getPageHistory(pageId)
    observations.value = res.observations
  } catch (err) {
    error.value = err instanceof Error ? err.message : 'failed to load history'
  }
})
</script>

<template>
  <section>
    <h2>Observation History — Page #{{ pageId }}</h2>
    <p v-if="error" class="error">{{ error }}</p>
    <table>
      <thead>
        <tr>
          <th>Observed At</th>
          <th>Price</th>
          <th>Stock</th>
        </tr>
      </thead>
      <tbody>
        <tr v-for="o in observations" :key="o.id">
          <td>{{ new Date(o.observed_at).toLocaleString() }}</td>
          <td>{{ formatMoney(o.price_minor, o.currency) }}</td>
          <td>{{ o.in_stock ? 'In stock' : 'Out of stock' }}</td>
        </tr>
      </tbody>
    </table>
  </section>
</template>

<style scoped>
table {
  width: 100%;
  border-collapse: collapse;
}
th,
td {
  text-align: left;
  padding: 0.5rem;
  border-bottom: 1px solid #e5e7eb;
}
.error {
  color: #b91c1c;
}
</style>
