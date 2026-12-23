package downloader

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// Client 下载客户端
type Client struct {
	HTTPClient *http.Client
	GitHubToken string
	UseAria2c  bool
	// OutputDir 临时下载目录
	OutputDir string
}

// NewClient 创建下载客户端
func NewClient(gitHubToken string) *Client {
	return &Client{
		HTTPClient:  &http.Client{},
		GitHubToken: gitHubToken,
	}
}

// Download 下载文件到临时目录，返回本地文件路径
func (c *Client) Download(url string, name string) (string, error) {
	if strings.HasPrefix(url, "/") {
		return url, nil
	}

	// 如果启用 aria2c，使用 aria2c 下载
	if c.UseAria2c {
		return c.downloadWithAria2(url, name)
	}

	return c.downloadWithHTTP(url, name)
}

// Fetch 获取 URL 内容（用于流式处理的 gz 格式）
func (c *Client) Fetch(url string) (io.ReadCloser, error) {
	if strings.HasPrefix(url, "/") {
		return os.Open(url)
	}

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("创建请求失败: %w", err)
	}

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("下载失败: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		resp.Body.Close()
		return nil, fmt.Errorf("下载返回状态码 %d", resp.StatusCode)
	}

	return resp.Body, nil
}

func (c *Client) downloadWithHTTP(url string, name string) (string, error) {
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return "", fmt.Errorf("创建请求失败: %w", err)
	}

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("下载失败: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("下载返回状态码 %d", resp.StatusCode)
	}

	// 确保输出目录存在
	if err := os.MkdirAll(c.OutputDir, 0755); err != nil {
		return "", fmt.Errorf("创建临时目录失败: %w", err)
	}

	// 写入临时文件
	tmpFile, err := os.CreateTemp(c.OutputDir, name+"-*")
	if err != nil {
		return "", fmt.Errorf("创建临时文件失败: %w", err)
	}
	defer tmpFile.Close()

	if _, err := io.Copy(tmpFile, resp.Body); err != nil {
		return "", fmt.Errorf("写入文件失败: %w", err)
	}

	return tmpFile.Name(), nil
}

func (c *Client) downloadWithAria2(url string, name string) (string, error) {
	if err := os.MkdirAll(c.OutputDir, 0755); err != nil {
		return "", fmt.Errorf("创建下载目录失败: %w", err)
	}

	cmd := exec.Command("aria2c",
		"--console-log-level=error",
		"-c", "true",
		"-d", c.OutputDir,
		url,
	)
	cmd.Stdout = os.Stderr
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("aria2c 下载失败: %w", err)
	}

	// aria2c 会使用 URL 中的文件名保存
	localPath := filepath.Join(c.OutputDir, filepath.Base(url))
	if _, err := os.Stat(localPath); err != nil {
		return "", fmt.Errorf("下载的文件不存在: %s", localPath)
	}

	return localPath, nil
}
