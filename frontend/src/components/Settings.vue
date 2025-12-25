<script setup>
import { ref, watch, onMounted, computed } from 'vue'
import { useChatStore } from '../stores/chat'
import { t } from '../i18n.js'
import { FRONTEND_VERSION, BUILD_TIMESTAMP, BUILD_DATE } from '../version.js'

const chatStore = useChatStore()
const localLimit = ref(chatStore.settings.localLimit)
const persistLocal = ref(chatStore.settings.persistLocal)
const language = ref(chatStore.settings.language)
const backendVersion = ref(null)

// 响应式翻译函数
const tr = computed(() => (key) => t(key, language.value))

console.log('[Settings] 组件脚本已加载')

onMounted(() => {
    console.log('[Settings] 组件已挂载')
    console.log('[Settings] 当前设置:', { 
        localLimit: localLimit.value, 
        persistLocal: persistLocal.value,
        language: language.value 
    })
    
    // 获取后端版本信息
    const baseUrl = window.CHAT_CONFIG?.VITE_API_BASE_URL || window.location.origin
    fetch(`${baseUrl}/info`)
        .then(res => res.json())
        .then(info => {
            backendVersion.value = info
            console.log('[Settings] 后端版本信息:', info)
        })
        .catch(err => {
            console.error('[Settings] 无法获取后端版本:', err)
        })
})

// 监听 store 变化，同步 UI (处理从 localStorage 加载的情况)
watch(() => chatStore.settings, (newVal) => {
    console.log('[Settings] Store设置已更新:', newVal)
    localLimit.value = newVal.localLimit
    persistLocal.value = newVal.persistLocal
    language.value = newVal.language
}, { deep: true })

const applySettings = () => {
    console.log('[Settings] 应用新设置:', {
        localLimit: parseInt(localLimit.value),
        persistLocal: persistLocal.value,
        language: language.value
    })
    chatStore.updateSettings({
        localLimit: parseInt(localLimit.value),
        persistLocal: persistLocal.value,
        language: language.value
    })
    alert(tr.value('settingsApplied'))
}

const handleImport = (event) => {
    const file = event.target.files[0]
    if (file) {
        chatStore.importHistory(file)
        event.target.value = ''
    }
}
</script>

<template>
    <div class="settings-container">
        <header class="settings-header">
            <h2>{{ tr('settingsTitle') }}</h2>
        </header>
        
        <div class="settings-content">
            <section class="settings-section">
                <h3>{{ tr('language') }}</h3>
                <div class="setting-item">
                    <label>{{ tr('language') }}</label>
                    <select v-model="language" class="language-select">
                        <option value="en">{{ tr('english') }}</option>
                        <option value="zh">{{ tr('chinese') }}</option>
                    </select>
                    <p class="hint">Select your preferred language / 选择您首选的语言</p>
                </div>
            </section>
            
            <section class="settings-section">
                <h3>{{ tr('persistenceConfig') }}</h3>
                <div class="setting-item">
                    <label>
                        <input type="checkbox" v-model="persistLocal" />
                        {{ tr('persistLocal') }}
                    </label>
                    <p class="hint">{{ tr('persistHint') }}</p>
                </div>
                
                <div class="setting-item">
                    <label>{{ tr('localLimit') }}</label>
                    <input type="number" v-model="localLimit" min="1" max="5000" />
                    <p class="hint">{{ tr('localLimitHint') }}</p>
                </div>
                
                <button class="primary-btn" @click="applySettings">{{ tr('applyChanges') }}</button>
            </section>
            
            <section class="settings-section">
                <h3>{{ tr('historyManagement') }}</h3>
                <div class="history-actions">
                    <div class="action-item">
                        <h4>{{ tr('exportHistory') }}</h4>
                        <p>{{ tr('exportDesc') }}</p>
                        <button class="secondary-btn" @click="chatStore.exportHistory">{{ tr('exportToJson') }}</button>
                    </div>
                    
                    <div class="action-item">
                        <h4>{{ tr('importHistory') }}</h4>
                        <p>{{ tr('importDesc') }}</p>
                        <input type="file" @change="handleImport" accept=".json" id="import-file" style="display: none" />
                        <label for="import-file" class="secondary-btn">{{ tr('selectImport') }}</label>
                    </div>
                </div>
            </section>

            <section class="settings-section">
                <h3>{{ tr('serverInfo') }}</h3>
                <div class="version-info">
                    <div class="version-item">
                        <strong>Frontend Version:</strong>
                        <span>{{ FRONTEND_VERSION }}</span>
                    </div>
                    <div class="version-item">
                        <strong>Build Time:</strong>
                        <span>{{ BUILD_DATE }}</span>
                    </div>
                    <div class="version-item" v-if="backendVersion">
                        <strong>Backend Version:</strong>
                        <span>{{ backendVersion.version }}</span>
                    </div>
                    <div class="version-item" v-if="backendVersion">
                        <strong>Server Uptime:</strong>
                        <span>{{ backendVersion.uptime }}</span>
                    </div>
                    <div class="version-item">
                        <strong>{{ tr('database') }}:</strong>
                        <span><code>chat.db</code></span>
                    </div>
                    <p class="hint">{{ tr('messagesPreserved') }}</p>
                </div>
            </section>
        </div>
    </div>
