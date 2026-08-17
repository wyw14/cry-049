<template>
  <div>
    <h2>风险中心</h2>
    <div class="card">
      <div style="display:flex; gap:8px; align-items:center; flex-wrap: wrap;">
        <label>类型：
          <select v-model="filters.kind" @change="load">
            <option value="">全部</option>
            <option value="auth_expiring">授权即将到期</option>
            <option value="auth_expired">授权已过期</option>
            <option value="missing_source">缺失来源</option>
            <option value="duplicate_asset">重复资产</option>
            <option value="illegal_reference">违规引用</option>
            <option value="deprecated_reference">弃用引用</option>
          </select>
        </label>
        <label>严重性：
          <select v-model="filters.severity" @change="load">
            <option value="">全部</option>
            <option value="info">提示</option>
            <option value="warning">警告</option>
            <option value="critical">严重</option>
          </select>
        </label>
        <label><input type="checkbox" v-model="showResolved" @change="load" /> 含已解决</label>
      </div>
    </div>

    <div class="card">
      <table>
        <thead>
          <tr>
            <th>ID</th>
            <th>类型</th>
            <th>严重性</th>
            <th>资产</th>
            <th>方案</th>
            <th>来源</th>
            <th>说明</th>
            <th>状态</th>
            <th>操作</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="r in risks" :key="r.id">
            <td>{{ r.id }}</td>
            <td>{{ r.kind }}</td>
            <td><span :class="`tag tag-${r.severity}`">{{ severityLabel(r.severity) }}</span></td>
            <td>{{ r.asset_id || '-' }}</td>
            <td>{{ r.scheme_id || '-' }}</td>
            <td>{{ r.source_id || '-' }}</td>
            <td>{{ r.message }}</td>
            <td>{{ r.resolved ? '已解决' : '未解决' }}</td>
            <td><button class="btn" @click="resolve(r.id)" :disabled="r.resolved">标记解决</button></td>
          </tr>
          <tr v-if="risks.length === 0"><td colspan="9">暂无风险</td></tr>
        </tbody>
      </table>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { listRisks, resolveRisk } from '@/api/client'

const filters = ref({ kind: '', severity: '' })
const showResolved = ref(false)
const risks = ref<any[]>([])

function severityLabel(s: string): string {
  return ({ info: '提示', warning: '警告', critical: '严重' } as Record<string, string>)[s] || s
}

async function load() {
  const params: any = { page: 1, page_size: 100 }
  if (filters.value.kind) params.kind = filters.value.kind
  if (filters.value.severity) params.severity = filters.value.severity
  params.resolved = showResolved.value
  const res = await listRisks(params)
  risks.value = res.items || []
}

async function resolve(id: string) {
  await resolveRisk(id)
  await load()
}

onMounted(load)
</script>
