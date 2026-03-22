# Stable Diffusion Go Bindings

基于 [purego](https://github.com/ebitengine/purego) 实现的纯 Go 绑定，无 CGO 依赖，覆盖 [stable-diffusion.cpp](https://github.com/leejet/stable-diffusion.cpp) 全功能。

## 特性

- **纯 Go 实现**: 使用 purego 进行动态库调用，无需 CGO
- **跨平台支持**: 支持 macOS、Linux、Windows 三大平台
- **Docker 一键部署**: 支持多平台镜像构建与运行
- **易用 API**: 简洁直观的 Go API 设计
- **功能完整**: 支持 txt2img、img2img、upscale 等全部功能

## 安装

```bash
go get github.com/example/sd-go
```

## 快速开始

### 1. 准备模型

下载 Stable Diffusion 模型文件（.safetensors 或 .ckpt 格式）并放置在 `models` 目录。

### 2. 运行示例

```bash
# 文本生成图像
make build
./build/simple -model models/model.safetensors -prompt "a beautiful landscape" -output output.png

# 图像生成图像
./build/img2img -model models/model.safetensors -input input.png -prompt "make it colorful" -output output.png

# 图像放大
./build/upscale -model models/esrgan_model.bin -input input.png -factor 4 -output output.png
```

### 3. 代码示例

```go
package main

import (
    "log"
    "github.com/example/sd-go/sd"
)

func main() {
    // 初始化库
    if err := sd.Init(); err != nil {
        log.Fatal(err)
    }

    // 创建参数
    params := sd.SDParams{
        ModelPath:  "models/model.safetensors",
        Prompt:     "a beautiful landscape",
        Width:      512,
        Height:     512,
        Seed:       42,
        CfgScale:   7.0,
        Threads:    4,
    }

    // 创建上下文
    ctx, err := sd.NewContext(params)
    if err != nil {
        log.Fatal(err)
    }
    defer ctx.Free()

    // 生成图像
    images, err := ctx.Generate(params)
    if err != nil {
        log.Fatal(err)
    }

    // 保存图像
    for i, img := range images {
        img.Save(fmt.Sprintf("output_%d.png", i))
    }
}
```

## Docker 部署

### 快速启动

```bash
# 构建并运行
docker-compose up -d

# 查看日志
docker-compose logs -f
```

### 多平台构建

```bash
# 构建多平台镜像
make docker-buildx
```

### 开发模式

```bash
# 启动开发容器（支持热重载）
make docker-run-dev
```

## API 文档

### SDParams 结构体

| 字段 | 类型 | 说明 | 默认值 |
|------|------|------|--------|
| ModelPath | string | 模型文件路径 | 必填 |
| VaePath | string | VAE 文件路径 | 可选 |
| Prompt | string | 正向提示词 | 必填 |
| NegativePrompt | string | 负向提示词 | 可选 |
| Width | int32 | 图像宽度 | 512 |
| Height | int32 | 图像高度 | 512 |
| SampleSteps | int32 | 采样步数 | 20 |
| Seed | int64 | 随机种子 | -1 |
| CfgScale | float32 | CFG 缩放 | 7.0 |
| Threads | int32 | 线程数 | 4 |

### 支持的平台

- **macOS**: x86_64, arm64 (Apple Silicon)
- **Linux**: x86_64, arm64
- **Windows**: x86_64

## 构建要求

### 本地构建

- Go 1.21+
- stable-diffusion.cpp 共享库

### Docker 构建

- Docker 20.10+
- Docker Compose 2.0+

## 测试

```bash
# 运行测试
make test

# 运行测试并生成覆盖率报告
make test-coverage

# 运行基准测试
make bench
```

## 项目结构

```
.
├── sd/                     # 核心库
│   ├── sd.go              # 主要 API
│   ├── sd_test.go         # 测试
│   ├── platform_darwin.go # macOS 平台代码
│   ├── platform_linux.go  # Linux 平台代码
│   └── platform_windows.go# Windows 平台代码
├── examples/              # 示例程序
│   ├── simple/           # txt2img 示例
│   ├── img2img/          # img2img 示例
│   └── upscale/          # upscale 示例
├── Dockerfile            # 生产镜像
├── Dockerfile.dev        # 开发镜像
├── docker-compose.yml    # Docker Compose 配置
├── Makefile             # 构建脚本
└── README.md            # 说明文档
```

## 许可证

MIT License
