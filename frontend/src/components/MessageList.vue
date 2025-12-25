<script setup>
import { defineProps, ref, watch, nextTick } from 'vue'

const props = defineProps({
    messages: {
        type: Array,
        default: () => []
    },
    currentUserId: {
        type: String,
        default: ''
    }
})

const listRef = ref(null)

watch(() => props.messages.length, () => {
    nextTick(() => {
        if (listRef.value) {
            listRef.value.scrollTop = listRef.value.scrollHeight
        }
    })
})

const formatTime = (timeStr) => {
    // Basic formatting or pass through if already formatted
    return timeStr
}

const parseContent = (text) => {
    try {
        if (text.startsWith('{') && text.endsWith('}')) {
             const data = JSON.parse(text)
             if (data && data.type === 'file') {
                 return { isFile: true, ...data }
             }
        }
    } catch {}
    return { isFile: false, text: text }
}

const isImage = (mimeType) => mimeType?.startsWith('image/')
const isVideo = (mimeType) => mimeType?.startsWith('video/')

const getDownloadUrl = (url) => {
    const baseUrl = window.CHAT_CONFIG?.VITE_API_BASE_URL || window.location.origin
    if (url.startsWith('http')) return url
    return `${baseUrl}${url}`
}

const formatSize = (bytes) => {
    if (!bytes) return ''
    const k = 1024
    const sizes = ['B', 'KB', 'MB', 'GB']
    const i = Math.floor(Math.log(bytes) / Math.log(k))
    return parseFloat((bytes / Math.pow(k, i)).toFixed(1)) + ' ' + sizes[i]
}
</script>

<template>
    <div class="message-list" ref="listRef">
        <div v-if="messages.length === 0" class="empty">
            No messages yet
        </div>
        <div 
            v-for="(msg, index) in messages" 
            :key="index"
            class="message-row"
            :class="{ self: msg.from === currentUserId, system: msg.from === 'system' }"
        >
            <div v-if="msg.from === 'system'" class="system-msg">
                {{ msg.text }}
            </div>
            
            <template v-else>
                <div class="bubble-container">
                    <div class="xs-header" v-if="msg.from !== currentUserId">
                        {{ msg.from }}
                    </div>
                    
                    <div class="bubble">
                        <template v-if="parseContent(msg.text).isFile">
                            <div class="file-attachment">
                                <div v-if="isImage(parseContent(msg.text).mimeType)" class="preview-box">
                                    <img :src="getDownloadUrl(parseContent(msg.text).url)" class="img-preview" />
                                </div>
                                <div v-else-if="isVideo(parseContent(msg.text).mimeType)" class="preview-box">
                                    <video :src="getDownloadUrl(parseContent(msg.text).url)" controls class="video-preview"></video>
                                </div>
                                
                                <div class="file-info-bar">
                                    <span class="file-icon">📄</span>
                                    <div class="file-meta">
                                        <div class="file-name" :title="parseContent(msg.text).name">{{ parseContent(msg.text).name }}</div>
                                        <div class="file-size">{{ formatSize(parseContent(msg.text).size) }}</div>
                                    </div>
                                    <a :href="getDownloadUrl(parseContent(msg.text).url)" target="_blank" class="file-dl-btn" title="Download">⬇️</a>
                                </div>
                            </div>
                        </template>
                        <template v-else>
                            {{ msg.text }}
                        </template>
                    </div>
                    
                    <div class="xs-time">{{ formatTime(msg.time) }}</div>
                </div>
            </template>
        </div>
    </div>
</template>

<style scoped>
.message-list {
    flex: 1;
    overflow-y: auto;
    padding: 20px;
    display: flex;
    flex-direction: column;
    gap: 15px;
}

.empty {
    text-align: center;
    color: #999;
    margin-top: 50px;
}

.message-row {
    display: flex;
    flex-direction: column;
}

.message-row.self {
    align-items: flex-end;
}
.message-row.self .bubble {
    background: var(--primary-color);
    color: white;
    border-radius: 18px 18px 4px 18px;
}
.message-row.self .xs-time {
    text-align: right;
}

.message-row:not(.self):not(.system) {
    align-items: flex-start;
}
.message-row:not(.self):not(.system) .bubble {
    background: #fff;
    border: 1px solid var(--border-color);
    color: var(--text-color);
    border-radius: 18px 18px 18px 4px;
}

.system-msg {
    align-self: center;
    background: rgba(0,0,0,0.05);
    padding: 4px 12px;
    border-radius: 10px;
    font-size: 12px;
    color: #888;
}

.xs-header {
    font-size: 12px;
    color: #666;
    margin-bottom: 2px;
    margin-left: 4px;
}

.bubble {
    padding: 10px 16px;
    max-width: 70%;
    word-wrap: break-word;
    box-shadow: 0 1px 2px rgba(0,0,0,0.05);
    line-height: 1.4;
}

.file-attachment {
    min-width: 200px;
}
.preview-box {
    margin-bottom: 8px;
    border-radius: 8px;
    overflow: hidden;
    background: #f0f0f0;
}
.img-preview {
    max-width: 100%;
    max-height: 300px;
    display: block;
}
.video-preview {
    max-width: 100%;
    max-height: 300px;
}
.file-info-bar {
    display: flex;
    align-items: center;
    gap: 10px;
    background: rgba(0,0,0,0.03);
    padding: 8px;
    border-radius: 6px;
}
.message-row.self .file-info-bar {
    background: rgba(255,255,255,0.1);
    color: white;
}
.file-icon {
    font-size: 24px;
}
.file-meta {
    flex: 1;
    overflow: hidden;
}
.file-name {
    font-weight: 500;
    font-size: 13px;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
}
.file-size {
    font-size: 11px;
    opacity: 0.8;
}
.file-dl-btn {
    text-decoration: none;
    font-size: 18px;
    padding: 4px;
}
.message-row.self .file-dl-btn {
    filter: brightness(0) invert(1);
}

.xs-time {
    font-size: 10px;
    color: #aaa;
    margin-top: 2px;
    margin-right: 4px;
}
</style>
