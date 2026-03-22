# 多平台交叉编译构建器镜像
FROM --platform=$BUILDPLATFORM golang:1.21-bookworm AS builder

ARG TARGETOS
ARG TARGETARCH
ARG BUILDPLATFORM

# 安装必要的构建工具和交叉编译链
RUN apt-get update && apt-get install -y --no-install-recommends \
    build-essential \
    cmake \
    git \
    # AMD64 交叉编译链
    gcc-x86-64-linux-gnu \
    g++-x86-64-linux-gnu \
    # ARM64 交叉编译链
    gcc-aarch64-linux-gnu \
    g++-aarch64-linux-gnu \
    # Windows 交叉编译链
    mingw-w64 \
    && rm -rf /var/lib/apt/lists/*

# 设置工作目录
WORKDIR /app

# 复制源码
COPY . .

# 下载依赖
RUN go mod download

# 构建脚本
RUN chmod +x scripts/build.sh

# 构建参数
ENV VERSION=0.1.0
ENV OUTPUT_DIR=/app/dist

# 默认构建命令
CMD ["scripts/build.sh"]
