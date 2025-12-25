<script setup>
import { defineProps, defineEmits } from 'vue'
import { useChatStore } from '../stores/chat'

const chatStore = useChatStore()
const unreadCounts = chatStore.unreadCounts

const props = defineProps({
    users: {
        type: Array,
        default: () => []
    },
    activeId: {
        type: String,
        default: ''
    }
})

const emit = defineEmits(['select'])

const selectUser = (userId) => {
    emit('select', userId)
}
</script>

<template>
    <div class="user-list">
        <div 
            v-for="user in users" 
            :key="user" 
            class="user-item"
            :class="{ active: activeId === user }"
            @click="selectUser(user)"
        >
            <div class="avatar-placeholder">{{ user.slice(0, 2).toUpperCase() }}</div>
            <div class="name-info">
                <span class="name">{{ user }}</span>
                <span class="status">Online</span>
            </div>
            <div v-if="unreadCounts[user]" class="unread-badge">
                {{ unreadCounts[user] > 99 ? '99+' : unreadCounts[user] }}
            </div>
        </div>
        <div v-if="users.length === 0" class="empty-state">
            No active users
        </div>
    </div>
</template>

<style scoped>
.user-item {
    display: flex;
    align-items: center;
    padding: 10px;
    border-radius: 8px;
    cursor: pointer;
    margin-bottom: 4px;
    transition: background 0.2s;
}
.user-item:hover {
    background: rgba(0,0,0,0.05);
}
.user-item.active {
    background: var(--primary-color);
    color: white;
}
.user-item.active .status {
    color: rgba(255,255,255,0.7);
}

.avatar-placeholder {
    width: 36px;
    height: 36px;
    border-radius: 50%;
    background: #ddd;
    display: flex;
    align-items: center;
    justify-content: center;
    font-size: 12px;
    font-weight: bold;
    color: #555;
    margin-right: 10px;
}
.active .avatar-placeholder {
    background: rgba(255,255,255,0.2);
    color: white;
}

.name-info {
    display: flex;
    flex-direction: column;
}
.name {
    font-weight: 500;
    font-size: 14px;
}
.status {
    font-size: 11px;
    color: #888;
}

.unread-badge {
    margin-left: auto;
    background-color: #ff3b30;
    color: white;
    font-size: 10px;
    font-weight: bold;
    padding: 2px 6px;
    border-radius: 10px;
    min-width: 12px;
    text-align: center;
}

.empty-state {
    padding: 20px;
    text-align: center;
    color: #999;
    font-size: 13px;
}
</style>
