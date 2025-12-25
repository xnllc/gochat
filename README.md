# 📄 Go Chat 实时聊天系统

## 🎯 项目简介

这是一个基于 **Go (Wails)** + **Vue 3** 开发的跨平台实时聊天应用。支持：

- 🖥️ **跨平台桌面应用** (Windows, macOS, Linux)
- 🌍 **浏览器直接访问** (支持局域网内其他设备访问)
- 💬 **实时聊天** (支持群聊和私聊)
- 📁 **文件分享** (支持拖拽上传)

---

## 🚀 快速开始

### 1. 下载/运行
下载编译好的 `go-chat` 程序，双击直接运行。

### 2. 浏览器访问
程序启动后，您可以在本机或局域网内的其他设备（手机、平板）通过浏览器访问：

> `http://<电脑IP>:<端口>`

*默认端口为 **3027**，例如：`http://192.168.1.5:3027`*

---

## ⚙️ 配置说明 (config.json)

程序目录下支持 `config.json` 配置文件，可直接修改端口等设置，无需重新编译。
如果文件不存在，程序会使用默认值。

**config.json 示例：**
```json
{
  "port": 3027,
  "upload_dir": "uploads"
}
```

- `port`: 服务监听端口 (默认 3027)
- `upload_dir`: 文件上传保存目录

---

## 🛠️ 开发与构建

### 环境要求
- Go 1.20+
- Node.js 16+
- Wails CLI (`go install github.com/wailsapp/wails/v2/cmd/wails@latest`)

### 🛠️ 本地开发指南

#### 1. 初始化项目
首先克隆项目并安装后端和前端的依赖：

```bash
# 1. 安装 Go 依赖
go mod tidy

# 2. 安装前端依赖
cd frontend
npm install
cd ..
```

#### 2. 启动开发模式 (推荐)
使用 Wails 提供的开发命令，它会同时启动后端服务和前端开发服务器：

```bash
wails dev
```

启动成功后：
- **桌面应用**：会自动弹出窗口。
- **浏览器访问**：会自动打开 `http://localhost:34115` (Wails 开发服务器) 或连接 `http://localhost:3027` (后端 HTTP 服务)。
- **热重载**：修改 Go 代码或 Vue 代码，应用会自动重新编译或刷新。

#### 3. 分别运行 (高级)
如果你想单独调试，也可以分别运行：

```bash
# 终端 1: 运行前端 (Vite)
cd frontend
npm run dev

# 终端 2: 运行后端 (Wails)
wails dev
```
*(注意：通常直接用 `wails dev` 就足够了)*

### 构建命令
本项目提供了一键构建脚本 `build.sh`：

```bash
# 构建当前系统版本
./build.sh

# 一键构建所有平台版本 (Windows, macOS, Linux)
./build.sh -a

# 构建指定平台
./build.sh -p windows       # Windows
./build.sh -p macos-arm64   # macOS (Apple Silicon)
./build.sh -p macos-intel   # macOS (Intel)
./build.sh -p linux         # Linux
```

构建产物将输出到 `build/bin/` 目录。
