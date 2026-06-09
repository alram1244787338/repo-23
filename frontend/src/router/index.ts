import { createRouter, createWebHistory } from 'vue-router'

const routes = [
  {
    path: '/',
    redirect: '/dashboard'
  },
  {
    path: '/dashboard',
    name: 'Dashboard',
    component: () => import('@/pages/Dashboard.vue')
  },
  {
    path: '/packages',
    name: 'PackagesList',
    component: () => import('@/pages/PackagesList.vue')
  },
  {
    path: '/packages/create',
    name: 'PackagesCreate',
    component: () => import('@/pages/PackagesCreate.vue')
  },
  {
    path: '/packages/:id',
    name: 'PackageDetail',
    component: () => import('@/pages/PackageDetail.vue')
  },
  {
    path: '/caliber/board',
    name: 'CaliberBoard',
    component: () => import('@/pages/CaliberBoard.vue')
  },
  {
    path: '/discrepancy/review',
    name: 'DiscrepancyReview',
    component: () => import('@/pages/DiscrepancyReview.vue')
  },
  {
    path: '/exceptions',
    name: 'ExceptionsCenter',
    component: () => import('@/pages/ExceptionsCenter.vue')
  },
  {
    path: '/timeline',
    name: 'Timeline',
    component: () => import('@/pages/Timeline.vue')
  },
  {
    path: '/config',
    name: 'Config',
    component: () => import('@/pages/Config.vue')
  },
  {
    path: '/reports',
    name: 'Reports',
    component: () => import('@/pages/Reports.vue')
  },
  {
    path: '/invoices',
    name: 'InvoicesList',
    component: () => import('@/pages/InvoicesList.vue')
  },
  {
    path: '/attachments',
    name: 'AttachmentsList',
    component: () => import('@/pages/AttachmentsList.vue')
  }
]

const router = createRouter({
  history: createWebHistory(),
  routes
})

export default router