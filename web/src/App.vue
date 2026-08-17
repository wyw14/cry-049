<template>
  <div class="app-shell">
    <header class="app-header">
      <div class="brand">纹样资产溯源与色彩方案管理平台</div>
      <nav class="nav">
        <RouterLink to="/assets">资产库</RouterLink>
        <RouterLink to="/assets/asset-cloud-001">资产详情</RouterLink>
        <RouterLink to="/color-cards">色卡编辑</RouterLink>
        <RouterLink to="/schemes">方案工作区</RouterLink>
        <RouterLink to="/exports">导出审批</RouterLink>
        <RouterLink to="/risks">风险中心</RouterLink>
        <RouterLink to="/history">历史追溯</RouterLink>
      </nav>
    </header>
    <main class="app-main">
      <RouterView />
    </main>
    <footer class="app-footer">
      <span>© 2026 纹样资产平台 · 离线可运行</span>
    </footer>
  </div>
</template>

<script setup lang="ts">
import { RouterLink, RouterView } from 'vue-router'
</script>
