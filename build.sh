#!/bin/bash

# Syntra CLI Build Script

set -e

APP_NAME="syntra"
VERSION=${VERSION:-"1.0.0"}
BUILD_TIME=$(date -u +"%Y-%m-%dT%H:%M:%SZ")
GIT_COMMIT=$(git rev-parse --short HEAD 2>/dev/null || echo "unknown")

LDFLAGS="-X main.Version=${VERSION} -X main.BuildTime=${BUILD_TIME} -X main.GitCommit=${GIT_COMMIT}"

echo "Building Syntra CLI v${VERSION}"
echo "Git commit: ${GIT_COMMIT}"
echo "Build time: ${BUILD_TIME}"
echo ""

# Create build directory
mkdir -p dist

# Build for multiple platforms
PLATFORMS=(
    "windows/amd64"
    "windows/386"
    "linux/amd64"
    "linux/386"
    "linux/arm64"
    "darwin/amd64"
    "darwin/arm64"
)

for platform in "${PLATFORMS[@]}"; do
    IFS='/' read -r OS ARCH <<< "$platform"
    
    output_name="${APP_NAME}"
    if [ "$OS" = "windows" ]; then
        output_name="${APP_NAME}.exe"
    fi
    
    output_path="dist/${APP_NAME}-${OS}-${ARCH}"
    if [ "$OS" = "windows" ]; then
        output_path="${output_path}.exe"
    fi
    
    echo "Building for ${OS}/${ARCH}..."
    
    env GOOS="$OS" GOARCH="$ARCH" go build \
        -ldflags="$LDFLAGS" \
        -o "$output_path" \
        .
    
    if [ $? -eq 0 ]; then
        echo "✅ Built: $output_path"
    else
        echo "❌ Failed to build for ${OS}/${ARCH}"
        exit 1
    fi
done

echo ""
echo "🎉 Build completed successfully!"
echo "📁 Binaries are in the 'dist' directory:"
ls -la dist/
