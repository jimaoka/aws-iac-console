import { createRouter, createWebHistory } from 'vue-router'

const router = createRouter({
  history: createWebHistory(),
  routes: [
    {
      path: '/',
      name: 'cluster-list',
      component: () => import('../pages/ClusterListPage.vue'),
    },
    {
      path: '/clusters/new',
      name: 'cluster-create',
      component: () => import('../pages/ClusterCreatePage.vue'),
    },
    {
      path: '/clusters/:type/:identifier',
      name: 'cluster-detail',
      component: () => import('../pages/ClusterDetailPage.vue'),
    },
    {
      path: '/clusters/:type/:identifier/edit',
      name: 'cluster-edit',
      component: () => import('../pages/ClusterEditPage.vue'),
    },
    {
      path: '/:pathMatch(.*)*',
      name: 'not-found',
      component: () => import('../pages/NotFoundPage.vue'),
    },
  ],
})

export default router
