<script setup>
import { ref, computed, onMounted } from 'vue'

const servers = ref([])
const loading = ref(false)
const editingId = ref(null)
const message = ref('')

const form = ref({
  name: '',
  country: '',
  ip: '',
  hoster: '',
  payment_date: '',
  amount: '',
  currency: 'RUB'
})

const totalByCurrency = computed(() => {
  const totals = {}
  for (const s of servers.value) {
    totals[s.currency] = (totals[s.currency] || 0) + Number(s.amount)
  }
  return totals
})

async function fetchServers() {
  loading.value = true
  try {
    const res = await fetch('/api/servers')
    servers.value = await res.json()
  } catch (e) {
    showMessage('Ошибка загрузки списка серверов')
  } finally {
    loading.value = false
  }
}

async function saveServer() {
  const payload = { ...form.value, amount: parseFloat(form.value.amount) }
  const url = editingId.value ? `/api/servers/${editingId.value}` : '/api/servers'
  const method = editingId.value ? 'PUT' : 'POST'

  const res = await fetch(url, {
    method,
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(payload)
  })

  if (res.ok) {
    resetForm()
    await fetchServers()
    showMessage(editingId.value ? 'Сервер обновлен' : 'Сервер добавлен')
  }
}

function editServer(s) {
  editingId.value = s.id
  form.value = {
    name: s.name,
    country: s.country,
    ip: s.ip,
    hoster: s.hoster,
    payment_date: s.payment_date,
    amount: s.amount,
    currency: s.currency
  }
}

async function renewServer(id) {
  await fetch(`/api/servers/${id}/renew`, { method: 'POST' })
  await fetchServers()
  showMessage('Дата оплаты продлена на 1 месяц')
}

async function deleteServer(id) {
  if (!confirm('Удалить этот сервер?')) return
  await fetch(`/api/servers/${id}`, { method: 'DELETE' })
  await fetchServers()
}

async function testNtfy() {
  const res = await fetch('/api/test-ntfy', { method: 'POST' })
  if (res.ok) {
    showMessage('Тестовое уведомление отправлено в ntfy!')
  } else {
    showMessage('Ошибка отправки в ntfy. Проверьте NTFY_URL')
  }
}

function copyIP(ip) {
  navigator.clipboard.writeText(ip)
  showMessage(`IP ${ip} скопирован`)
}

function resetForm() {
  editingId.value = null
  form.value = {
    name: '',
    country: '',
    ip: '',
    hoster: '',
    payment_date: '',
    amount: '',
    currency: 'RUB'
  }
}

function showMessage(text) {
  message.value = text
  setTimeout(() => (message.value = ''), 3000)
}

function badgeClass(days) {
  if (days < 0) return 'badge-danger'
  if (days <= 3) return 'badge-warn'
  return 'badge-ok'
}

onMounted(fetchServers)
</script>

<template>
  <div class="container">
    <header class="header">
      <div>
        <h1>VPS Tracker</h1>
        <p class="subtitle">Контроль серверов и дат продления</p>
      </div>
      <div class="header-actions">
        <div class="totals" v-if="Object.keys(totalByCurrency).length">
          <span v-for="(sum, cur) in totalByCurrency" :key="cur" class="total-pill">
            Итого: <b>{{ sum.toFixed(2) }} {{ cur }}</b>
          </span>
        </div>
        <button class="btn btn-secondary" @click="testNtfy">Тест ntfy</button>
      </div>
    </header>

    <div v-if="message" class="toast">{{ message }}</div>

    <form class="card form-grid" @submit.prevent="saveServer">
      <input v-model="form.name" placeholder="Название (напр. VPN Germany)" required />
      <input v-model="form.country" placeholder="Страна (напр. Германия)" required />
      <input v-model="form.ip" placeholder="IP адрес (185.x.x.x)" required />
      <input v-model="form.hoster" placeholder="Хостер (Hetzner, Aeza...)" required />
      <input v-model="form.payment_date" type="date" required />
      <div class="amount-group">
        <input v-model="form.amount" type="number" step="0.01" placeholder="Сумма" required />
        <select v-model="form.currency">
          <option value="RUB">RUB</option>
          <option value="EUR">EUR</option>
          <option value="USD">USD</option>
        </select>
      </div>
      <div class="form-buttons">
        <button type="submit" class="btn btn-primary">
          {{ editingId ? 'Сохранить' : 'Добавить VPS' }}
        </button>
        <button v-if="editingId" type="button" class="btn btn-secondary" @click="resetForm">
          Отмена
        </button>
      </div>
    </form>

    <div class="card table-wrapper">
      <table v-if="servers.length">
        <thead>
          <tr>
            <th>Название</th>
            <th>Страна</th>
            <th>IP</th>
            <th>Хостер</th>
            <th>Дата оплаты</th>
            <th>Сумма</th>
            <th>Действия</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="s in servers" :key="s.id">
            <td><b>{{ s.name }}</b></td>
            <td>{{ s.country }}</td>
            <td>
              <span class="ip-chip" @click="copyIP(s.ip)" title="Нажмите, чтобы скопировать">
                {{ s.ip }}
              </span>
            </td>
            <td>{{ s.hoster }}</td>
            <td>
              <span>{{ s.payment_date }}</span>
              <span :class="['badge', badgeClass(s.days_left)]">
                {{ s.days_left < 0 ? `просрочено ${-s.days_left} д.` : `${s.days_left} д.` }}
              </span>
            </td>
            <td><b>{{ Number(s.amount).toFixed(2) }} {{ s.currency }}</b></td>
            <td class="actions">
              <button class="btn-sm btn-green" @click="renewServer(s.id)" title="Оплачено (+1 месяц)">
                +1 мес.
              </button>
              <button class="btn-sm" @click="editServer(s)">✎</button>
              <button class="btn-sm btn-red" @click="deleteServer(s.id)">✕</button>
            </td>
          </tr>
        </tbody>
      </table>
      <p v-else class="empty">Список серверов пуст. Добавьте первый VPS выше.</p>
    </div>
  </div>
