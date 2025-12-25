package main

import (
	"database/sql"
	"embed"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"log"
	"math/rand"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	_ "modernc.org/sqlite"

	"github.com/gorilla/websocket"
	"github.com/rs/cors"
	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/mac"
)

const Version = "2.0.0"

// 新增：支持人类可读单位的 ByteSize 类型
type ByteSize int64

func (b *ByteSize) String() string {
	return strconv.FormatInt(int64(*b), 10)
}

func (b *ByteSize) Set(value string) error {
	if value == "" {
		return errors.New("size cannot be empty")
	}
	value = strings.ToLower(strings.TrimSpace(value))

	var multiplier int64 = 1
	switch {
	case strings.HasSuffix(value, "g"):
		multiplier = 1 << 30
		value = strings.TrimSuffix(value, "g")
	case strings.HasSuffix(value, "m"):
		multiplier = 1 << 20
		value = strings.TrimSuffix(value, "m")
	case strings.HasSuffix(value, "k"):
		multiplier = 1 << 10
		value = strings.TrimSuffix(value, "k")
	}

	num, err := strconv.ParseFloat(value, 64)
	if err != nil {
		return fmt.Errorf("invalid size: %s", value)
	}

	*b = ByteSize(num * float64(multiplier))
	return nil
}

// 全局配置变量（由 flag 解析）
var (
	port       = flag.Int("port", 0, "服务监听端口 (0 = 优先读取配置文件)")
	uploadDir  = flag.String("upload-dir", "", "文件上传目录 (默认为 'uploads')")
	serverMode = flag.Bool("server", false, "纯服务端模式 (不启动 GUI)")
	maxSize    = ByteSize(50 << 20) // 默认 50 MiB
)

type Config struct {
	Port      int    `json:"port"`
	UploadDir string `json:"upload_dir"`
}

func loadConfig() (*Config, error) {
	// 获取可执行文件所在目录
	ex, err := os.Executable()
	if err != nil {
		return nil, err
	}
	configPath := filepath.Join(filepath.Dir(ex), "config.json")

	// 如果是开发环境（go run），可能找不到 correct executable path，尝试当前目录
	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		configPath = "config.json"
	}

	data, err := os.ReadFile(configPath)
	if err != nil {
		return nil, err
	}

	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}
	return &cfg, nil
}

//go:embed all:frontend/dist
var assets embed.FS

var (
	startTime = time.Now()
	clients   = make(map[*websocket.Conn]string)
	clientsMu sync.RWMutex

	// 反向索引：userId -> conn，用于精确转发信令到目标对端
	userIdToConn = make(map[string]*websocket.Conn)

	fileList = make(map[string]FileInfo)
	filesMu  sync.RWMutex

	db *sql.DB
)

type Message struct {
	Text string `json:"text"`
	From string `json:"from"`
	To   string `json:"to,omitempty"`
	Time string `json:"time"`
}

type WSMessage struct {
	Type string  `json:"type"`
	Data Message `json:"data"`
}

type ServiceInfo struct {
	Version     string `json:"version"`
	StartTime   string `json:"startTime"`
	Uptime      string `json:"uptime"`
	OnlineUsers int    `json:"onlineUsers"`
}

type FileInfo struct {
	Name       string    `json:"name"`
	SavedName  string    `json:"savedName"`
	Size       int64     `json:"size"`
	Uploaded   time.Time `json:"uploaded"`
	URL        string    `json:"url"`
	UploaderID string    `json:"uploaderId"`
	MimeType   string    `json:"mimeType"`
}

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

func printLogo() {
	logo := `
  _____        _____ _           _
 / ____|      / ____| |         | |
| |  __  ___ | |    | |__   __ _| |_ ___
| | |_ |/ _ \| |    | '_ \ / _` + "`" + ` | __/ __|
| |__| | (_) | |____| | | | (_| | |_\__ \
 \_____|\___/ \_____|_| |_|\__,_|\__|___/

         Real-time Chat & File Sharing
                 Version %s
`
	fmt.Printf(logo, Version)
}

