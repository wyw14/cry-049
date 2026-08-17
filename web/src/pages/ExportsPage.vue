<template>
  <div>
    <h2>导出审批</h2>
    <div class="card">
      <h3>提交导出申请</h3>
      <div style="display: grid; grid-template-columns: repeat(2, 1fr); gap: 8px;">
        <label>方案 ID：<input type="text" v-model="form.scheme_id" placeholder="scheme-spring-2026" /></label>
        <label>用途：
          <select v-model="form.purpose">
            <option value="presentation">展示</option>
            <option value="manufacturing">生产</option>
            <option value="client">客户</option>
            <option value="archive">归档</option>
          </select>
        </label>
        <label>生效起：<input type="datetime-local" v-model="validFromInput" /></label>
        <label>生效止：<input type="datetime-local" v-model="validUntilInput" /></label>
        <label>水印文本：<input type="text" v-model="form.watermark.text" /></label>
        <label>水印透明度：<input type="number" v-model.number="form.watermark.opacity" min="0" max="100" /></label>
        <label>幂等键：<input type="text" v-model="form.idempotency_key" placeholder="idem-1" /></label>
        <label>备注：<input type="text" v-model="form.notes" /></label>
      </div>
      <p><button class="btn btn-primary" @click="apply">提交申请</button></p>
    </div>

    <div class="card">
      <h3>导出申请列表</h3>
      <table>
        <thead>
          <tr>
            <th>ID</th>
            <th>方案</th>
            <th>用途</th>
            <th>状态</th>
            <th>有效期</th>
            <th>水印</th>
            <th>操作</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="e in exports" :key="e.id">
            <td>{{ e.id }}</td>
            <td>{{ e.scheme_id }}</td>
            <td>{{ e.purpose }}</td>
            <td><span :class="`tag tag-${e.status}`">{{ statusLabel(e.status) }}</span></td>
            <td>{{ e.valid_from }} → {{ e.valid_until }}</td>
            <td>{{ e.watermark?.enabled ? '✓' : '×' }}</td>
            <td>
              <button class="btn btn-primary" @click="approve(e.id)" :disabled="e.status !== 'pending'">批准</button>
              <button class="btn" @click="reject(e.id)" :disabled="e.status !== 'pending'">驳回</button>
              <button class="btn" @click="issue(e.id)" :disabled="e.status !== 'approved'">签发</button>
              <button class="btn btn-danger" @click="revoke(e.id)" :disabled="e.status !== 'issued' && e.status !== 'approved'">撤销</button>
            </td>
          </tr>
          <tr v-if="exports.length === 0"><td colspan="7">暂无导出申请</td></tr>
        </tbody>
      </table>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { listExports, createExport, approveExport, rejectExport, issueExport, revokeExport } from '@/api/client'

const validFromInput = ref('')
const validUntilInput = ref('')
const form = ref({
  scheme_id: 'scheme-spring-2026',
  purpose: 'presentation',
  notes: '',
  watermark: { enabled: true, text: '内部使用', opacity: 30, position: 'center' },
  idempotency_key: ''
})
const exports = ref<any[]>([])

function statusLabel(s: string): string {
  return ({
    pending: '待审批', approved: '已批准', rejected: '已驳回', expired: '已过期', revoked: '已撤销', issued: '已签发'
  } as Record<string, string>)[s] || s
}

async function load() {
  const res = await listExports({ page: 1, page_size: 100 })
  exports.value = res.items || []
}

async function apply() {
  const payload: any = { ...form.value, applicant_id: 'user-admin' }
  payload.valid_from = new Date(validFromInput.value).toISOString()
  payload.valid_until = new Date(validUntilInput.value).toISOString()
  await createExport(payload)
  await load()
}

async function approve(id: string) { await approveExport(id); await load() }
async function reject(id: string) { await rejectExport(id); await load() }
async function issue(id: string) { await issueExport(id); await load() }
async function revoke(id: string) { await revokeExport(id); await load() }

onMounted(load)
</script>
