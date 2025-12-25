<script setup>
import { ref, onMounted, computed, watch } from 'vue'
import { useChatStore } from '../stores/chat'
import MessageList from './MessageList.vue'
import UserList from './UserList.vue'
import FileList from './FileList.vue'
import Settings from './Settings.vue'

const chatStore = useChatStore()
const activeTab = ref('group') // 'group', userId, or 'files'
const messageInput = ref('')
const fileInput = ref(null)

// Sync activeTab with store to manage unread counts
watch(activeTab, (newVal) => {
    chatStore.setActiveTab(newVal)
}, { immediate: true })

onMounted(() => {
    console.log('[ChatLayout] 组件已挂载')
    
    // Connect to backend (dynamic host)
    // In Wails (desktop), window.location.host might be the internal server (often random port or configured),
    // but the Go HTTP server part runs on a different port (*port).
    // HOWEVER, for browser usage, we access the Go HTTP server directly.
    // So window.location.host IS the correct address.

    // Check if running in Wails context (window.runtime exists) vs Browser
    // If in Wails, we might need a fixed port or specific logic, but the user emphasized Browser access.
    // For Wails desktop app, usually we might keep localhost:3027 (if we are sure it running there)
    // or better, have Wails inject the port?

    chatStore.loadFromLocalStorage()

    // For now, assume browser access is primary target as requested.
    let wsUrl = ''
    const currentId = chatStore.currentUser.id
    const uidParam = currentId ? `?uid=${currentId}` : ''

    if (window.runtime) {
        // Wails environment
        wsUrl = `ws://localhost:3027/ws${uidParam}`
        console.log('[ChatLayout] Wails环境检测到')
    } else {
        // Browser environment
        const configBaseUrl = window.CHAT_CONFIG?.VITE_API_BASE_URL
        if (configBaseUrl) {
            const url = new URL(configBaseUrl)
            const protocol = url.protocol === 'https:' ? 'wss:' : 'ws:'
            wsUrl = `${protocol}//${url.host}/ws${uidParam}`
            console.log('[ChatLayout] 使用配置的API地址:', configBaseUrl)
        } else {
            const protocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:'
            wsUrl = `${protocol}//${window.location.host}/ws${uidParam}`
            console.log('[ChatLayout] 使用当前页面地址')
        }
    }

    console.log('[ChatLayout] WebSocket连接地址:', wsUrl)
    chatStore.connect(wsUrl)
    chatStore.loadHistoryFromServer('group')
    
    // 检查后端API版本
    const baseUrl = window.CHAT_CONFIG?.VITE_API_BASE_URL || window.location.origin
    fetch(`${baseUrl}/info`)
        .then(res => res.json())
        .then(info => {
            console.log('[ChatLayout] 后端API信息:', info)
            console.log(`[ChatLayout] 后端版本: ${info.version}, 运行时间: ${info.uptime}`)
        })
        .catch(err => {
            console.error('[ChatLayout] 无法获取后端版本信息:', err)
        })
})

const currentMessages = computed(() => {
    if (activeTab.value === 'group') {
        return chatStore.messages
    }
    return chatStore.privateMessages[activeTab.value] || []
})

const sendMessage = () => {
    if (!messageInput.value.trim()) return
    
    if (activeTab.value === 'group') {
        chatStore.sendMessage(messageInput.value)
    } else {
        chatStore.sendPrivateMessage(messageInput.value, activeTab.value)
    }
    messageInput.value = ''
}

const selectUser = (userId) => {
    activeTab.value = userId
    // 切换私聊时，如果本地没有或需要更新，从服务器拉取最近100条
    chatStore.loadHistoryFromServer(userId)
}

const switchToGroup = () => {
    activeTab.value = 'group'
}

const switchToFiles = () => {
    activeTab.value = 'files'
}

const switchToSettings = () => {
    activeTab.value = 'settings'
}

const triggerUpload = () => {
    fileInput.value.click()
}

const onFileSelected = async (event) => {
    const file = event.target.files[0]
    if (!file) return
    
    // Pass current activeTab as target (could be 'group' or a userId)
    await chatStore.uploadFile(file, activeTab.value)
    event.target.value = '' // Reset
}
</script>

