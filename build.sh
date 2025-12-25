#!/bin/bash
# 构建多平台版本

# 默认构建当前平台
PLATFORM=""

# 解析命令行参数
while getopts "p:afh" opt; do
  case $opt in
    a)
      PLATFORM="windows/amd64,darwin/amd64,darwin/arm64,linux/amd64"
      ;;
    p)
      case $OPTARG in
        "windows")
          PLATFORM="windows/amd64"
          ;;
        "macos-intel")
          PLATFORM="darwin/amd64"
          ;;
        "macos-arm64")
          PLATFORM="darwin/arm64"
          ;;
        "linux")
          PLATFORM="linux/amd64"
          ;;
        *)
          echo "无效的平台: $OPTARG"
          echo "支持的平台: windows, macos-intel, macos-arm64, linux"
          exit 1
          ;;
      esac
      ;;
    f)
      echo "🚀 正在独立构建前端项目..."
      
      # 生成版本文件
      echo "📝 生成前端版本文件..."
      TIMESTAMP=$(date +%s)
      BUILD_DATE=$(date '+%Y-%m-%d %H:%M:%S')
      
      cat > frontend/src/version.js << EOF
// 此文件由构建脚本自动生成 - 请勿手动编辑
export const FRONTEND_VERSION = '2.0.0'
export const BUILD_TIMESTAMP = '${TIMESTAMP}'
export const BUILD_DATE = '${BUILD_DATE}'
EOF
      echo "✅ 版本文件已生成: BUILD_DATE=${BUILD_DATE}"
      
      cd frontend && npm install && npm run build
      cd ..
      mkdir -p build/bin/frontend-dist
      cp -r frontend/dist/* build/bin/frontend-dist/
      echo "✅ 前端构建完成: build/bin/frontend-dist"
      exit 0
      ;;
    h)
      echo "用法: ./build.sh [选项]"
      echo "选项:"
      echo "  -a            构建所有平台 (Win/Mac/Linux)"
      echo "  -p <platform> 构建指定平台 (windows, macos-intel, macos-arm64, linux)"
      echo "  -f            仅构建前端项目"
      echo "  -h            显示帮助"
      exit 0
      ;;
    \?)
      echo "无效的选项: -$OPTARG" >&2
      exit 1
      ;;
  esac
done

# 生成前端版本文件(所有构建模式都需要)
echo "📝 生成前端版本文件..."
TIMESTAMP=$(date +%s)
BUILD_DATE=$(date '+%Y-%m-%d %H:%M:%S')

cat > frontend/src/version.js << EOF
// 此文件由构建脚本自动生成 - 请勿手动编辑
export const FRONTEND_VERSION = '2.0.0'
export const BUILD_TIMESTAMP = '${TIMESTAMP}'
export const BUILD_DATE = '${BUILD_DATE}'
EOF
echo "✅ 版本文件已生成: BUILD_DATE=${BUILD_DATE}"

# 构建命令
CMD="wails build"

if [ -n "$PLATFORM" ]; then
  CMD="$CMD -platform $PLATFORM"
  echo "正在构建平台: $PLATFORM"
else
  echo "正在构建当前平台..."
fi

# 执行构建
eval $CMD

if [ $? -eq 0 ]; then
    echo "✅ 构建成功!"
    
    # macOS 特殊处理：从 .app 包中提取二进制文件
    cd build/bin
    for app in *.app; do
        if [ -d "$app" ]; then
            binary_name=$(basename "$app" .app)
            # Wails 默认内部二进制名称为 go-chat (根据 wails.json outputfilename)
            if [ -f "$app/Contents/MacOS/go-chat" ]; then
                cp "$app/Contents/MacOS/go-chat" "./$binary_name"
                echo "📦 已提取命令行程序: build/bin/$binary_name"
            fi
        fi
    done
    cd ../..

    echo "输出目录: build/bin"
else
    echo "❌ 构建失败!"
    exit 1
fi
