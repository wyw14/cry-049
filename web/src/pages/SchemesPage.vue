<template>
  <div>
    <h2>方案工作区</h2>
    <div class="card">
      <h3>新建方案</h3>
      <div style="display: grid; grid-template-columns: repeat(2, 1fr); gap: 8px;">
        <label>名称：<input type="text" v-model="form.name" /></label>
        <label>描述：<input type="text" v-model="form.description" /></label>
        <label>资产 ID（逗号分隔）：<input type="text" v-model="assetIdsInput" /></label>
        <label>色卡 ID（逗号分隔）：<input type="text" v-model="colorCardIdsInput" /></label>
      </div>
      <p><button class="btn btn-primary" @click="create">创建方案</button></p>
    </div>

    <div class="card">
      <h3>方案列表</h3>
      <table>
        <thead>
          <tr>
            <th>名称</th>
            <th>描述</th>
            <th>状态</th>
            <th>收藏</th>
            <th>资产数</th>
            <th>色卡数</th>
            <th>版本</th>
            <th>操作</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="s in schemes" :key="s.id">
            <td>{{ s.name }}</td>
            <td>{{ s.description }}</td>
            <td><span :class="`tag tag-${s.status}`">{{ statusLabel(s.status) }}</span></td>
            <td>{{ s.favorite ? '★' : '' }}</td>
            <td>{{ s.asset_refs?.length || 0 }}</td>
            <td>{{ s.palette_refs?.length || 0 }}</td>
            <td>v{{ s.version }}</td>
            <td>
              <button class="btn" @click="toggleFav(s.id)" :disabled="s.status === 'archived'">收藏</button>
              <button class="btn" @click="submit(s.id)" :disabled="s.status !== 'draft'">提交</button>
              <button class="btn btn-primary" @click="approve(s.id)" :disabled="s.status !== 'submitted'">审批</button>
              <button class="btn" @click="reject(s.id)" :disabled="s.status !== 'submitted'">驳回</button>
              <button class="btn btn-danger" @click="archive(s.id)" :disabled="s.status === 'archived'">归档</button>
            </td>
          </tr>
          <tr v-if="schemes.length === 0"><td colspan="8">暂无方案</td></tr>
        </tbody>
      </table>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { listSchemes, createScheme, submitScheme, approveScheme, rejectScheme, archiveScheme, toggleFavorite } from '@/api/client'

const form = ref({ name: '', description: '' })
const assetIdsInput = ref('')
const colorCardIdsInput = ref('')
const schemes = ref<any[]>([])

function statusLabel(s: string): string {
  return ({
    draft: '草稿', submitted: '已提交', approved: '已批准', rejected: '已驳回', archived: '已归档'
  } as Record<string, string>)[s] || s
}

async function load() {
  const res = await listSchemes({ page: 1, page_size: 100 })
  schemes.value = res.items || []
}

async function create() {
  const asset_ids = assetIdsInput.value.split(',').map((s) => s.trim()).filter(Boolean)
  const color_card_ids = colorCardIdsInput.value.split(',').map((s) => s.trim()).filter(Boolean)
  await createScheme({ ...form.value, asset_ids, color_card_ids })
  form.value = { name: '', description: '' }
  assetIdsInput.value = ''
  colorCardIdsInput.value = ''
  await load()
}

async function submit(id: string) { await submitScheme(id); await load() }
async function approve(id: string) { await approveScheme(id); await load() }
async function reject(id: string) { await rejectScheme(id); await load() }
async function archive(id: string) { await archiveScheme(id); await load() }
async function toggleFav(id: string) { await toggleFavorite(id); await load() }

onMounted(load)
</script>