</template>

<style scoped>
.settings-container {
    display: flex;
    flex-direction: column;
    height: 100%;
    background: var(--bg-color);
    color: var(--text-color);
}

.settings-header {
    padding: 16px 20px;
    border-bottom: 1px solid var(--border-color);
    background: var(--sidebar-bg);
}

.settings-content {
    padding: 24px;
    overflow-y: auto;
    display: flex;
    flex-direction: column;
    gap: 30px;
}

.settings-section {
    background: var(--sidebar-bg);
    padding: 20px;
    border-radius: 12px;
    border: 1px solid var(--border-color);
}

h3 {
    margin-bottom: 16px;
    font-size: 16px;
    font-weight: 600;
}

.setting-item {
    margin-bottom: 20px;
}

.setting-item label {
    display: flex;
    align-items: center;
    gap: 10px;
    font-size: 14px;
    cursor: pointer;
}

input[type="number"], .language-select {
    width: 200px;
    padding: 8px;
    border-radius: 6px;
    border: 1px solid var(--border-color);
    background: var(--bg-color);
    color: var(--text-color);
    margin-top: 5px;
    font-size: 14px;
}

.language-select {
    width: 200px;
    cursor: pointer;
}

.hint {
    font-size: 12px;
    color: #888;
    margin-top: 4px;
}

.history-actions {
    display: grid;
    grid-template-columns: 1fr 1fr;
    gap: 20px;
}

.action-item h4 {
    font-size: 14px;
    margin-bottom: 8px;
}

.action-item p {
    font-size: 12px;
    color: #888;
    margin-bottom: 12px;
}

.primary-btn {
    padding: 10px 20px;
    background: var(--primary-color);
    color: white;
    border: none;
    border-radius: 8px;
    cursor: pointer;
    font-weight: 500;
}

.secondary-btn {
    display: inline-block;
    padding: 8px 16px;
    background: rgba(0,0,0,0.05);
    border: 1px solid var(--border-color);
    border-radius: 8px;
    cursor: pointer;
    font-size: 13px;
    text-align: center;
}

.secondary-btn:hover {
    background: rgba(0,0,0,0.1);
}

.version-info {
    display: flex;
    flex-direction: column;
    gap: 12px;
}

.version-item {
    display: flex;
    justify-content: space-between;
    align-items: center;
    padding: 8px 0;
    border-bottom: 1px solid rgba(0,0,0,0.05);
}

.version-item:last-of-type {
    border-bottom: none;
}

.version-item strong {
    color: var(--text-color);
    font-size: 13px;
}

.version-item span {
    font-size: 13px;
    color: #888;
    font-family: monospace;
}

.version-item code {
    background: rgba(0,0,0,0.05);
    padding: 2px 6px;
    border-radius: 4px;
    font-size: 12px;
}
</style>
