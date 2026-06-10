import { createRouter, createWebHistory } from 'vue-router'

import { useAuthStore } from '../stores/auth'
import Login from '../views/Login.vue'
import AppLayout from '../views/AppLayout.vue'
import Dashboard from '../views/Dashboard.vue'
import AddTransaction from '../views/AddTransaction.vue'
import Transactions from '../views/Transactions.vue'
import Accounts from '../views/Accounts.vue'
import Settings from '../views/Settings.vue'
import Basics from '../views/manage/Basics.vue'
import Rates from '../views/manage/Rates.vue'
import Budgets from '../views/manage/Budgets.vue'
import Recurring from '../views/manage/Recurring.vue'

const router = createRouter({
  history: createWebHistory(),
  routes: [
    { path: '/login', name: 'login', component: Login },
    {
      path: '/',
      component: AppLayout,
      meta: { requiresAuth: true },
      children: [
        { path: '', name: 'dashboard', component: Dashboard },
        { path: 'add', name: 'add', component: AddTransaction },
        { path: 'transactions', name: 'transactions', component: Transactions },
        { path: 'assets', name: 'assets', component: Accounts },
        { path: 'settings', name: 'settings', component: Settings },
        { path: 'settings/basics', name: 'basics', component: Basics },
        { path: 'settings/rates', name: 'rates', component: Rates },
        { path: 'settings/budgets', name: 'budgets', component: Budgets },
        { path: 'settings/recurring', name: 'recurring', component: Recurring },
      ],
    },
  ],
})

router.beforeEach((to) => {
  const auth = useAuthStore()
  if (to.meta.requiresAuth && !auth.isAuthenticated) {
    return { name: 'login' }
  }
  if (to.name === 'login' && auth.isAuthenticated) {
    return { name: 'dashboard' }
  }
})

export default router
