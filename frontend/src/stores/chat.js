import { defineStore } from 'pinia'
import { ref, computed } from 'vue'

export const useChatStore = defineStore('chat', () => {
    // State
    const messages = ref([]) // Group chat messages
    const privateMessages = ref({}) // map[userId] -> list of messages
    const onlineUsers = ref([])
    const currentUser = ref({ id: '', name: '' })
    const isConnected = ref(false)
    const socket = ref(null)
    const files = ref([])
    const unreadCounts = ref({}) // map[tabId] -> count
    const isUploading = ref(false)
    const uploadProgress = ref(0)

    // 设置项
    const settings = ref({
        persistLocal: JSON.parse(localStorage.getItem('chat_persist_local') || 'true'),
        localLimit: parseInt(localStorage.getItem('chat_local_limit') || '500'),
        language: localStorage.getItem('chat_language') || 'en', // 默认英文
    })

    // Actions
    function connect(url) {
        if (socket.value) return

        console.log('Connecting to', url)
        const ws = new WebSocket(url)

        ws.onopen = () => {
            console.log('WS connected')
            isConnected.value = true
        }

        ws.onmessage = (event) => {
            try {
                const data = JSON.parse(event.data)
                handleMessage(data)
            } catch (e) {
                console.error('WS parse error', e)
            }
        }

        ws.onclose = () => {
            console.log('WS closed')
            isConnected.value = false
            socket.value = null
            // Reconnect logic could go here
            setTimeout(() => connect(url), 3000)
        }

        socket.value = ws
    }

    function handleMessage(payload) {
        // payload: { type: string, data: Message }
        // Message: { text, from, to, time }
        const { type, data } = payload

        if (type === 'init') {
            currentUser.value.id = payload.userId
            // 持久化自己的 ID，以便刷新后恢复
            localStorage.setItem('chat_user_id', payload.userId)
        } else if (type === 'users') {
            // data.text is "id1,id2,id3"
            if (data.text) {
                onlineUsers.value = data.text.split(',').filter(u => u !== currentUser.value.id)
            } else {
                onlineUsers.value = []
            }
        } else if (type === 'message') {
            messages.value.push(data)
            limitLocalMessages('group')
            persistToLocal('group')
            notifyUnread('group')
        } else if (type === 'private') {
            const partner = data.from === currentUser.value.id ? data.to : data.from
            if (!privateMessages.value[partner]) {
                privateMessages.value[partner] = []
            }
            privateMessages.value[partner].push(data)
            limitLocalMessages(partner)
            persistToLocal(partner)
            notifyUnread(partner)
        }
    }

    function limitLocalMessages(id) {
        const list = id === 'group' ? messages.value : (privateMessages.value[id] || [])
        if (list.length > settings.value.localLimit) {
            const removed = list.length - settings.value.localLimit
            list.splice(0, removed)
        }
    }

    function persistToLocal(id) {
        if (!settings.value.persistLocal) return
        const key = id === 'group' ? 'chat_history_group' : `chat_history_private:${id}`
        const list = id === 'group' ? messages.value : privateMessages.value[id]
        localStorage.setItem(key, JSON.stringify(list))
    }

    function loadFromLocalStorage() {
        // 恢复身份
        const savedId = localStorage.getItem('chat_user_id')
        if (savedId) currentUser.value.id = savedId

        if (!settings.value.persistLocal) return
        // 恢复群聊
        const groupSaved = localStorage.getItem('chat_history_group')
        if (groupSaved) messages.value = JSON.parse(groupSaved)

        // 恢复私聊
        for (let i = 0; i < localStorage.length; i++) {
            const key = localStorage.key(i)
            if (key.startsWith('chat_history_private:')) {
                const partner = key.replace('chat_history_private:', '')
                privateMessages.value[partner] = JSON.parse(localStorage.getItem(key))
            }
        }
    }

    function getChatId(partnerId) {
        if (partnerId === 'group') return 'group'
        const ids = [currentUser.value.id, partnerId].sort()
        return `private:${ids.join('-')}`
    }

    async function loadHistoryFromServer(targetId = 'group') {
        const baseUrl = window.CHAT_CONFIG?.VITE_API_BASE_URL || window.location.origin
        const chatId = getChatId(targetId)
        try {
            const resp = await fetch(`${baseUrl}/api/history?chatId=${chatId}`)
            if (resp.ok) {
                const history = await resp.json()
                if (targetId === 'group') {
                    messages.value = history
                } else {
                    privateMessages.value[targetId] = history
                }
            }
        } catch (err) {
            console.error('Failed to load history', err)
        }
    }

    // Helper to increment unread if not the active one
    // The actual activeTab state is in ChatLayout. 
    // We'll manage activeTab here too or provide a way to mark as read.
    const activeTabId = ref('group')

    function setActiveTab(id) {
        activeTabId.value = id
        markRead(id)
    }

    function notifyUnread(id) {
        if (id !== activeTabId.value) {
            unreadCounts.value[id] = (unreadCounts.value[id] || 0) + 1
        }
    }

    function markRead(id) {
        unreadCounts.value[id] = 0
    }

    function sendMessage(text) {
        if (!socket.value) return
        // Sending to server via HTTP or WS? 
        // Original app used POST /send for messages, but WS can also handle sending if implemented.
        // Actually original app POST /send broadcasts to WS.
        // Let's implement sendMessage via fetch to match original backend logic for now, 
        // or check if backend WS handler reads messages?
        // Backend: wsHandler loop reads messages but expects SignalMessage structure or raw json?
        // Line 278: conn.ReadMessage()... json.Unmarshal(msgBytes, &envelope)... if envelope.Type == "signal"
        // It seems the WS handler ONLY handles signals! Normal messages are sent via POST /send.

        // 获取基础路径
        const baseUrl = window.CHAT_CONFIG?.VITE_API_BASE_URL || window.location.origin

        fetch(`${baseUrl}/send`, {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({
                message: text,
                from: currentUser.value.id || 'anonymous'
            })
        }).catch(err => console.error('Send failed', err))
    }

    function sendPrivateMessage(text, toUser) {
        const baseUrl = window.CHAT_CONFIG?.VITE_API_BASE_URL || window.location.origin

        fetch(`${baseUrl}/send/private`, {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({
                message: text,
                from: currentUser.value.id,
                to: toUser
            })
        }).catch(err => console.error('Private send failed', err))
    }

    async function fetchFiles() {
        const baseUrl = window.CHAT_CONFIG?.VITE_API_BASE_URL || window.location.origin
        console.log('[fetchFiles] 开始获取文件列表, baseUrl:', baseUrl)
        try {
            const url = `${baseUrl}/api/files/all`
            console.log('[fetchFiles] 请求URL:', url)
            const resp = await fetch(url)
            console.log('[fetchFiles] 响应状态:', resp.status, resp.statusText)
            if (!resp.ok) {
                throw new Error(`HTTP错误: ${resp.status}`)
            }
            const data = await resp.json()
            console.log('[fetchFiles] 获取到文件数量:', data?.length || 0)
            console.log('[fetchFiles] 文件列表:', data)
            files.value = data
        } catch (err) {
            console.error('[fetchFiles] 获取文件失败:', err)
            files.value = []
        }
    }

    async function deleteFile(savedName) {
        const baseUrl = window.CHAT_CONFIG?.VITE_API_BASE_URL || window.location.origin
        try {
            const resp = await fetch(`${baseUrl}/api/files/all/${savedName}`, {
                method: 'DELETE'
            })
            if (resp.ok) {
                await fetchFiles()
            }
        } catch (err) {
            console.error('Delete file failed', err)
        }
    }

    async function uploadFile(file, target) {
        isUploading.value = true
        uploadProgress.value = 0

        const baseUrl = window.CHAT_CONFIG?.VITE_API_BASE_URL || window.location.origin
        const formData = new FormData()
        formData.append('file', file)
        formData.append('uploaderId', currentUser.value.id)

        try {
            const resp = await fetch(`${baseUrl}/upload`, {
                method: 'POST',
                body: formData
            })
            if (resp.ok) {
                const info = await resp.json()
                await fetchFiles()

                // 自动发送文件磁贴消息
                const fileMsg = JSON.stringify({
                    type: 'file',
                    name: info.name,
                    url: info.url,
                    size: info.size,
                    mimeType: info.mimeType,
                    savedName: info.savedName
                })

                if (target === 'group') {
                    sendMessage(fileMsg)
                } else if (target) {
                    sendPrivateMessage(fileMsg, target)
                }

                return info
            }
        } catch (err) {
            console.error('Upload failed', err)
        } finally {
            isUploading.value = false
            uploadProgress.value = 0
        }
    }
    function updateSettings(newSettings) {
        settings.value = { ...settings.value, ...newSettings }
        localStorage.setItem('chat_persist_local', settings.value.persistLocal)
        localStorage.setItem('chat_local_limit', settings.value.localLimit)
        localStorage.setItem('chat_language', settings.value.language)
    }

    function exportHistory() {
        const data = {
            group: messages.value,
            private: privateMessages.value
        }
        const blob = new Blob([JSON.stringify(data, null, 2)], { type: 'application/json' })
        const url = URL.createObjectURL(blob)
        const a = document.createElement('a')
        a.href = url
        a.download = `chat_history_${new Date().toISOString().slice(0, 10)}.json`
        a.click()
    }

    function importHistory(file) {
        const reader = new FileReader()
        reader.onload = (e) => {
            try {
                const data = JSON.parse(e.target.result)
                if (data.group) messages.value = data.group
                if (data.private) privateMessages.value = data.private
                // 同步到本地
                persistToLocal('group')
                Object.keys(privateMessages.value).forEach(id => persistToLocal(id))
                alert('History imported successfully!')
            } catch (err) {
                alert('Invalid history file')
            }
        }
        reader.readAsText(file)
    }

    return {
        messages,
        privateMessages,
        onlineUsers,
        currentUser,
        isConnected,
        connect,
        sendMessage,
        sendPrivateMessage,
        files,
        fetchFiles,
        deleteFile,
        uploadFile,
        unreadCounts,
        activeTabId,
        setActiveTab,
        markRead,
        isUploading,
        uploadProgress,
        settings,
        updateSettings,
        loadFromLocalStorage,
        loadHistoryFromServer,
        exportHistory,
        importHistory
    }
})