func getLocalIP() string {
	interfaces, err := net.Interfaces()
	if err != nil {
		return "127.0.0.1"
	}

	for _, iface := range interfaces {
		if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 {
			continue
		}

		addrs, err := iface.Addrs()
		if err != nil {
			continue
		}

		for _, addr := range addrs {
			if ipnet, ok := addr.(*net.IPNet); ok && !ipnet.IP.IsLoopback() {
				if ip4 := ipnet.IP.To4(); ip4 != nil && !strings.HasPrefix(ip4.String(), "172.17.") {
					return ip4.String()
				}
			}
		}
	}

	return "127.0.0.1"
}

func generateUserID() string {
	const letters = "ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	b := make([]byte, 6)
	for i := range b {
		b[i] = letters[rand.Intn(len(letters))]
	}
	return string(b)
}

func broadcast(msg WSMessage) {
	clientsMu.RLock()
	defer clientsMu.RUnlock()

	// 持久化到群聊 (target = "group")
	if msg.Type == "message" {
		saveMessage("group", msg.Data)
	}

	data, _ := json.Marshal(msg)
	for client := range clients {
		if err := client.WriteMessage(websocket.TextMessage, data); err != nil {
			log.Printf("广播失败: %v", err)
		}
	}
}

func saveMessage(chatId string, m Message) {
	if db == nil {
		return
	}
	_, err := db.Exec(`INSERT INTO messages (chat_id, sender, receiver, text, time) VALUES (?, ?, ?, ?, ?)`,
		chatId, m.From, m.To, m.Text, m.Time)
	if err != nil {
		log.Printf("保存消息失败: %v", err)
		return
	}

	// 限制保留 100 条
	var count int
	db.QueryRow(`SELECT COUNT(*) FROM messages WHERE chat_id = ?`, chatId).Scan(&count)
	if count > 100 {
		_, err = db.Exec(`DELETE FROM messages WHERE id IN (SELECT id FROM messages WHERE chat_id = ? ORDER BY id ASC LIMIT ?)`,
			chatId, count-100)
		if err != nil {
			log.Printf("清理旧消息失败: %v", err)
		}
	}
}

// 简易信令消息结构（用于 WebRTC 建链）
type SignalMessage struct {
	Type    string                 `json:"type"`    // offer/answer/candidate
	From    string                 `json:"from"`    // 发送者 userId
	To      string                 `json:"to"`      // 目标 userId
	Payload map[string]interface{} `json:"payload"` // SDP/ICE
}

func forwardSignal(toUserId string, payload interface{}) error {
	clientsMu.RLock()
	defer clientsMu.RUnlock()
	conn := userIdToConn[toUserId]
	if conn == nil {
		return fmt.Errorf("target user %s not found", toUserId)
	}
	data, _ := json.Marshal(payload)
	return conn.WriteMessage(websocket.TextMessage, data)
}

