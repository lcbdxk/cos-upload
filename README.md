# cos-upload

## 项目功能

`cos-upload` 是一个用 Go 编写的腾讯云 COS 单文件上传工具。它保留原文件名，实时显示上传进度和文件大小，并请求 COS 拒绝覆盖同名文件。

**使用场景**　在当前腾讯云容器服务（TKE）环境中，控制台无法上传超过 10 MB 的文件。遇到这种情况，可以在容器内运行 `cos-upload`，将文件直接上传到 COS 桶的指定目录。

## 首次配置

从 Release 下载对应平台的程序和 `config.example.json`，放在同一目录。以 Linux x86-64 为例，在下载目录执行以下命令。

```sh
mv cos-upload-linux-amd64 cos-upload
chmod +x cos-upload
cp -n config.example.json config.json
chmod 600 config.json
```

编辑 `config.json`，将示例值替换为实际的桶地址和凭证。

```json
{
  "endpoint": "https://examplebucket-1250000000.cos.ap-shanghai.myqcloud.com",
  "secretId": "YOUR_SECRET_ID",
  "secretKey": "YOUR_SECRET_KEY",
  "token": ""
}
```

使用临时凭证时填写 `token`，长期凭证可留空。程序每次上传时读取**可执行文件所在目录**的 `config.json`，从其他目录启动也一样。更换配置无需重新编译。`config.json` 已被 Git 忽略，请勿分享或上传到 Release。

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
├── config.go        # 读取并校验配置
├── config_test.go   # 配置测试
├── config.example.json  # 空白配置模板
├── main_test.go     # 上传和进度测试
├── go.mod           # Go 版本和依赖
├── go.sum           # 依赖校验信息
└── README.md        # 项目说明
```

## 多环境构建命令

使用 Go 1.24 或更高版本，在项目根目录的 Bash 或 Zsh 中按目标平台选择一条命令。构建时无需配置 COS 凭证。运行前将填好的 `config.json` 放到生成的程序旁边。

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

## 自动发布

将包含 `.github/workflows/release.yml` 的提交推送到 GitHub 后，在要发布的提交上创建并推送 `v主版本.次版本.修订号` 格式的标签。

```sh
git tag -a v1.0.0 -m "Release v1.0.0"
git push origin v1.0.0
```

GitHub Actions 会运行测试，交叉编译上述六个平台的程序，生成 `SHA256SUMS`，并将程序、空白配置模板和校验文件一起发布到 GitHub Release。普通分支推送不会触发发布。工作流使用内置的 `GITHUB_TOKEN`，无需配置 COS 密钥。
