import { createRouter, createWebHashHistory } from 'vue-router'
import HoiDapView from '../views/HoiDapView.vue'
import CaiDatView from '../views/CaiDatView.vue'

export const router = createRouter({
  history: createWebHashHistory(),
  routes: [
    { path: '/', redirect: '/hoi-dap' },
    { path: '/hoi-dap', name: 'hoi-dap', component: HoiDapView },
    { path: '/cai-dat', name: 'cai-dat', component: CaiDatView },
  ],
})
