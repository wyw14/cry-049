<template>
  <div>
    <h2>历史追溯</h2>
    <div class="card">
      <h3>审计日志</h3>
      <div style="display:flex; gap:8px; flex-wrap: wrap;">
        <label>资源：<input type="text" v-model="filters.resource" placeholder="asset/scheme/color_card" /></label>
        <label>资源 ID：<input type="text" v-model="filters.resource_id" /></label>
        <label>操作人：<input type="text" v-model="filters.actor_id" /></label>
        <label>动作：<input type="text" v-model="filters.action" /></label>
        <button class="btn btn-primary" @click="load">查询</button>
      </div>
      <table style="margin-top: 12px;">
        <thead>
          <tr>
            <th>时间</th>
            <th>操作人</th>
            <th>动作</th>
            <th>资源</th>
            <th>资源 ID</th>
            <th>详情</th>
            <th>请求 ID</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="a in audits" :key="a.id">
            <td>{{ new Date(a.occurred_at).toLocaleString('zh-CN') }}</td>
            <td>{{ a.actor_id }}</td>
            <td>{{ a.action }}</td>
            <td>{{ a.resource }}</td>
            <td>{{ a.resource_id }}</td>
            <td>{{ a.detail }}</td>
            <td><code>{{ a.request_id }}</code></td>
          </tr>
          <tr v-if="audits.length === 0"><td colspan="7">暂无审计记录</td></tr>
        </tbody>
      </table>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { listAudit } from '@/api/client'

const filters = ref({ resource: '', resource_id: '', actor_id: '', action: '' })
const audits = ref<any[]>([])

async function load() {
  const params: any = { page: 1, page_size: 100 }
  if (filters.value.resource) params.resource = filters.value.resource
  if (filters.value.resource_id) params.resource_id = filters.value.resource_id
  if (filters.value.actor_id) params.actor_id = filters.value.actor_id
  if (filters.value.action) params.action = filters.value.action
  const res = await listAudit(params)
  audits.value = res.items || []
}

onMounted(load)
</script>
