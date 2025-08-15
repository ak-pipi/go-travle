#!/bin/bash

# 设置代理环境变量
export HTTP_PROXY=http://127.0.0.1:10887
export HTTPS_PROXY=http://127.0.0.1:10887

echo "🚀 启动Go Gin服务器"
echo "🌐 代理设置: HTTP_PROXY=$HTTP_PROXY, HTTPS_PROXY=$HTTPS_PROXY"

# 编译并运行服务器
go build -o main .
./main 