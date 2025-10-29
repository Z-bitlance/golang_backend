#!/bin/bash

# Swagger文档生成脚本

set -e

echo "📚 生成Swagger API文档..."

# 检查swag命令是否安装
if ! command -v swag &> /dev/null; then
    echo "❌ swag命令未找到，正在安装..."
    go install github.com/swaggo/swag/cmd/swag@latest
    # 确保PATH包含Go bin目录
    export PATH=$PATH:$(go env GOPATH)/bin
fi


# 生成Swagger文档
echo "🔄 正在生成文档..."
swag init -g docs/main.go -o docs/

# 检查生成是否成功
if [ -f "docs/docs.go" ] && [ -f "docs/swagger.json" ] && [ -f "docs/swagger.yaml" ]; then
    echo "✅ Swagger文档生成成功！"
    echo "📁 生成的文件："
    echo "   - docs/docs.go"
    echo "   - docs/swagger.json"
    echo "   - docs/swagger.yaml"
    echo ""
    echo "🌐 访问文档："
    echo "   - Swagger UI: http://localhost:8081/swagger/"
    echo "   - API文档: http://localhost:8081/docs"
    echo "   - JSON格式: http://localhost:8081/swagger/doc.json"
else
    echo "❌ Swagger文档生成失败！"
    exit 1
fi