</template>

<style>
:root {
  --bg: #0f172a;
  --card: #1e293b;
  --border: #334155;
  --text: #f1f5f9;
  --muted: #94a3b8;
  --primary: #3b82f6;
}
* { box-sizing: border-box; }
body {
  margin: 0;
  font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, sans-serif;
  background: var(--bg);
  color: var(--text);
}
.container { max-width: 1100px; margin: 0 auto; padding: 24px 16px; }
.header { display: flex; justify-content: space-between; align-items: center; margin-bottom: 20px; flex-wrap: wrap; gap: 12px; }
h1 { margin: 0; font-size: 24px; }
.subtitle { margin: 4px 0 0; color: var(--muted); font-size: 14px; }
.header-actions { display: flex; align-items: center; gap: 12px; }
.total-pill { background: var(--card); border: 1px solid var(--border); padding: 6px 12px; border-radius: 8px; font-size: 14px; margin-right: 8px; }
.card { background: var(--card); border: 1px solid var(--border); border-radius: 12px; padding: 16px; margin-bottom: 20px; }
.form-grid { display: grid; grid-template-columns: repeat(auto-fit, minmax(160px, 1fr)); gap: 10px; }
input, select {
  background: var(--bg); border: 1px solid var(--border); color: var(--text);
  padding: 9px 12px; border-radius: 8px; font-size: 14px; width: 100%;
}
.amount-group { display: flex; gap: 6px; }
.amount-group select { width: 85px; }
.form-buttons { display: flex; gap: 8px; }
.btn { padding: 9px 16px; border: none; border-radius: 8px; cursor: pointer; font-weight: 600; font-size: 14px; }
.btn-primary { background: var(--primary); color: #fff; width: 100%; }
.btn-secondary { background: #334155; color: #fff; }
.table-wrapper { overflow-x: auto; }
table { width: 100%; border-collapse: collapse; text-align: left; font-size: 14px; }
th, td { padding: 12px 10px; border-bottom: 1px solid var(--border); }
th { color: var(--muted); font-weight: 600; }
.ip-chip { background: var(--bg); padding: 4px 8px; border-radius: 6px; font-family: monospace; cursor: pointer; border: 1px solid var(--border); }
.badge { display: inline-block; margin-left: 8px; padding: 2px 8px; border-radius: 12px; font-size: 12px; font-weight: 600; }
.badge-ok { background: rgba(34, 197, 94, 0.15); color: #4ade80; }
.badge-warn { background: rgba(234, 179, 8, 0.15); color: #facc15; }
.badge-danger { background: rgba(239, 68, 68, 0.15); color: #f87171; }
.actions { display: flex; gap: 6px; }
.btn-sm { background: #334155; color: #fff; border: none; padding: 5px 9px; border-radius: 6px; cursor: pointer; font-size: 12px; }
.btn-green { background: #15803d; }
.btn-red { background: #b91c1c; }
.toast { position: fixed; bottom: 20px; right: 20px; background: #2563eb; color: #fff; padding: 10px 16px; border-radius: 8px; font-size: 14px; z-index: 100; }
.empty { text-align: center; color: var(--muted); padding: 20px; }
</style>
