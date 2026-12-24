import { createRouter, createWebHashHistory } from 'vue-router'
import HomeView from './views/HomeView.vue'
import SeriesView from './views/SeriesView.vue'
import NoteView from './views/NoteView.vue'

const router = createRouter({
  history: createWebHashHistory(),
  routes: [
    { path: '/', name: 'home', component: HomeView },
    { path: '/series/:slug', name: 'series', component: SeriesView, props: true },
    { path: '/note/:slug', name: 'note', component: NoteView, props: true },
    { path: '/:pathMatch(.*)*', redirect: '/' }
  ],
  scrollBehavior() {
    return { top: 0 }
  }
})

export default router
