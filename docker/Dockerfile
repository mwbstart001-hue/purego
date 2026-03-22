# 多阶段构建 Dockerfile
ARG GO_VERSION=1.21
ARG UBUNTU_VERSION=22.04

# 构建阶段
FROM golang:${GO_VERSION} AS builder

WORKDIR /app

# 安装依赖
RUN apt-get update && apt-get install -y --no-install-recommends \
    build-essential \
    cmake \
    git \
    && rm -rf /var/lib/apt/lists/*

# 克隆并构建 stable-diffusion.cpp
RUN git clone --recursive https://github.com/leejet/stable-diffusion.cpp.git /tmp/stable-diffusion.cpp \
    && cd /tmp/stable-diffusion.cpp \
    && mkdir build \
    && cd build \
    && cmake .. -DBUILD_SHARED_LIBS=ON \
    && make -j$(nproc) \
    && cp libstable-diffusion.so /usr/local/lib/ \
    && cp -r ../include /usr/local/include/stable-diffusion

# 复制go模块文件
COPY go.mod go.sum ./
RUN go mod download

# 复制源码
COPY . .

# 构建
RUN CGO_ENABLED=1 GOOS=linux GOARCH=amd64 go build -ldflags="-w -s" -o /app/sdcli ./examples/...

# 运行阶段
FROM ubuntu:${UBUNTU_VERSION}

WORKDIR /app

# 安装运行时依赖
RUN apt-get update && apt-get install -y --no-install-recommends \
    ca-certificates \
    libgomp1 \
    && rm -rf /var/lib/apt/lists/*

# 复制构建产物
COPY --from=builder /app/sdcli /app/
COPY --from=builder /usr/local/lib/libstable-diffusion.so /usr/local/lib/

# 更新库缓存
RUN ldconfig

# 设置环境变量
ENV LD_LIBRARY_PATH=/usr/local/lib:$LD_LIBRARY_PATH
ENV MODEL_PATH=/app/models
ENV OUTPUT_PATH=/app/output

# 创建目录
RUN mkdir -p ${MODEL_PATH} ${OUTPUT_PATH}

# 健康检查
HEALTHCHECK --interval=30s --timeout=10s --start-period=5s --retries=3 \
    CMD [ -f /app/sdcli ] || exit 1

# 卷挂载
VOLUME [ "${MODEL_PATH}", "${OUTPUT_PATH}" ]

# 默认命令
ENTRYPOINT [ "/app/sdcli" ]
CMD [ "--help" ]
