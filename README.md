# cos-upload

## 项目功能

`cos-upload` 是一个用 Go 编写的腾讯云 COS 单文件上传工具。它保留原文件名，实时显示上传进度和文件大小，并请求 COS 拒绝覆盖同名文件。

**使用场景**　在当前腾讯云容器服务（TKE）环境中，控制台无法上传超过 10 MB 的文件。遇到这种情况，可以在容器内运行 `cos-upload`，将文件直接上传到 COS 桶的指定目录。

## 使用方式

```sh
# ./cos-upload <本地文件路径> <桶内目录>
./cos-upload /tmp/data.jsonl imports/
./cos-upload ./backup.zip /
```

第一条命令上传到 `imports/data.jsonl`，第二条上传到桶根目录。目标目录从桶根目录算起，程序不会自动添加前缀。

## 项目结构

```text
cos-upload/
├── main.go          # 参数校验和文件上传
├── progress.go      # 进度条和文件大小显示
├── credentials.go   # COS 桶地址和访问凭证，Git 已忽略
├── main_test.go     # 上传和进度测试
├── go.mod           # Go 版本和依赖
├── go.sum           # 依赖校验信息
└── README.md        # 项目说明
```

## 多环境构建命令

使用 Go 1.24 或更高版本，在项目根目录的 Bash 或 Zsh 中按目标平台选择一条命令。构建前请确认 `credentials.go` 中的桶地址和凭证。**生成的程序内含生产密钥，请勿公开分发。**

```sh
# 当前系统
go build -o cos-upload .

# Linux（x86-64 / ARM64）
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o dist/linux-amd64/cos-upload .
CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -o dist/linux-arm64/cos-upload .

# macOS（Intel / Apple 芯片）
CGO_ENABLED=0 GOOS=darwin GOARCH=amd64 go build -o dist/darwin-amd64/cos-upload .
CGO_ENABLED=0 GOOS=darwin GOARCH=arm64 go build -o dist/darwin-arm64/cos-upload .

# Windows（x86-64 / ARM64）
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -o dist/windows-amd64/cos-upload.exe .
CGO_ENABLED=0 GOOS=windows GOARCH=arm64 go build -o dist/windows-arm64/cos-upload.exe .
```
