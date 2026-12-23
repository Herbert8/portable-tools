package github

import (
	"encoding/json"
	"fmt"
	"net/http"
	"regexp"
	"strings"
)

// Client GitHub API 客户端
type Client struct {
	HTTPClient  *http.Client
	AccessToken string
}

// ReleaseAsset GitHub Release 中的单个资源
type ReleaseAsset struct {
	Name               string `json:"name"`
	BrowserDownloadURL string `json:"browser_download_url"`
}

// Release GitHub 最新 Release 信息
type Release struct {
	Assets []ReleaseAsset `json:"assets"`
}

// NewClient 创建 GitHub API 客户端
func NewClient(token string) *Client {
	return &Client{
		HTTPClient:  &http.Client{},
		AccessToken: token,
	}
}

// OwnerRepo 从 GitHub 首页 URL 中提取 owner/repo
func OwnerRepo(homepageURL string) string {
	re := regexp.MustCompile(`github\.com/([^/]+/[^/]+)`)
	matches := re.FindStringSubmatch(homepageURL)
	if len(matches) >= 2 {
		return strings.TrimRight(matches[1], "/")
	}
	return ""
}

// GetLatestRelease 获取指定仓库的最新 Release
func (c *Client) GetLatestRelease(ownerRepo string) (*Release, error) {
	apiURL := fmt.Sprintf("https://api.github.com/repos/%s/releases/latest", ownerRepo)

	req, err := http.NewRequest("GET", apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("创建请求失败: %w", err)
	}

	if c.AccessToken != "" {
		req.Header.Set("Authorization", "token "+c.AccessToken)
	}

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("API 请求失败: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API 返回状态码 %d", resp.StatusCode)
	}

	release := &Release{}
	if err := json.NewDecoder(resp.Body).Decode(release); err != nil {
		return nil, fmt.Errorf("解析 API 响应失败: %w", err)
	}

	return release, nil
}

// FilterAsset 根据正则表达式过滤资源，返回匹配的下载地址
func FilterAsset(release *Release, pattern string) (string, error) {
	if pattern == "" {
		if len(release.Assets) > 0 {
			return release.Assets[0].BrowserDownloadURL, nil
		}
		return "", fmt.Errorf("Release 中没有资源")
	}

	re, err := regexp.Compile(pattern)
	if err != nil {
		return "", fmt.Errorf("正则表达式无效: %w", err)
	}

	for _, asset := range release.Assets {
		if re.MatchString(asset.Name) || re.MatchString(asset.BrowserDownloadURL) {
			return asset.BrowserDownloadURL, nil
		}
	}

	return "", fmt.Errorf("没有匹配过滤条件的资源: %s", pattern)
}
