<script setup>
import { onMounted, ref, watch } from 'vue'
import { useChatStore } from '../stores/chat'

const chatStore = useChatStore()

console.log('[FileList] 组件脚本已加载')

onMounted(() => {
    console.log('[FileList] 组件已挂载')
    console.log('[FileList] chatStore.files当前值:', chatStore.files)
    chatStore.fetchFiles()
})

// 监听files变化
watch(() => chatStore.files, (newFiles) => {
    console.log('[FileList] chatStore.files已更新, 文件数量:', newFiles?.length || 0)
    console.log('[FileList] 文件列表:', newFiles)
}, { deep: true })

const formatSize = (bytes) => {
    if (bytes === 0) return '0 B'
    const k = 1024
    const sizes = ['B', 'KB', 'MB', 'GB']
    const i = Math.floor(Math.log(bytes) / Math.log(k))
    return parseFloat((bytes / Math.pow(k, i)).toFixed(2)) + ' ' + sizes[i]
}

const formatDate = (dateStr) => {
    const d = new Date(dateStr)
    return d.toLocaleString()
}

const getDownloadUrl = (savedName) => {
    const baseUrl = window.CHAT_CONFIG?.VITE_API_BASE_URL || window.location.origin
    return `${baseUrl}/files/${savedName}`
}

const deleteFile = (file) => {
    if (confirm(`Are you sure you want to delete ${file.name}?`)) {
        // Send callerId (current user) to backend for permission check
        chatStore.deleteFile(file.savedName, chatStore.currentUser.id)
    }
}

const getFileIcon = (mimeType) => {
    if (mimeType?.includes('image')) return '🖼️'
    if (mimeType?.includes('video')) return '🎥'
    if (mimeType?.includes('audio')) return '🎵'
    if (mimeType?.includes('pdf')) return '📕'
    if (mimeType?.includes('zip') || mimeType?.includes('rar')) return '📦'
    if (mimeType?.includes('word') || mimeType?.includes('text')) return '📄'
    return '📁'
}

const isMedia = (mimeType) => mimeType?.includes('image') || mimeType?.includes('video')
const selectedPreview = ref(null)

const preview = (file) => {
    selectedPreview.value = file
}

const closePreview = () => {
    selectedPreview.value = null
}
</script>

<template>
    <div class="file-list-container">
        <div class="header">
            <h3>File Management</h3>
            <button class="refresh-btn" @click="chatStore.fetchFiles()">Refresh</button>
        </div>
        
        <div class="table-wrapper">
            <table>
                <thead>
                    <tr>
                        <th>Icon</th>
                        <th>Name</th>
                        <th>Size</th>
                        <th>Uploaded</th>
                        <th>Uploader</th>
                        <th>Actions</th>
                    </tr>
                </thead>
                <tbody>
                    <tr v-for="file in chatStore.files" :key="file.savedName">
                        <td class="file-icon-td">{{ getFileIcon(file.mimeType) }}</td>
                        <td class="file-name" :title="file.name">{{ file.name }}</td>
                        <td>{{ formatSize(file.size) }}</td>
                        <td>{{ formatDate(file.uploaded) }}</td>
                        <td class="uploader-id">{{ file.uploaderId || 'Unknown' }}</td>
                        <td class="actions">
                            <button v-if="isMedia(file.mimeType)" @click="preview(file)" class="preview-btn">Preview</button>
                            <a :href="getDownloadUrl(file.savedName)" target="_blank" class="download-link">Download</a>
                            <button 
                                v-if="!file.uploaderId || file.uploaderId === chatStore.currentUser.id"
                                class="delete-btn" 
                                @click="deleteFile(file)"
                            >Delete</button>
                        </td>
                    </tr>
                    <tr v-if="chatStore.files.length === 0">
                        <td colspan="6" class="empty-msg">No files uploaded yet.</td>
                    </tr>
                </tbody>
            </table>
        </div>

        <!-- Preview Modal -->
        <div v-if="selectedPreview" class="preview-modal" @click="closePreview">
            <div class="modal-content" @click.stop>
                <div class="modal-header">
                    <h4>{{ selectedPreview.name }}</h4>
                    <button @click="closePreview">✕</button>
                </div>
                <div class="modal-body">
                    <img v-if="selectedPreview.mimeType?.includes('image')" :src="getDownloadUrl(selectedPreview.savedName)" />
                    <video v-else-if="selectedPreview.mimeType?.includes('video')" :src="getDownloadUrl(selectedPreview.savedName)" controls autoplay></video>
                </div>
            </div>
        </div>
    </div>
</template>

<style scoped>
.file-list-container {
    display: flex;
    flex-direction: column;
    height: 100%;
    background: var(--bg-color);
}

.header {
    padding: 16px 20px;
    display: flex;
    justify-content: space-between;
    align-items: center;
    border-bottom: 1px solid var(--border-color);
}

.refresh-btn {
    padding: 6px 12px;
    background: var(--primary-color);
    color: white;
    border: none;
    border-radius: 4px;
    cursor: pointer;
}

.table-wrapper {
    flex: 1;
    overflow-y: auto;
    padding: 20px;
}

table {
    width: 100%;
    border-collapse: collapse;
    background: var(--sidebar-bg);
    border-radius: 8px;
    overflow: hidden;
    box-shadow: 0 2px 8px rgba(0,0,0,0.05);
}

th, td {
    padding: 12px 15px;
    text-align: left;
    border-bottom: 1px solid var(--border-color);
}

th {
    background: #f8f9fa;
    font-weight: 600;
    font-size: 13px;
    color: #666;
}

.file-name {
    max-width: 300px;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
}

.actions {
    display: flex;
    gap: 10px;
}

.download-link {
    color: var(--primary-color);
    text-decoration: none;
    font-size: 13px;
}

.delete-btn {
    color: #dc3545;
    background: none;
    border: none;
    cursor: pointer;
    font-size: 13px;
    padding: 0;
}

.file-icon-td {
    font-size: 20px;
    text-align: center;
    width: 40px;
}

.uploader-id {
    font-family: monospace;
    font-size: 11px;
    color: #888;
}

.preview-btn {
    color: var(--primary-color);
    background: none;
    border: none;
    cursor: pointer;
    font-size: 13px;
    padding: 0;
}

.preview-modal {
    position: fixed;
    top: 0; left: 0; right: 0; bottom: 0;
    background: rgba(0,0,0,0.8);
    display: flex;
    align-items: center;
    justify-content: center;
    z-index: 1000;
}

.modal-content {
    background: var(--bg-color);
    border-radius: 12px;
    max-width: 90vw;
    max-height: 90vh;
    display: flex;
    flex-direction: column;
    overflow: hidden;
}

.modal-header {
    padding: 10px 15px;
    display: flex;
    justify-content: space-between;
    align-items: center;
    border-bottom: 1px solid var(--border-color);
}

.modal-body {
    flex: 1;
    overflow: auto;
    display: flex;
    align-items: center;
    justify-content: center;
    background: #000;
}

.modal-body img, .modal-body video {
    max-width: 100%;
    max-height: 80vh;
}

.empty-msg {
    text-align: center;
    color: #999;
    padding: 40px;
}
</style>
