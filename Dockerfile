# Multi-stage Dockerfile for building stable-diffusion.cpp Go bindings
# Supports multiple platforms: linux/amd64, linux/arm64

# Build stage
FROM --platform=$BUILDPLATFORM golang:1.21-alpine AS builder

ARG TARGETOS
ARG TARGETARCH
ARG BUILD_VERSION=master

# Install build dependencies
RUN apk add --no-cache \
    git \
    cmake \
    build-base \
    g++ \
    gcc \
    linux-headers \
    libgomp \
    openblas-dev

# Set working directory
WORKDIR /build

# Clone stable-diffusion.cpp
RUN git clone --recursive https://github.com/leejet/stable-diffusion.cpp.git && \
    cd stable-diffusion.cpp && \
    git checkout ${BUILD_VERSION}

# Build stable-diffusion.cpp shared library
WORKDIR /build/stable-diffusion.cpp

# Configure and build based on architecture
RUN cmake -B build \
    -DCMAKE_BUILD_TYPE=Release \
    -DSD_BUILD_SHARED_LIBS=ON \
    -DSD_METAL=OFF \
    -DSD_CUDA=OFF \
    -DSD_VULKAN=OFF \
    -DSD_OPENMP=ON \
    -DSD_AVX=ON \
    -DSD_AVX2=ON \
    -DSD_AVX512=OFF \
    -DSD_FMA=ON \
    -DSD_F16C=ON && \
    cmake --build build --config Release -j$(nproc)

# Copy the built library
RUN cp build/libstable-diffusion.so /build/libstable-diffusion.so

# Go build stage
FROM --platform=$BUILDPLATFORM golang:1.21-alpine AS go-builder

WORKDIR /app

# Copy go mod files
COPY go.mod go.sum ./

# Download dependencies
RUN go mod download

# Copy source code
COPY . .

# Copy the built library from previous stage
COPY --from=builder /build/libstable-diffusion.so /usr/local/lib/

# Run tests
RUN go test -v ./...

# Build the example
RUN go build -o sd-example ./examples/simple

# Final stage - minimal runtime image
FROM alpine:latest

# Install runtime dependencies
RUN apk add --no-cache \
    ca-certificates \
    libgomp \
    openblas \
    libstdc++

# Copy the shared library
COPY --from=builder /build/libstable-diffusion.so /usr/local/lib/

# Copy the example binary
COPY --from=go-builder /app/sd-example /usr/local/bin/

# Update library cache
RUN ldconfig /usr/local/lib || true

# Set environment variables
ENV LD_LIBRARY_PATH=/usr/local/lib:$LD_LIBRARY_PATH

# Create workspace directory
WORKDIR /workspace

# Default command
CMD ["sd-example"]