<template>
    <div class="layout">
        <aside class="sidebar">
            <div class="user-info">
                My ID: <strong>{{ chatStore.currentUser.id }}</strong>
                <div class="status-dot" :class="{ connected: chatStore.isConnected }"></div>
            </div>
            
            <div class="tabs">
                <div class="tab" :class="{ active: activeTab === 'group' }" @click="switchToGroup">
                     <span class="tab-label">👥 Group Chat</span>
                     <span v-if="chatStore.unreadCounts['group']" class="unread-badge">
                        {{ chatStore.unreadCounts['group'] > 99 ? '99+' : chatStore.unreadCounts['group'] }}
                     </span>
                </div>
                <div class="tab" :class="{ active: activeTab === 'files' }" @click="switchToFiles">
                     📁 Files
                </div>
                <div class="tab" :class="{ active: activeTab === 'settings' }" @click="switchToSettings">
                     ⚙️ Settings
                </div>
            </div>

            <div class="user-list-section">
                <h3>Online Users ({{ chatStore.onlineUsers.length }})</h3>
                <UserList 
                    :users="chatStore.onlineUsers" 
                    :activeId="activeTab"
                    @select="selectUser" 
                />
            </div>
        </aside>

        <main class="chat-area">
            <template v-if="activeTab !== 'files' && activeTab !== 'settings'">
                <header class="chat-header">
                    <h2>{{ activeTab === 'group' ? 'Group Chat' : 'Private: ' + activeTab }}</h2>
                </header>
                
                <MessageList :messages="currentMessages" :currentUserId="chatStore.currentUser.id" />
                
                <div class="input-area">
                    <div class="upload-wrapper">
                        <button 
                            class="icon-btn" 
                            :title="chatStore.isUploading ? 'Uploading...' : 'Upload File'" 
                            @click="triggerUpload"
                            :disabled="chatStore.isUploading"
                        >
                            <span v-if="!chatStore.isUploading">📎</span>
                            <span v-else class="loading-spinner">⏳</span>
                        </button>
                    </div>
                    <input type="file" ref="fileInput" style="display: none" @change="onFileSelected" />
                    
                    <input 
                        v-model="messageInput" 
                        @keyup.enter="sendMessage"
                        :placeholder="chatStore.isUploading ? 'File is uploading...' : 'Type a message...'" 
                        :disabled="chatStore.isUploading"
                    />
                    <button class="send-btn" @click="sendMessage" :disabled="chatStore.isUploading">Send</button>
                </div>
            </template>
            <template v-else-if="activeTab === 'files'">
                <FileList />
            </template>
            <template v-else-if="activeTab === 'settings'">
                <Settings />
            </template>
        </main>
    </div>
</template>

<style scoped>
.layout {
    display: flex;
    height: 100vh;
    width: 100vw;
}

.sidebar {
    width: 260px;
    background: var(--sidebar-bg);
    border-right: 1px solid var(--border-color);
    display: flex;
    flex-direction: column;
}

.user-info {
    padding: 16px;
    border-bottom: 1px solid var(--border-color);
    display: flex;
    align-items: center;
    justify-content: space-between;
}

.status-dot {
    width: 8px;
    height: 8px;
    border-radius: 50%;
    background-color: #ccc;
}
.status-dot.connected {
    background-color: #4caf50;
}

.tabs {
    padding: 10px;
}
.tab {
    padding: 10px;
    cursor: pointer;
    border-radius: 6px;
    margin-bottom: 5px;
    display: flex;
    justify-content: space-between;
    align-items: center;
}
.tab:hover {
    background: rgba(0,0,0,0.05);
}
.tab.active {
    background: var(--primary-color);
    color: white;
}

.user-list-section {
    flex: 1;
    overflow-y: auto;
    padding: 10px;
}
h3 {
    font-size: 12px;
    text-transform: uppercase;
    color: #999;
    margin-bottom: 10px;
}

.chat-area {
    flex: 1;
    display: flex;
    flex-direction: column;
    background: var(--bg-color);
}

.chat-header {
    height: 60px;
    padding: 0 20px;
    background: var(--sidebar-bg);
    border-bottom: 1px solid var(--border-color);
    display: flex;
    align-items: center;
}

.input-area {
    padding: 20px;
    background: var(--sidebar-bg);
    border-top: 1px solid var(--border-color);
    display: flex;
    gap: 10px;
}

input {
    flex: 1;
    padding: 10px 15px;
    border-radius: 20px;
    border: 1px solid var(--border-color);
    outline: none;
    font-size: 14px;
    background: var(--bg-color);
    color: var(--text-color);
}
.icon-btn {
    background: none;
    border: none;
    font-size: 20px;
    cursor: pointer;
    padding: 0 5px;
    display: flex;
    align-items: center;
}
.send-btn {
    padding: 0 20px;
    border-radius: 20px;
    border: none;
    background: var(--primary-color);
    color: white;
    cursor: pointer;
    font-weight: 500;
}
.send-btn:disabled, .icon-btn:disabled {
    opacity: 0.5;
    cursor: not-allowed;
}
.loading-spinner {
    display: inline-block;
    animation: spin 1s linear infinite;
}
@keyframes spin {
    from { transform: rotate(0deg); }
    to { transform: rotate(360deg); }
}
.unread-badge {
    background-color: #ff3b30;
    color: white;
    font-size: 10px;
    font-weight: bold;
    padding: 2px 6px;
    border-radius: 10px;
    min-width: 12px;
    text-align: center;
}
button {
    cursor: pointer;
}
</style>
