// 简单的i18n系统
export const translations = {
    en: {
        // Navigation
        groupChat: '👥 Group Chat',
        files: '📁 Files',
        settings: '⚙️ Settings',
        onlineUsers: 'Online Users',

        // Chat
        typeMessage: 'Type a message...',
        send: 'Send',
        uploadFile: 'Upload File',
        uploading: 'Uploading...',
        fileUploading: 'File is uploading...',

        // Files
        fileManagement: 'File Management',
        refresh: 'Refresh',
        name: 'Name',
        size: 'Size',
        uploaded: 'Uploaded',
        uploader: 'Uploader',
        actions: 'Actions',
        preview: 'Preview',
        download: 'Download',
        delete: 'Delete',
        noFiles: 'No files uploaded yet.',
        deleteConfirm: 'Are you sure you want to delete',

        // Settings
        settingsTitle: 'Settings & History',
        language: 'Language',
        english: 'English',
        chinese: '中文',
        persistenceConfig: 'Persistence Configuration',
        persistLocal: 'Persist messages to LocalStorage',
        persistHint: 'Keep a copy of your chat history even if you close the browser.',
        localLimit: 'Local Message Limit',
        localLimitHint: 'Max messages to keep in local storage per chat room (Default: 500).',
        applyChanges: 'Apply Changes',
        settingsApplied: 'Settings applied!',

        historyManagement: 'History Management',
        exportHistory: 'Export History',
        exportDesc: 'Save all your current messages to a JSON file.',
        exportToJson: 'Export to JSON',
        importHistory: 'Import History',
        importDesc: 'Restore chat history from a previously exported JSON file.',
        selectImport: 'Select File & Import',
        importSuccess: 'History imported successfully!',
        importError: 'Invalid history file',

        serverInfo: 'Server Info',
        database: 'Database',
        messagesPreserved: 'Last 100 messages preserved by default',

        // System messages
        userOnline: 'online, currently online',
        userOffline: 'offline, currently online',
        unknown: 'Unknown'
    },
    zh: {
        // 导航
        groupChat: '👥 群聊',
        files: '📁 文件',
        settings: '⚙️ 设置',
        onlineUsers: '在线用户',

        // 聊天
        typeMessage: '输入消息...',
        send: '发送',
        uploadFile: '上传文件',
        uploading: '上传中...',
        fileUploading: '文件正在上传...',

        // 文件
        fileManagement: '文件管理',
        refresh: '刷新',
        name: '名称',
        size: '大小',
        uploaded: '上传时间',
        uploader: '上传者',
        actions: '操作',
        preview: '预览',
        download: '下载',
        delete: '删除',
        noFiles: '暂无上传文件',
        deleteConfirm: '确定要删除',

        // 设置
        settingsTitle: '设置 & 历史',
        language: '语言',
        english: 'English',
        chinese: '中文',
        persistenceConfig: '持久化配置',
        persistLocal: '将消息保存到本地存储',
        persistHint: '即使关闭浏览器也保留聊天历史记录',
        localLimit: '本地消息限制',
        localLimitHint: '每个聊天室在本地存储中保留的最大消息数 (默认: 500)',
        applyChanges: '应用更改',
        settingsApplied: '设置已应用!',

        historyManagement: '历史管理',
        exportHistory: '导出历史',
        exportDesc: '将所有当前消息保存到JSON文件',
        exportToJson: '导出为JSON',
        importHistory: '导入历史',
        importDesc: '从之前导出的JSON文件恢复聊天历史',
        selectImport: '选择文件并导入',
        importSuccess: '历史记录导入成功!',
        importError: '无效的历史文件',

        serverInfo: '服务器信息',
        database: '数据库',
        messagesPreserved: '默认保留最近100条消息',

        // 系统消息
        userOnline: '上线，当前在线',
        userOffline: '离线，当前在线',
        unknown: '未知'
    }
}

// 获取翻译文本
export function t(key, lang = 'en') {
    return translations[lang]?.[key] || translations.en[key] || key
}

// 创建响应式翻译函数
export function createI18n(getCurrentLang) {
    return (key) => {
        const lang = getCurrentLang()
        return t(key, lang)
    }
}
