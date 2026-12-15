package main

import (
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"strings"
)

type config struct {
	Endpoint  string `json:"endpoint"`
	SecretID  string `json:"secretId"`
	SecretKey string `json:"secretKey"`
	Token     string `json:"token"`
	bucketURL *url.URL
}

func loadConfig(file string) (*config, error) {
	data, err := os.ReadFile(file)
	if err != nil {
		return nil, err
	}
	var cfg config
	if json.Unmarshal(data, &cfg) != nil {
		return nil, fmt.Errorf("%s 格式错误，请检查 JSON", file)
	}
	cfg.bucketURL, err = url.Parse(cfg.Endpoint)
	if err != nil || cfg.bucketURL.Scheme != "https" || cfg.bucketURL.Hostname() == "" || cfg.bucketURL.User != nil {
		return nil, fmt.Errorf("%s 的 endpoint 必须是 HTTPS 桶地址", file)
	}
	if strings.TrimSpace(cfg.SecretID) == "" || strings.TrimSpace(cfg.SecretKey) == "" {
		return nil, fmt.Errorf("%s 的 secretId 和 secretKey 不能为空", file)
	}
	return &cfg, nil
}
