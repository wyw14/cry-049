<template>
  <div>
    <h2>色卡编辑</h2>
    <div class="card">
      <h3>新建色卡</h3>
      <div style="display: grid; grid-template-columns: repeat(2, 1fr); gap: 8px;">
        <label>名称：<input type="text" v-model="form.name" /></label>
        <label>编码：<input type="text" v-model="form.code" /></label>
        <label>Hex：<input type="text" v-model="form.hex_value" placeholder="#2F4F6F" /></label>
        <label>RGB：<input type="text" v-model="form.rgb_value" placeholder="47,79,111" /></label>
        <label>工艺：
          <select multiple v-model="form.crafts" style="height: 110px;">
            <option value="weaving">weaving</option>
            <option value="printing">printing</option>
            <option value="embroidery">embroidery</option>
            <option value="knitting">knitting</option>
            <option value="dyeing">dyeing</option>
          </select>
        </label>
      </div>
      <p><button class="btn btn-primary" @click="create">创建色卡</button></p>
    </div>

    <div class="card">
      <h3>色卡列表</h3>
      <table>
        <thead>
          <tr>
            <th>编码</th>
            <th>名称</th>
            <th>Hex</th>
            <th>RGB</th>
            <th>工艺</th>
            <th>版本</th>
            <th>操作</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="c in cards" :key="c.id">
            <td>{{ c.code }}</td>
            <td>{{ c.name }}</td>
            <td><span :style="{ background: c.hex_value, color: '#fff', padding: '2px 8px', borderRadius: '4px' }">{{ c.hex_value }}</span></td>
            <td>{{ c.rgb_value }}</td>
            <td>{{ (c.crafts || []).join(', ') }}</td>
            <td>v{{ c.version }}</td>
            <td>
              <button class="btn btn-danger" @click="remove(c.id)">删除</button>
            </td>
          </tr>
          <tr v-if="cards.length === 0"><td colspan="7">暂无色卡</td></tr>
        </tbody>
      </table>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { listColorCards, createColorCard, deleteColorCard } from '@/api/client'

const form = ref({ name: '', code: '', hex_value: '', rgb_value: '', crafts: [] as string[] })
const cards = ref<any[]>([])

async function load() {
  const res = await listColorCards({ page: 1, page_size: 100 })
  cards.value = res.items || []
}

async function create() {
  await createColorCard({ ...form.value })
  form.value = { name: '', code: '', hex_value: '', rgb_value: '', crafts: [] }
  await load()
}

async function remove(id: string) {
  if (!confirm('确定删除此色卡？')) return
  await deleteColorCard(id)
  await load()
}

onMounted(load)
</script>
