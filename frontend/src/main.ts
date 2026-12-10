import { createApp } from 'vue'
import { createPinia } from 'pinia'
import { Quasar, Notify, Dialog, Dark, Loading } from 'quasar'
import '@quasar/extras/material-icons/material-icons.css'
import 'quasar/dist/quasar.css'
import './assets/css/bible.css'
import App from './App.vue'

const app = createApp(App)
app.use(createPinia())
app.use(Quasar, {
  plugins: { Notify, Dialog, Dark, Loading },
})
app.mount('#app')