func wsHandler(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("WebSocket 升级失败: %v", err)
		return
	}
	defer conn.Close()

	// 支持通过查询参数 uid 指定固定用户ID（用于持久化身份）
	want := r.URL.Query().Get("uid")
	userID := want
	if userID == "" {
		userID = generateUserID()
	}
	// 若已存在同名在线用户，避免冲突（追加随机后缀）
	clientsMu.RLock()
	_, taken := userIdToConn[userID]
	clientsMu.RUnlock()
	if taken {
		userID = generateUserID()
	}

	clientsMu.Lock()
	clients[conn] = userID
	userIdToConn[userID] = conn
	count := len(clients)
	// 更新在线用户列表
	var users []string
	for _, uid := range clients {
		users = append(users, uid)
	}
	clientsMu.Unlock()

	conn.WriteMessage(websocket.TextMessage, mustMarshal(map[string]interface{}{
		"type":   "init",
		"userId": userID,
	}))
	broadcast(WSMessage{Type: "users", Data: Message{Text: strings.Join(users, ","), From: "system", Time: time.Now().Format("15:04:05")}})

	now := time.Now().Format("15:04:05")
	broadcast(WSMessage{
		Type: "message",
		Data: Message{
			Text: fmt.Sprintf("👥 用户 %s 上线，当前在线: %d", userID, count),
			From: "system",
			Time: now,
		},
	})

	log.Printf("👥 用户 %s 上线，当前在线: %d", userID, count)

	defer func() {
		clientsMu.Lock()
		delete(clients, conn)
		delete(userIdToConn, userID)
		newCount := len(clients)
		// 更新在线用户列表
		var users []string
		for _, uid := range clients {
			users = append(users, uid)
		}
		clientsMu.Unlock()

		broadcast(WSMessage{Type: "users", Data: Message{Text: strings.Join(users, ","), From: "system", Time: time.Now().Format("15:04:05")}})
		broadcast(WSMessage{
			Type: "message",
			Data: Message{
				Text: fmt.Sprintf("👋 用户 %s 离线，当前在线: %d", userID, newCount),
				From: "system",
				Time: time.Now().Format("15:04:05"),
			},
		})
		log.Printf("👋 用户 %s 离线，当前在线: %d", userID, newCount)
	}()

	for {
		_, msgBytes, err := conn.ReadMessage()
		if err != nil {
			break
		}
		// 解析消息封装
		var envelope struct {
			Type string          `json:"type"`
			Data json.RawMessage `json:"data"`
		}
		if err := json.Unmarshal(msgBytes, &envelope); err == nil && envelope.Type == "signal" {
			var s SignalMessage
			if err := json.Unmarshal(envelope.Data, &s); err == nil && s.Type != "" && s.To != "" {
				// 添加来源（如前端未填充）
				if s.From == "" {
					s.From = userID
				}
				payload := map[string]interface{}{
					"type": "signal",
					"data": s,
				}
				if err := forwardSignal(s.To, payload); err != nil {
					log.Printf("转发信令失败: %v", err)
				}
			}
		}
	}
}

func sendHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		Message string `json:"message"`
		From    string `json:"from"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	if req.Message == "" || req.From == "" {
		http.Error(w, "Missing 'message' or 'from'", http.StatusBadRequest)
		return
	}

	now := time.Now().Format("15:04:05")
	broadcast(WSMessage{
		Type: "message",
		Data: Message{
			Text: req.Message,
			From: req.From,
			Time: now,
		},
	})

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}

// 私聊消息：只发给目标与发送者自己
func sendPrivateHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req struct {
		Message string `json:"message"`
		From    string `json:"from"`
		To      string `json:"to"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}
	if req.Message == "" || req.From == "" || req.To == "" {
		http.Error(w, "Missing 'message' or 'from' or 'to'", http.StatusBadRequest)
		return
	}
	clientsMu.RLock()
	targetConn := userIdToConn[req.To]
	senderConn := userIdToConn[req.From]
	clientsMu.RUnlock()
	if targetConn == nil {
		http.Error(w, "Target user not online", http.StatusNotFound)
		return
	}
	now := time.Now().Format("15:04:05")
	payload := WSMessage{Type: "private", Data: Message{Text: req.Message, From: req.From, To: req.To, Time: now}}

	// 持久化私聊 (chat_id 用双方 ID 排序组合以唯一标识会话)
	ids := []string{req.From, req.To}
	sort.Strings(ids)
	chatId := "private:" + strings.Join(ids, "-")
	saveMessage(chatId, payload.Data)

	data, _ := json.Marshal(payload)
	// 发给对方
	if err := targetConn.WriteMessage(websocket.TextMessage, data); err != nil {
		log.Printf("私聊发送失败(对方): %v", err)
	}
	// 回显给自己
	if senderConn != nil {
		if err := senderConn.WriteMessage(websocket.TextMessage, data); err != nil {
			log.Printf("私聊发送失败(自己): %v", err)
		}
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}

func uploadHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// 使用配置的 maxSize 限制
	err := r.ParseMultipartForm(int64(maxSize))
	if err != nil {
		http.Error(w, fmt.Sprintf("File too large (max %.1f MB)", float64(maxSize)/(1<<20)), http.StatusBadRequest)
		return
	}

	file, handler, err := r.FormFile("file")
	if err != nil {
		http.Error(w, "No file uploaded", http.StatusBadRequest)
		return
	}
	defer file.Close()

	if handler.Size > int64(maxSize) {
		http.Error(w, fmt.Sprintf("File too large (max %.1f MB)", float64(maxSize)/(1<<20)), http.StatusBadRequest)
		return
	}

	ext := filepath.Ext(handler.Filename)
	savedName := fmt.Sprintf("%d%s", time.Now().UnixNano(), ext)
	savePath := filepath.Join(*uploadDir, savedName)

	out, err := os.Create(savePath)
	if err != nil {
		log.Printf("保存文件失败: %v", err)
		http.Error(w, "Server error", http.StatusInternalServerError)
		return
	}
	defer out.Close()

	_, err = io.Copy(out, file)
	if err != nil {
		http.Error(w, "Server error", http.StatusInternalServerError)
		return
	}

	// 获取文件 MIME 类型
	mimeType := handler.Header.Get("Content-Type")
	if mimeType == "" {
		mimeType = "application/octet-stream"
	}

	uploaderID := r.FormValue("uploaderId")

	info := FileInfo{
		Name:       handler.Filename,
		SavedName:  savedName,
		Size:       handler.Size,
		Uploaded:   time.Now(),
		URL:        "/files/" + savedName,
		UploaderID: uploaderID,
		MimeType:   mimeType,
	}

	filesMu.Lock()
	fileList[savedName] = info
	filesMu.Unlock()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(info)
}

func listFilesHandler(w http.ResponseWriter, r *http.Request) {
	filesMu.RLock()
	list := make([]FileInfo, 0, len(fileList))
	for _, f := range fileList {
		list = append(list, f)
	}
	filesMu.RUnlock()

	sort.Slice(list, func(i, j int) bool {
		return list[i].Uploaded.After(list[j].Uploaded)
	})

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(list)
}

// listAllFilesHandler 扫描磁盘 uploads 目录，返回真实存在的文件列表（与内存合并）
func listAllFilesHandler(w http.ResponseWriter, r *http.Request) {
	entries, err := os.ReadDir(*uploadDir)
	if err != nil {
		http.Error(w, "Server error", http.StatusInternalServerError)
		return
	}

	var list []FileInfo
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		name := e.Name()
		full := filepath.Join(*uploadDir, name)
		st, err := os.Stat(full)
		if err != nil {
			continue
		}

		// 如果内存里有记录，尽量保留原始名称
		filesMu.RLock()
		fi, ok := fileList[name]
		filesMu.RUnlock()

		item := FileInfo{
			Name:      name,
			SavedName: name,
			Size:      st.Size(),
			Uploaded:  st.ModTime(),
			URL:       "/files/" + name,
		}
		if ok && fi.Name != "" {
			item.Name = fi.Name
		}
		list = append(list, item)
	}

	sort.Slice(list, func(i, j int) bool { return list[i].Uploaded.After(list[j].Uploaded) })

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(list)
}

func deleteFileHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	path := r.URL.Path[len("/api/files/"):]
	savedName := filepath.Base(path)
	if savedName == "" || savedName == "." || savedName == "/" {
		http.Error(w, "Invalid filename", http.StatusBadRequest)
		return
	}

	filesMu.RLock()
	info, exists := fileList[savedName]
	filesMu.RUnlock()

	if !exists {
		http.Error(w, "File not found", http.StatusNotFound)
		return
	}

	// 权限校验：如果提供了 callerId，则检查是否匹配
	callerID := r.URL.Query().Get("callerId")
	if callerID != "" && info.UploaderID != "" && info.UploaderID != callerID {
		http.Error(w, "Permission denied", http.StatusForbidden)
		return
	}

	filePath := filepath.Join(*uploadDir, savedName)
	// 再次确保路径安全
	if !strings.HasPrefix(filepath.Clean(filePath), filepath.Clean(*uploadDir)) {
		http.Error(w, "Invalid path", http.StatusBadRequest)
		return
	}

	if err := os.Remove(filePath); err != nil && !os.IsNotExist(err) {
		log.Printf("删除文件失败 %s: %v", filePath, err)
		http.Error(w, "Server error", http.StatusInternalServerError)
		return
	}

	filesMu.Lock()
	delete(fileList, savedName)
	filesMu.Unlock()

	w.WriteHeader(http.StatusNoContent)
}

