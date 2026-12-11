<script setup>
import { ref, computed, onMounted } from "vue";
import { getFlagUrl } from "./flags.js";

const servers = ref([]);
const editingId = ref(null);
const searchQuery = ref("");
const filterStatus = ref("all");
const toast = ref({ show: false, text: "", type: "info" });

const form = ref({
  name: "",
  country: "",
  ip: "",
  hoster: "",
  payment_date: "",
  amount: "",
  currency: "RUB",
});

const totalByCurrency = computed(() => {
  const totals = {};
  for (const s of servers.value) {
    totals[s.currency] = (totals[s.currency] || 0) + Number(s.amount);
  }
  return totals;
});

const urgentCount = computed(
  () => servers.value.filter((s) => s.days_left <= 3).length,
);

const filteredServers = computed(() => {
  return servers.value.filter((s) => {
    const q = searchQuery.value.toLowerCase().trim();
    const match =
      !q ||
      s.name.toLowerCase().includes(q) ||
      s.country.toLowerCase().includes(q) ||
      s.ip.toLowerCase().includes(q) ||
      s.hoster.toLowerCase().includes(q);
    if (!match) return false;
    if (filterStatus.value === "soon")
      return s.days_left >= 0 && s.days_left <= 3;
    if (filterStatus.value === "overdue") return s.days_left < 0;
    return true;
  });
});

async function fetchServers() {
  try {
    const res = await fetch("/api/servers");
    if (!res.ok) throw new Error();
    servers.value = await res.json();
  } catch {
    notify("Ошибка загрузки списка серверов", "error");
  }
}

async function saveServer() {
  const numericAmount = parseFloat(String(form.value.amount).replace(",", "."));
  if (isNaN(numericAmount) || numericAmount < 0) {
    notify("Введите корректную сумму", "error");
    return;
  }
  const url = editingId.value
    ? `/api/servers/${editingId.value}`
    : "/api/servers";
  const method = editingId.value ? "PUT" : "POST";
  try {
    const res = await fetch(url, {
      method,
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ ...form.value, amount: numericAmount }),
    });
    if (!res.ok) throw new Error();
    const wasEdit = Boolean(editingId.value);
    resetForm();
    await fetchServers();
    notify(wasEdit ? "Изменения сохранены" : "Сервер добавлен", "success");
  } catch {
    notify("Ошибка сохранения", "error");
  }
}

function editServer(s) {
  editingId.value = s.id;
  form.value = {
    name: s.name,
    country: s.country,
    ip: s.ip,
    hoster: s.hoster,
    payment_date: s.payment_date,
    amount: String(s.amount),
    currency: s.currency,
  };
  window.scrollTo({ top: 0, behavior: "smooth" });
}

async function renewServer(s) {
  const res = await fetch(`/api/servers/${s.id}/renew`, { method: "POST" });
  if (res.ok) {
    await fetchServers();
    notify(`«${s.name}» продлен на 1 месяц`, "success");
  }
}

async function deleteServer(s) {
  if (!confirm(`Удалить сервер «${s.name}»?`)) return;
  const res = await fetch(`/api/servers/${s.id}`, { method: "DELETE" });
  if (res.ok) {
    if (editingId.value === s.id) resetForm();
    await fetchServers();
    notify("Сервер удален", "info");
  }
}

async function testNtfy() {
  const res = await fetch("/api/test-ntfy", { method: "POST" });
  notify(
    res.ok ? "Уведомление отправлено в ntfy" : "Ошибка отправки в ntfy",
    res.ok ? "success" : "error",
  );
}

function copyIP(ip) {
  navigator.clipboard.writeText(ip);
  notify(`IP ${ip} скопирован`, "info");
}

function resetForm() {
  editingId.value = null;
  form.value = {
    name: "",
    country: "",
    ip: "",
    hoster: "",
    payment_date: "",
    amount: "",
    currency: "RUB",
  };
}

let timer = null;
function notify(text, type = "info") {
  toast.value = { show: true, text, type };
  clearTimeout(timer);
  timer = setTimeout(() => {
    toast.value.show = false;
  }, 3000);
}

function formatDate(d) {
  if (!d) return "";
  const [y, m, day] = d.split("-");
  return `${day}.${m}.${y}`;
}

function daysLabel(days) {
  if (days < 0) return `Просрочено ${-days} дн.`;
  if (days === 0) return "Сегодня";
  if (days === 1) return "Завтра";
  return `Через ${days} дн.`;
}

function badgeClass(days) {
  if (days < 0) return "badge-danger";
  if (days <= 3) return "badge-warn";
  return "badge-ok";
}

onMounted(fetchServers);
</script>

