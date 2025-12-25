<script setup>
import { computed } from 'vue'
import { useChatStore } from './stores/chat'
import ChatLayout from './components/ChatLayout.vue'

const chatStore = useChatStore()

</script>

<template>
  <ChatLayout />
</template>

<style>
/* Global resets or basic styles if not in style.css */
#app {
  width: 100vw;
  height: 100vh;
  margin: 0;
  padding: 0;
  overflow: hidden;
  background-color: var(--bg-color);
  color: var(--text-color);
}
:root {
  --bg-color: #f0f2f5;
  --text-color: #333;
  --sidebar-bg: #fff;
  --primary-color: #0084ff;
  --border-color: #e5e5e5;
}
@media (prefers-color-scheme: dark) {
  :root {
    --bg-color: #1e1e1e;
    --text-color: #e0e0e0;
    --sidebar-bg: #252526;
    --primary-color: #0a84ff;
    --border-color: #333;
  }
}
</style>
