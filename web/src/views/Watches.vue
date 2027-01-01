<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { api, formatMoney, type ShopDTO, type WatchDTO } from '../api'

const shops = ref<ShopDTO[]>([])
const watches = ref<WatchDTO[]>([])
const watchUrl = ref('')
const error = ref('')

async function loadShops() {
  const shopsRes = await api.listShops()
  shops.value = shopsRes.shops
}

async function loadWatches() {
  const res = await api.listWatches()
  watches.value = res.watches
}

async function addWatch() {
  error.value = ''
  try {
    await api.createWatch(watchUrl.value)
    watchUrl.value = ''
    await loadWatches()
  } catch (err) {
    error.value = err instanceof Error ? err.message : 'failed to watch page'
  }
}

async function removeWatch(watchId: number) {
  error.value = ''
  try {
    await api.deleteWatch(watchId)
    await loadWatches()
  } catch (err) {
    error.value = err instanceof Error ? err.message : 'failed to delete watch'
  }
}

onMounted(async () => {
  try {
    await Promise.all([loadShops(), loadWatches()])
  } catch (err) {
    error.value = err instanceof Error ? err.message : 'failed to initialize watches'
  }
})
</script>

<template>
  <section>
    <h2>Watches</h2>
    <p v-if="error" class="error">{{ error }}</p>

    <form class="toolbar" @submit.prevent="addWatch">
      <input
        v-model="watchUrl"
        type="url"
        placeholder="https://shop.example/product"
        required
      />
      <button type="submit">Watch URL</button>
    </form>

    <h3>My Watches</h3>
    <table>
      <thead>
        <tr>
          <th>Product</th>
          <th>Price</th>
          <th>Stock</th>
          <th>Actions</th>
        </tr>
      </thead>
      <tbody>
        <tr v-for="w in watches" :key="w.id">
          <td>
            <RouterLink :to="`/pages/${w.page_id}/history`">
              {{ w.page?.name ?? `Page #${w.page_id}` }}
            </RouterLink>
          </td>
          <td>{{ w.page ? formatMoney(w.page.price_minor, w.page.currency) : '—' }}</td>
          <td>{{ w.page ? (w.page.in_stock ? 'In stock' : 'Out of stock') : '—' }}</td>
          <td><button type="button" @click="removeWatch(w.id)">Remove</button></td>
        </tr>
      </tbody>
    </table>

    <p v-if="shops.length > 0" class="shops">
      Enabled shops: {{ shops.map((s) => s.name).join(', ') }}
    </p>
  </section>
</template>

<style scoped>
.toolbar {
  display: flex;
  gap: 0.5rem;
  margin-bottom: 1.5rem;
}
.toolbar input {
  flex: 1;
}
table {
  width: 100%;
  border-collapse: collapse;
  margin-bottom: 1.5rem;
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
.shops {
  color: #4b5563;
  font-size: 0.875rem;
}
</style>