// deleteRealFileHandler 真实删除：不依赖内存索引，直接按磁盘文件名删除
func deleteRealFileHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	path := r.URL.Path[len("/api/files/all/"):]
	savedName := filepath.Base(path)
	if savedName == "" || strings.Contains(savedName, "..") || !strings.Contains(path, savedName) {
		http.Error(w, "Invalid filename", http.StatusBadRequest)
		return
	}
	filePath := filepath.Join(*uploadDir, savedName)
	if err := os.Remove(filePath); err != nil {
		if os.IsNotExist(err) {
			// 即使文件不存在也视为成功，保证幂等
			w.WriteHeader(http.StatusNoContent)
			return
		}
		log.Printf("真实删除失败 %s: %v", filePath, err)
		http.Error(w, "Server error", http.StatusInternalServerError)
		return
	}
	// 同步内存索引（若存在）
	filesMu.Lock()
	delete(fileList, savedName)
	filesMu.Unlock()
	w.WriteHeader(http.StatusNoContent)
}

func infoHandler(w http.ResponseWriter, r *http.Request) {
	clientsMu.RLock()
	online := len(clients)
	clientsMu.RUnlock()

	uptime := time.Since(startTime).Round(time.Second)
	uptimeStr := fmt.Sprintf("%v", uptime)

	info := ServiceInfo{
		Version:     Version,
		StartTime:   startTime.Format(time.RFC3339),
		Uptime:      uptimeStr,
		OnlineUsers: online,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(info)
}

func historyHandler(w http.ResponseWriter, r *http.Request) {
	chatId := r.URL.Query().Get("chatId")
	if chatId == "" {
		chatId = "group"
	}

	rows, err := db.Query(`SELECT sender, receiver, text, time FROM messages WHERE chat_id = ? ORDER BY id ASC`, chatId)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var history []Message
	for rows.Next() {
		var m Message
		if err := rows.Scan(&m.From, &m.To, &m.Text, &m.Time); err != nil {
			continue
		}
		history = append(history, m)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(history)
}

func initDB() {
	var err error
	dbPath := filepath.Join(filepath.Dir(*uploadDir), "chat.db")
	db, err = sql.Open("sqlite", dbPath)
	if err != nil {
		log.Fatalf("无法打开数据库: %v", err)
	}

	_, err = db.Exec(`CREATE TABLE IF NOT EXISTS messages (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		chat_id TEXT,
		sender TEXT,
		receiver TEXT,
		text TEXT,
		time TEXT
	)`)
	if err != nil {
		log.Fatalf("无法创建表: %v", err)
	}
	log.Printf("📁 数据库已初始化: %s", dbPath)
}

func mustMarshal(v interface{}) []byte {
	b, err := json.Marshal(v)
	if err != nil {
		panic(err)
	}
	return b
}

func runServer() {
	// 创建上传目录（使用配置值）
	if err := os.MkdirAll(*uploadDir, 0755); err != nil {
		log.Fatalf("❌ 无法创建上传目录 %s: %v", *uploadDir, err)
	}

	localIP := getLocalIP()
	addr := fmt.Sprintf(":%d", *port)

	// 静态资源 (统一使用 frontend/dist)
	publicFS, err := fs.Sub(assets, "frontend/dist")
	if err != nil {
		log.Printf("❌ 无法挂载静态资源: %v", err)
	}

	mux := http.NewServeMux()
	if err == nil {
		mux.Handle("/", http.FileServer(http.FS(publicFS)))
	}

	// API 路由
	mux.HandleFunc("/ws", wsHandler)
	mux.HandleFunc("/send", sendHandler)
	mux.HandleFunc("/send/private", sendPrivateHandler)
	mux.HandleFunc("/upload", uploadHandler)
	mux.HandleFunc("/api/files", listFilesHandler)
	mux.HandleFunc("/api/files/all", listAllFilesHandler)
	mux.HandleFunc("/api/files/", deleteFileHandler)
	mux.HandleFunc("/api/files/all/", deleteRealFileHandler)
	mux.HandleFunc("/info", infoHandler)
	mux.HandleFunc("/api/history", historyHandler)

	// 文件下载服务
	mux.Handle("/files/", http.StripPrefix("/files/", http.FileServer(http.Dir(*uploadDir))))

	handler := cors.AllowAll().Handler(mux)

	initDB()
	fmt.Println("🚀 聊天服务已启动 (Background)")
	fmt.Printf("   WebSocket: ws://%s:%d/ws\n", localIP, *port)
	fmt.Printf("   发送消息:  POST http://%s:%d/send\n", localIP, *port)
	fmt.Printf("   上传文件:  POST http://%s:%d/upload\n", localIP, *port)
	fmt.Printf("   服务信息:  GET  http://%s:%d/info\n", localIP, *port)
	fmt.Printf("   文件管理:  http://%s:%d/files.html\n", localIP, *port)
	fmt.Printf("   前端页面:   http://%s:%d/\n", localIP, *port)
	fmt.Printf("   配置: 端口=%d, 上传目录=%s\n", *port, *uploadDir)

	if err := http.ListenAndServe(addr, handler); err != nil {
		log.Printf("Server start error: %s", err)
	}
}

func main() {
	// 自定义帮助信息
	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "\nGo Chat v%s\n", Version)
		fmt.Fprintf(os.Stderr, "Usage: %s [options]\n\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "Options:\n")
		flag.PrintDefaults()
		fmt.Fprintf(os.Stderr, "\nExamples:\n")
		fmt.Fprintf(os.Stderr, "  %s -server -port 8080\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "  %s -upload-dir /data/files\n\n", os.Args[0])
	}

	// 解析命令行参数
	flag.Var(&maxSize, "max-size", "单文件最大大小 (e.g. 10m, 1g)")
	flag.Parse()

	// 尝试加载配置文件
	cfg, cfgErr := loadConfig()
	if cfgErr == nil {
		if *port == 0 && cfg.Port > 0 {
			*port = cfg.Port
		}
		if *uploadDir == "uploads" && cfg.UploadDir != "" {
			*uploadDir = cfg.UploadDir
		}
	}

	// 默认值回退
	if *port == 0 {
		*port = 3027
	}
	if *uploadDir == "" {
		*uploadDir = "uploads"
	}

	// 打印启动 Logo
	printLogo()

	// 如果是服务端模式，直接阻塞运行
	if *serverMode {
		fmt.Println("🔥 运行在纯服务端模式 (Server Mode)")
		runServer()
		return
	}

	// 否则后台启动 HTTP Server
	go runServer()

	// 启动 Wails App
	app := NewApp()

	err := wails.Run(&options.App{
		Title:  "Go Chat",
		Width:  1024,
		Height: 768,
		AssetServer: &assetserver.Options{
			Assets: assets,
		},
		BackgroundColour: &options.RGBA{R: 240, G: 242, B: 245, A: 1},
		OnStartup:        app.startup,
		Bind: []interface{}{
			app,
		},
		Mac: &mac.Options{
			TitleBar: &mac.TitleBar{
				TitlebarAppearsTransparent: true,
				HideTitle:                  false,
				HideTitleBar:               false,
				FullSizeContent:            true,
				UseToolbar:                 false,
				HideToolbarSeparator:       true,
			},
			Appearance:           mac.NSAppearanceNameDarkAqua,
			WebviewIsTransparent: true,
			WindowIsTranslucent:  true,
		},
	})

	if err != nil {
		println("Error:", err.Error())
	}
}
