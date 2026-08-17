import { createRouter, createWebHistory } from 'vue-router'

const router = createRouter({
  history: createWebHistory(),
  routes: [
    { path: '/', redirect: '/assets' },
    { path: '/assets', name: 'assets', component: () => import('@/pages/AssetsPage.vue') },
    { path: '/assets/:id', name: 'asset-detail', component: () => import('@/pages/AssetDetailPage.vue') },
    { path: '/color-cards', name: 'color-cards', component: () => import('@/pages/ColorCardsPage.vue') },
    { path: '/schemes', name: 'schemes', component: () => import('@/pages/SchemesPage.vue') },
    { path: '/exports', name: 'exports', component: () => import('@/pages/ExportsPage.vue') },
    { path: '/risks', name: 'risks', component: () => import('@/pages/RisksPage.vue') },
    { path: '/history', name: 'history', component: () => import('@/pages/HistoryPage.vue') }
  ]
})

export default router
