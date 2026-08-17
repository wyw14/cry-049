<template>
  <div>
    <h2>纹样资产库</h2>
    <div class="card">
      <div style="display:flex; gap:8px; flex-wrap:wrap; align-items:center;">
        <label>状态：
          <select v-model="filters.status" @change="loadAssets">
            <option value="">全部</option>
            <option value="draft">草稿</option>
            <option value="active">已激活</option>
            <option value="merged">已合并</option>
            <option value="deprecated">已弃用</option>
          </select>
        </label>
        <label>关键词：<input type="search" v-model="filters.keyword" @keyup.enter="loadAssets" /></label>
        <label>颜色：<input type="search" v-model="filters.color" @keyup.enter="loadAssets" placeholder="#2F4F6F" /></label>
        <label><input type="checkbox" v-model="filters.include_archived" @change="loadAssets" /> 含归档</label>
        <button class="btn btn-primary" @click="loadAssets">查询</button>
      </div>
    </div>

    <div class="card">
      <table>
        <thead>
          <tr>
            <th>ID</th>
            <th>标题</th>
            <th>来源</th>
            <th>主色</th>
            <th>状态</th>
            <th>版本</th>
            <th>操作</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="a in items" :key="a.id">
            <td>{{ a.id }}</td>
            <td>{{ a.title }}</td>
            <td>{{ a.source_id }}</td>
            <td>
              <span v-for="c in (a.color_override?.length ? a.color_override : a.dominant_colors)" :key="c"
                :style="{ background: c, color: '#fff', padding: '2px 6px', margin: '2px', borderRadius: '4px', fontSize: '11px' }">{{ c }}</span>
            </td>
            <td><span :class="`tag tag-${a.status}`">{{ statusLabel(a.status) }}</span></td>
            <td>v{{ a.version }}</td>
            <td>
              <RouterLink :to="`/assets/${a.id}`" class="btn">详情</RouterLink>
            </td>
          </tr>
          <tr v-if="items.length === 0"><td colspan="7">暂无资产</td></tr>
        </tbody>
      </table>
      <div class="pagination">
        <button class="btn" :disabled="page === 1" @click="page--; loadAssets()">上一页</button>
        <span>第 {{ page }} 页 / 共 {{ total }} 条</span>
        <button class="btn" :disabled="items.length < pageSize" @click="page++; loadAssets()">下一页</button>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { RouterLink } from 'vue-router'
import { listAssets } from '@/api/client'

const items = ref<any[]>([])
const total = ref(0)
const page = ref(1)
const pageSize = ref(20)
const filters = ref({
  status: '',
  keyword: '',
  color: '',
  include_archived: false
})

function statusLabel(s: string): string {
  return ({ draft: '草稿', active: '已激活', merged: '已合并', deprecated: '已弃用' } as Record<string, string>)[s] || s
}

async function loadAssets() {
  const params = { ...filters.value, page: page.value, page_size: pageSize.value }
  if (!params.status) delete (params as any).status
  if (!params.keyword) delete (params as any).keyword
  if (!params.color) delete (params as any).color
  if (!params.include_archived) delete (params as any).include_archived
  const res = await listAssets(params)
  items.value = res.items || []
  total.value = res.total || 0
}

onMounted(loadAssets)
</script>
