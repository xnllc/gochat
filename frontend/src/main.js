import { createApp } from 'vue'
import { createPinia } from 'pinia'
import './style.css'
import App from './App.vue'
import { FRONTEND_VERSION, BUILD_TIMESTAMP, BUILD_DATE } from './version.js'

// 在控制台打印版本信息
console.log('🚀 Go Chat Frontend')
console.log(`📦 Version: ${FRONTEND_VERSION}`)
console.log(`🕐 Build: ${BUILD_DATE} (${BUILD_TIMESTAMP})`)
console.log(`🔗 Origin: ${window.location.origin}`)

const app = createApp(App)
app.use(createPinia())
app.mount('#app')