<template>
  <div class="layout">
    <div v-if="toast.show" :class="['toast', `toast-${toast.type}`]">
      {{ toast.text }}
    </div>

    <div class="container">
      <header class="topbar">
        <div class="brand">
          <div class="logo-box">VPS</div>
          <div>
            <h1>VPS Tracker</h1>
            <p class="subtitle">Мониторинг серверов и контроль сроков оплаты</p>
          </div>
        </div>
        <button class="btn btn-outline" @click="testNtfy">Тест ntfy</button>
      </header>

      <section class="stats-grid">
        <div class="stat-card">
          <span class="stat-label">Всего серверов</span>
          <span class="stat-value">{{ servers.length }}</span>
        </div>
        <div class="stat-card">
          <span class="stat-label">Скоро оплата (≤ 3 дн.)</span>
          <span :class="['stat-value', urgentCount > 0 ? 'text-warn' : '']">{{
            urgentCount
          }}</span>
        </div>
        <div class="stat-card stat-card-wide">
          <span class="stat-label">Расходы в месяц</span>
          <div class="currency-list" v-if="Object.keys(totalByCurrency).length">
            <span
              v-for="(sum, cur) in totalByCurrency"
              :key="cur"
              class="stat-value"
            >
              {{
                sum.toLocaleString("ru-RU", {
                  minimumFractionDigits: 2,
                  maximumFractionDigits: 2,
                })
              }}
              <small>{{ cur }}</small>
            </span>
          </div>
          <span v-else class="stat-value muted">0.00 RUB</span>
        </div>
      </section>

      <section class="panel">
        <div class="panel-header">
          <h2>
            {{ editingId ? "Редактирование сервера" : "Добавить новый сервер" }}
          </h2>
          <span v-if="editingId" class="edit-indicator">Режим правки</span>
        </div>

        <form class="server-form" @submit.prevent="saveServer">
          <div class="form-row">
            <div class="field">
              <label>Название</label>
              <input v-model="form.name" placeholder="VPN Germany" required />
            </div>
            <div class="field">
              <label>Страна</label>
              <input v-model="form.country" placeholder="Германия" required />
            </div>
            <div class="field">
              <label>IP-адрес</label>
              <input v-model="form.ip" placeholder="185.120.45.10" required />
            </div>
          </div>

          <div class="form-row form-row-bottom">
            <div class="field">
              <label>Хостер</label>
              <input
                v-model="form.hoster"
                placeholder="Hetzner, Aeza..."
                required
              />
            </div>
            <div class="field">
              <label>Дата платежа</label>
              <input v-model="form.payment_date" type="date" required />
            </div>
            <div class="field">
              <label>Сумма платежа</label>
              <div class="money-input">
                <input
                  v-model="form.amount"
                  type="number"
                  step="0.01"
                  min="0"
                  placeholder="450.00"
                  required
                />
                <select v-model="form.currency">
                  <option value="RUB">RUB</option>
                  <option value="EUR">EUR</option>
                  <option value="USD">USD</option>
                </select>
              </div>
            </div>
            <div class="form-submit-group">
              <button type="submit" class="btn btn-primary">
                {{ editingId ? "Сохранить" : "Добавить" }}
              </button>
              <button
                v-if="editingId"
                type="button"
                class="btn btn-ghost"
                @click="resetForm"
              >
                Отмена
              </button>
            </div>
          </div>
        </form>
      </section>

      <section class="panel">
        <div class="table-toolbar">
          <div class="filter-tabs">
            <button
              :class="['tab', filterStatus === 'all' && 'active']"
              @click="filterStatus = 'all'"
            >
              Все ({{ servers.length }})
            </button>
            <button
              :class="['tab', filterStatus === 'soon' && 'active']"
              @click="filterStatus = 'soon'"
            >
              Скоро оплата
            </button>
            <button
              :class="['tab', filterStatus === 'overdue' && 'active']"
              @click="filterStatus = 'overdue'"
            >
              Просроченные
            </button>
          </div>
          <input
            v-model="searchQuery"
            class="search-input"
            placeholder="Поиск по имени, IP, хостеру..."
          />
        </div>

        <div class="grid-table" v-if="filteredServers.length">
          <div class="grid-head">
            <div>Сервер</div>
            <div>Страна</div>
            <div>IP-адрес</div>
            <div>Хостер</div>
            <div>Следующий платеж</div>
            <div>Сумма</div>
            <div class="text-right">Действия</div>
          </div>

          <div class="grid-row" v-for="s in filteredServers" :key="s.id">
            <div class="col-name">{{ s.name }}</div>
            <div class="muted country-cell">
              <img
                v-if="getFlagUrl(s.country)"
                :src="getFlagUrl(s.country)"
                :alt="s.country"
                class="country-flag"
                @error="$event.target.style.display = 'none'"
              />
              <span>{{ s.country }}</span>
            </div>

            <div>
              <span
                class="ip-badge"
                @click="copyIP(s.ip)"
                title="Нажмите, чтобы скопировать"
                >{{ s.ip }}</span
              >
            </div>
            <div>{{ s.hoster }}</div>
            <div class="date-cell">
              <span>{{ formatDate(s.payment_date) }}</span>
              <span :class="['status-pill', badgeClass(s.days_left)]">{{
                daysLabel(s.days_left)
              }}</span>
            </div>
            <div class="col-price">
              {{
                Number(s.amount).toLocaleString("ru-RU", {
                  minimumFractionDigits: 2,
                  maximumFractionDigits: 2,
                })
              }}
              <span class="currency-tag">{{ s.currency }}</span>
            </div>
            <div class="row-actions">
              <button class="action-btn action-renew" @click="renewServer(s)">
                +1 мес.
              </button>
              <button class="action-btn action-edit" @click="editServer(s)">
                Изм.
              </button>
              <button class="action-btn action-del" @click="deleteServer(s)">
                Удалить
              </button>
            </div>
          </div>
        </div>
        <div class="empty-state" v-else>
          {{
            servers.length === 0
              ? "Список серверов пока пуст."
              : "По вашему запросу ничего не найдено."
          }}
        </div>
      </section>
    </div>
  </div>
</template>
