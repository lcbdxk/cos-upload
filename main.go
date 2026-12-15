package main

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"

	cos "github.com/tencentyun/cos-go-sdk-v5"
)

func upload(args []string) error {
	if len(args) != 2 {
		return fmt.Errorf("用法: cos-upload <本地文件> <桶内目录，根目录用 />")
	}
	file, dir := args[0], args[1]
	info, err := os.Stat(file)
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() {
		return fmt.Errorf("请选择普通文件")
	}
	if strings.TrimSpace(dir) == "" || strings.Contains(dir, "://") || strings.Contains(dir, `\`) {
		return fmt.Errorf("请输入 COS 桶内目录，例如 reports/2026/")
	}
	for _, part := range strings.Split(dir, "/") {
		if part == ".." || part == "." {
			return fmt.Errorf("目录不能包含 . 或 .. 路径段")
		}
	}
	key := path.Join(strings.Trim(dir, "/"), filepath.Base(file))
	executable, err := os.Executable()
	if err != nil {
		return err
	}
	cfg, err := loadConfig(filepath.Join(filepath.Dir(executable), "config.json"))
	if err != nil {
		return err
	}
	client := cos.NewClient(&cos.BaseURL{BucketURL: cfg.bucketURL}, &http.Client{
		Timeout: 30 * time.Minute,
		Transport: &cos.AuthorizationTransport{
			SecretID: cfg.SecretID, SecretKey: cfg.SecretKey, SessionToken: cfg.Token,
		},
	})
	return put(client, file, key, os.Stderr)
}

func put(client *cos.Client, file, key string, out io.Writer) error {
	headers := http.Header{}
	headers.Set("x-cos-forbid-overwrite", "true")
	p := &progress{out: out}
	opts := &cos.ObjectPutOptions{ObjectPutHeaderOptions: &cos.ObjectPutHeaderOptions{Listener: p, XOptionHeader: &headers}}
	_, err := client.Object.PutFromFile(context.Background(), key, file, opts)
	p.finish(err == nil)
	if err != nil {
		return fmt.Errorf("上传 %s 失败: %w", key, err)
	}
	fmt.Println("上传成功", key)
	return nil
}

func main() {
	if err := upload(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
