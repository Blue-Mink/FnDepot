<script setup>
/* 按应用加速（默认关闭，高风险）：仅对勾选的、有独立服务账号的原生应用建立
 * UID 级透明代理，只劫持 GitHub 系域名；Docker 容器流量不受此规则约束。
 * 开启前必须在本机/手机安装 CA 证书，否则应用仅能直连（不断网）。 */
import { ref, onMounted, computed } from 'vue'
import { useMessage } from 'naive-ui'
import { api } from '../api'

const message = useMessage()
const status = ref(null)
const selected = ref([])
const caFallback = ref(true)
const busy = ref(false)
const expanded = ref(false)
const COLLAPSE_LIMIT = 8

async function load() {
  try {
    const st = await api('/api/appaccel')
    status.value = st
    selected.value = (st.selected_apps || []).slice()
    caFallback.value = st.ca_fallback !== false
  } catch (e) { message.error(e.message) }
}
onMounted(load)

const appsWithUID = computed(() => (status.value?.apps || []).filter((a) => a.has_uid))
const visibleApps = computed(() => expanded.value ? appsWithUID.value : appsWithUID.value.slice(0, COLLAPSE_LIMIT))

function toggle(name) {
  const i = selected.value.indexOf(name)
  if (i >= 0) selected.value.splice(i, 1)
  else selected.value.push(name)
}

async function setEnabled(enabled) {
  if (busy.value) return
  if (enabled && !selected.value.length) { message.warning('请至少勾选一个应用'); return }
  busy.value = true
  try {
    const st = await api('/api/appaccel', {
      method: 'PUT',
      body: { enabled, selected_apps: enabled ? selected.value.slice() : [], ca_fallback: caFallback.value },
    })
    status.value = st
    message.success(enabled ? '已开启按应用加速' : '已关闭并撤销规则')
  } catch (e) { message.error(e.message) }
  finally { busy.value = false }
}

</script>

<template>
  <section class="card acc-card">
    <div class="card-head">
      <h2>按应用加速</h2>
      <span class="badge" :class="status?.enabled ? 'ok' : ''">{{ status?.enabled ? '已开启' : '未开启' }}</span>
    </div>
    <div class="card-body">
      <p class="notice">仅对勾选的独立账号原生应用生效，只代理 GitHub 系域名；Docker 容器不受影响。</p>

      <div v-if="appsWithUID.length" class="acc-list">
        <label v-for="a in visibleApps" :key="a.name" class="acc-item">
          <input type="checkbox" :checked="selected.includes(a.name)" @change="toggle(a.name)" />
          <span class="acc-item-main">
            <span class="acc-item-name">{{ a.display_name || a.name }}</span>
            <span class="acc-item-sub">{{ a.name }} · uid {{ a.uid }}</span>
          </span>
        </label>
      </div>
      <p v-else class="notice">未发现带独立服务账号的应用</p>

      <button v-if="appsWithUID.length > COLLAPSE_LIMIT" class="btn sm acc-more" @click="expanded = !expanded">
        {{ expanded ? '收起列表' : '展开全部 ' + appsWithUID.length + ' 个应用' }}
      </button>

      <label class="acc-opt">
        <input type="checkbox" v-model="caFallback" />
        <span>未装 CA 证书时回退直连（不断网）</span>
      </label>

      <div class="acc-actions">
        <button class="btn primary" :disabled="busy || status?.enabled" @click="setEnabled(true)">
          {{ busy ? '处理中…' : '应用并开启' }}
        </button>
        <button class="btn" :disabled="busy || !status?.enabled" @click="setEnabled(false)">关闭</button>
      </div>

      <p class="notice">开启前请在「证书」卡片安装 CA 证书；仅代理 GitHub 域名，其他网站直连。</p>
    </div>
  </section>
</template>

<style scoped>
.acc-list { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); column-gap: 16px; }
.acc-item { display: flex; align-items: center; gap: 10px; min-width: 0; padding: 10px 0; border-top: 0.5px solid var(--hairline); cursor: pointer; }
.acc-item:nth-child(-n+2) { border-top: 0; }
.acc-item:hover { background: var(--hover); }
.acc-item input { flex: none; accent-color: var(--accent); }
.acc-item-main { min-width: 0; flex: 1; display: flex; flex-direction: column; gap: 1px; }
.acc-item-name { font-size: 13px; font-weight: 600; }
.acc-item-sub { font-size: 11px; color: var(--fg3); overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.acc-more { align-self: flex-start; }
.acc-opt { display: flex; align-items: center; gap: 8px; font-size: 12px; color: var(--fg2); cursor: pointer; }
.acc-opt input { accent-color: var(--accent); }
.acc-actions { display: flex; gap: 8px; }
.acc-actions .btn { flex: 1; }
@media (max-width: 560px) {
  .acc-list { grid-template-columns: 1fr; }
  .acc-item:nth-child(n+2) { border-top: 0.5px solid var(--hairline); }
}
</style>
