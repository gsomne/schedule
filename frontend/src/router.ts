import { createRouter, createWebHistory } from 'vue-router'
import SchedulePage from './pages/SchedulePage.vue'
import AnnouncementsPage from './pages/AnnouncementsPage.vue'
import DeadlinesPage from './pages/DeadlinesPage.vue'
import GroupPage from './pages/GroupPage.vue'

// Страниц немного, и все они должны открываться без сети, поэтому
// грузим их сразу, а не отдельными кусками по требованию.
export const router = createRouter({
  history: createWebHistory(),
  routes: [
    { path: '/', name: 'schedule', component: SchedulePage, meta: { title: 'Расписание' } },
    { path: '/announcements/:id?', name: 'announcements', component: AnnouncementsPage, meta: { title: 'Объявления' } },
    { path: '/deadlines', name: 'deadlines', component: DeadlinesPage, meta: { title: 'Дедлайны' } },
    { path: '/group', name: 'group', component: GroupPage, meta: { title: 'Группа' } },
    { path: '/:rest(.*)*', redirect: '/' },
  ],
})

router.afterEach((to) => {
  const title = to.meta.title as string | undefined
  document.title = title ? `${title} — Пара` : 'Пара'
})
