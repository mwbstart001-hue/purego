#!/bin/bash
set -e

PROJECT_NAME="sdcli"
VERSION=${VERSION:-"0.1.0"}
BUILD_TIME=$(date +%Y%m%d%H%M%S)
GIT_COMMIT=$(git rev-parse --short HEAD 2>/dev/null || echo "unknown")

LDFLAGS="-ldflags '-X main.Version=${VERSION} -X main.BuildTime=${BUILD_TIME} -X main.GitCommit=${GIT_COMMIT} -w -s'"

# 输出目录
OUTPUT_DIR="dist"
mkdir -p ${OUTPUT_DIR}

echo "Building ${PROJECT_NAME} ${VERSION}..."

# 平台列表
PLATFORMS=(
    "darwin/amd64"
    "darwin/arm64"
    "linux/amd64"
    "linux/arm64"
    "windows/amd64"
)

# 编译函数
build() {
    local GOOS=$1
    local GOARCH=$2
    local CGO_ENABLED=$3
    
    local EXT=""
    if [ "${GOOS}" = "windows" ]; then
        EXT=".exe"
    fi
    
    local OUTPUT_NAME="${PROJECT_NAME}_${GOOS}_${GOARCH}${EXT}"
    echo "Building for ${GOOS}/${GOARCH} (CGO=${CGO_ENABLED})..."
    
    if [ "${CGO_ENABLED}" = "1" ]; then
        # CGO 编译需要对应平台的交叉编译工具链
        if [ "${GOOS}" = "linux" ] && [ "${GOARCH}" = "amd64" ]; then
            CC="x86_64-linux-gnu-gcc"
            CXX="x86_64-linux-gnu-g++"
        elif [ "${GOOS}" = "linux" ] && [ "${GOARCH}" = "arm64" ]; then
            CC="aarch64-linux-gnu-gcc"
            CXX="aarch64-linux-gnu-g++"
        elif [ "${GOOS}" = "windows" ] && [ "${GOARCH}" = "amd64" ]; then
            CC="x86_64-w64-mingw32-gcc"
            CXX="x86_64-w64-mingw32-g++"
        else
            CC=""
            CXX=""
        fi
        
        env CGO_ENABLED=${CGO_ENABLED} GOOS=${GOOS} GOARCH=${GOARCH} CC=${CC} CXX=${CXX} \
            go build ${LDFLAGS} -o ${OUTPUT_DIR}/${OUTPUT_NAME} ./examples/...
    else
        # Pure Go 编译（无CGO）
        env CGO_ENABLED=0 GOOS=${GOOS} GOARCH=${GOARCH} \
            go build ${LDFLAGS} -o ${OUTPUT_DIR}/${OUTPUT_NAME}_purego ./examples/...
    fi
    
    if [ $? -eq 0 ]; then
        echo "  Successfully built: ${OUTPUT_DIR}/${OUTPUT_NAME}"
    else
        echo "  Failed to build for ${GOOS}/${GOARCH}"
    fi
}

# 编译所有平台
for PLATFORM in "${PLATFORMS[@]}"; do
    GOOS=${PLATFORM%/*}
    GOARCH=${PLATFORM#*/}
    
    # 无CGO版本（所有平台）
    build ${GOOS} ${GOARCH} 0
    
    # CGO版本（仅本机平台或有交叉编译链时）
    if [ "${GOOS}" = "$(go env GOOS)" ] && [ "${GOARCH}" = "$(go env GOARCH)" ]; then
        build ${GOOS} ${GOARCH} 1
    fi
done

echo "Build completed! Output directory: ${OUTPUT_DIR}"
ls -lh ${OUTPUT_DIR}/
