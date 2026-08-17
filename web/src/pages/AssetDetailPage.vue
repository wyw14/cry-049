<template>
  <div v-if="asset">
    <h2>资产详情：{{ asset.title }}</h2>
    <div class="card">
      <p><b>ID：</b>{{ asset.id }}</p>
      <p><b>来源：</b>{{ asset.source_id }}</p>
      <p><b>SHA256：</b><code>{{ asset.sha256 }}</code></p>
      <p><b>MIME：</b>{{ asset.mime_type }} · <b>大小：</b>{{ (asset.size_bytes / 1024).toFixed(1) }} KB</p>
      <p><b>原始键：</b>{{ asset.original_key }}</p>
      <p><b>缩略图键：</b>{{ asset.thumbnail_key }}</p>
      <p><b>主色（提取）：</b>
        <span v-for="c in asset.dominant_colors" :key="c"
          :style="{ background: c, color: '#fff', padding: '2px 6px', margin: '2px', borderRadius: '4px', fontSize: '12px' }">{{ c }}</span>
      </p>
      <p><b>人工修订：</b>
        <span v-if="asset.color_override && asset.color_override.length">
          <span v-for="c in asset.color_override" :key="c"
            :style="{ background: c, color: '#fff', padding: '2px 6px', margin: '2px', borderRadius: '4px', fontSize: '12px' }">{{ c }}</span>
        </span>
        <span v-else>未修订</span>
      </p>
      <p><b>状态：</b><span :class="`tag tag-${asset.status}`">{{ statusLabel(asset.status) }}</span></p>
      <p v-if="asset.merged_into"><b>已合并至：</b>{{ asset.merged_into }}</p>
      <p v-if="asset.replaces"><b>替代：</b>{{ asset.replaces }}</p>
      <p><b>版本：</b>v{{ asset.version }}</p>
    </div>

    <div class="card">
      <h3>色彩修订</h3>
      <p>使用逗号分隔多个十六进制颜色，例如 <code>#2F4F6F,#B0C4DE</code></p>
      <input type="text" v-model="overrideInput" style="width: 320px;" :placeholder="'#2F4F6F,#B0C4DE'" />
      <button class="btn btn-primary" @click="overrideColors" style="margin-left: 8px;">保存</button>
    </div>

    <div class="card">
      <h3>生命周期操作</h3>
      <button class="btn btn-primary" @click="activate" :disabled="asset.status === 'active'">激活</button>
      <button class="btn btn-danger" @click="deprecate" :disabled="asset.status === 'deprecated'">弃用</button>
      <span style="margin-left: 8px;"></span>
      <label>合并目标：<input type="text" v-model="mergeTarget" style="width: 240px;" /></label>
      <button class="btn" @click="merge">合并</button>
      <label>替换为：<input type="text" v-model="replaceTarget" style="width: 240px;" /></label>
      <button class="btn" @click="replace">替换</button>
    </div>

    <div class="card">
      <h3>相似色检索</h3>
      <input type="text" v-model="similarColors" style="width: 320px;" placeholder="#2F4F6F,#B0C4DE" />
      <button class="btn btn-primary" @click="searchSimilar" style="margin-left: 8px;">检索</button>
      <table v-if="similar.length" style="margin-top: 12px;">
        <thead>
          <tr><th>ID</th><th>标题</th><th>主色</th><th>状态</th></tr>
        </thead>
        <tbody>
          <tr v-for="a in similar" :key="a.id">
            <td>{{ a.id }}</td>
            <td>{{ a.title }}</td>
            <td>
              <span v-for="c in (a.color_override?.length ? a.color_override : a.dominant_colors)" :key="c"
                :style="{ background: c, color: '#fff', padding: '2px 6px', margin: '2px', borderRadius: '4px', fontSize: '11px' }">{{ c }}</span>
            </td>
            <td><span :class="`tag tag-${a.status}`">{{ statusLabel(a.status) }}</span></td>
          </tr>
        </tbody>
      </table>
    </div>

    <div class="card">
      <h3>历史追溯</h3>
      <table>
        <thead>
          <tr><th>动作</th><th>详情</th><th>操作人</th><th>时间</th></tr>
        </thead>
        <tbody>
          <tr v-for="(h, i) in history" :key="i">
            <td>{{ h.action }}</td>
            <td>{{ h.detail }}</td>
            <td>{{ h.actor_id }}</td>
            <td>{{ new Date(h.occurred_at).toLocaleString('zh-CN') }}</td>
          </tr>
          <tr v-if="history.length === 0"><td colspan="4">暂无历史</td></tr>
        </tbody>
      </table>
    </div>
  </div>
  <div v-else>
    <p>加载中...</p>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useRoute } from 'vue-router'
import { getAsset, getAssetHistory, searchSimilarAssets } from '@/api/client'
import axios from 'axios'

const route = useRoute()
const id = route.params.id as string
const asset = ref<any>(null)
const overrideInput = ref('')
const mergeTarget = ref('')
const replaceTarget = ref('')
const similarColors = ref('')
const similar = ref<any[]>([])
const history = ref<any[]>([])

function statusLabel(s: string): string {
  return ({ draft: '草稿', active: '已激活', merged: '已合并', deprecated: '已弃用' } as Record<string, string>)[s] || s
}

async function load() {
  asset.value = await getAsset(id)
  overrideInput.value = (asset.value.color_override || []).join(',')
  try {
    const r = await getAssetHistory(id)
    history.value = r.items || []
  } catch {
    history.value = []
  }
}

async function overrideColors() {
  const colors = overrideInput.value.split(',').map((s) => s.trim()).filter(Boolean)
  await axios.patch(`/api/v1/assets/${id}/colors`, { colors })
  await load()
}

async function activate() {
  await axios.post(`/api/v1/assets/${id}/activate`)
  await load()
}

async function deprecate() {
  await axios.post(`/api/v1/assets/${id}/deprecate`)
  await load()
}

async function merge() {
  await axios.post(`/api/v1/assets/${id}/merge`, { target_asset_id: mergeTarget.value })
  await load()
}

async function replace() {
  await axios.post(`/api/v1/assets/${id}/replace`, { new_asset_id: replaceTarget.value })
  await load()
}

async function searchSimilar() {
  const colors = similarColors.value.split(',').map((s) => s.trim()).filter(Boolean)
  similar.value = await searchSimilarAssets(colors)
}

onMounted(load)
</script>
