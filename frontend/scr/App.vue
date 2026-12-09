<template>
  <div class="container">
    <header>
      <h1>Учёт VPS</h1>
      <span v-if="currentUser" class="user">👤 {{ currentUser }}</span>
    </header>

    <form @submit.prevent="saveVPS" class="card">
      <h2>{{ editingId ? 'Редактировать' : 'Добавить' }} сервер</h2>
      <div class="grid">
        <input v-model="form.name" placeholder="Название" required />
        <input v-model="form.country" placeholder="Страна" required />
        <input v-model="form.ip" placeholder="IP" required />
        <input v-model="form.hoster" placeholder="Хостер" required />
        <input v-model="form.payment_date" type="date" required />
        <input v-model.number="form.amount" type="number" step="0.01" min="0" placeholder="Сумма" required />
      </div>
      <div class="actions">
        <button type="submit">{{ editingId ? 'Сохранить' : 'Добавить' }}</button>
        <button v-if="editingId" type="button" @click="cancelEdit">Отмена</button>
      </div>
    </form>

    <table class="card">
      <thead>
        <tr>
          <th>Название</th>
          <th>Страна</th>
          <th>IP</th>
          <th>Хостер</th>
          <th>Дата платежа</th>
          <th>Сумма</th>
          <th>Статус</th>
          <th></th>
        </tr>
      </thead>
      <tbody>
        <tr v-for="v in vpsList" :key="v.id">
          <td>{{ v.name }}</td>
          <td>{{ v.country }}</td>
          <td>{{ v.ip }}</td>
          <td>{{ v.hoster }}</td>
          <td>{{ v.payment_date }}</td>
          <td>{{ Number(v.amount).toFixed(2) }}</td>
          <td>
            <span :class="['badge', statusClass(v.payment_date)]">
              {{ statusText(v.payment_date) }}
            </span>
          </td>
          <td class="cell-actions">
            <button @click="editVPS(v)" title="Редактировать">✏️</button>
            <button @click="deleteVPS(v.id)" title="Удалить">🗑️</button>
          </td>
        </tr>
        <tr v-if="!vpsList.length">
          <td colspan="8" class="empty">Серверов пока нет — добавьте первый</td>
        </tr>
      </tbody>
    </table>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'

const vpsList = ref([])
const editingId = ref(null)
const currentUser = ref('')
const api = '/api/vps'

const emptyForm = () => ({
  name: '', country: '', ip: '', hoster: '', payment_date: '', amount: 0
})

const form = ref(emptyForm())

async function fetchVPS() {
  const res = await fetch(api)
  if (!res.ok) return
  vpsList.value = await res.json()
}

async function saveVPS() {
  const method = editingId.value ? 'PUT' : 'POST'
  const url = editingId.value ? `${api}/${editingId.value}` : api
  const res = await fetch(url, {
    method,
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(form.value)
  })
  if (!res.ok) {
    alert('Ошибка сохранения: ' + (await res.text()))
    return
  }
  cancelEdit()
  await fetchVPS()
}

function editVPS(v) {
  editingId.value = v.id
  form.value = { ...v, amount: Number(v.amount) }
}

function cancelEdit() {
  editingId.value = null
  form.value = emptyForm()
}

async function deleteVPS(id) {
  if (!confirm('Удалить сервер?')) return
  await fetch(`${api}/${id}`, { method: 'DELETE' })
  await fetchVPS()
}

function daysLeft(dateStr) {
  const today = new Date(); today.setHours(0, 0, 0, 0)
  const d = new Date(dateStr); d.setHours(0, 0, 0, 0)
  return Math.round((d - today) / (1000 * 60 * 60 * 24))
}

function statusText(dateStr) {
  const d = daysLeft(dateStr)
  if (d < 0) return 'просрочено'
  if (d === 0) return 'сегодня'
  if (d <= 3) return `через ${d} дн.`
  return `через ${d} дн.`
}

function statusClass(dateStr) {
  const d = daysLeft(dateStr)
  if (d < 0) return 'badge-red'
  if (d <= 3) return 'badge-yellow'
  return 'badge-green'
}

onMounted(fetchVPS)
</script>

<style>
* { box-sizing: border-box; }
body { margin: 0; background: #f4f5f7; }
.container { max-width: 1100px; margin: 2rem auto; padding: 0 1rem; font-family: system-ui, sans-serif; }
header { display: flex; justify-content: space-between; align-items: center; margin-bottom: 1.5rem; }
.user { color: #555; font-size: 0.95rem; }
.card { background: #fff; padding: 1.25rem; border-radius: 10px; margin-bottom: 1.5rem; box-shadow: 0 1px 3px rgba(0,0,0,.08); }
h1 { margin: 0; }
h2 { margin-top: 0; font-size: 1.1rem; color: #333; }
.grid { display: grid; grid-template-columns: repeat(auto-fit, minmax(180px, 1fr)); gap: 0.5rem; }
input, button { padding: 0.55rem 0.75rem; border-radius: 6px; border: 1px solid #ccc; font-size: 0.95rem; }
input { width: 100%; }
button { cursor: pointer; background: #2563eb; color: #fff; border: none; }
button:hover { background: #1d4ed8; }
.actions { margin-top: 0.75rem; display: flex; gap: 0.5rem; }
.actions button[type="button"] { background: #6b7280; }
table { width: 100%; border-collapse: collapse; }
th, td { padding: 0.6rem; text-align: left; border-bottom: 1px solid #eee; font-size: 0.92rem; }
th { background: #fafafa; font-weight: 600; color: #444; }
.cell-actions button { background: transparent; color: inherit; padding: 0.25rem 0.4rem; }
.cell-actions button:hover { background: #f0f0f0; }
.empty { text-align: center; color: #888; padding: 1.5rem; }
.badge { display: inline-block; padding: 0.2rem 0.55rem; border-radius: 999px; font-size: 0.8rem; }
.badge-green { background: #dcfce7; color: #166534; }
.badge-yellow { background: #fef9c3; color: #854d0e; }
.badge-red { background: #fee2e2; color: #991b1b; }
</style>
