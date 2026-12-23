package config

import (
	"os"
	"strings"

	"github.com/BurntSushi/toml"
)

// Config 配置文件结构
type Config struct {
	Settings Settings `toml:"settings"`
	Tools    []Tool   `toml:"tools"`
}

// Settings 全局设置
type Settings struct {
	OutputPath     string `toml:"output_path"`
	GitHubToken    string `toml:"github_token"`
	GitHubTokenEnv string `toml:"github_token_env"`
}

// Tool 单个工具配置
type Tool struct {
	Name          string `toml:"name"`
	Homepage      string `toml:"homepage"`
	Filter        string `toml:"filter"`
	URL           string `toml:"url"`
	Extractor     string `toml:"extractor"`
	BinInArchive  string `toml:"bin_in_archive"`
	Bin           string `toml:"bin"`
}

// IsGitHub 判断工具来源是否为 GitHub
func (t *Tool) IsGitHub() bool {
	return strings.Contains(t.Homepage, "github.com")
}

// HasFilter 判断是否有过滤条件
func (t *Tool) HasFilter() bool {
	return t.Filter != ""
}

// HasURL 判断是否已有指定 URL
func (t *Tool) HasURL() bool {
	return t.URL != ""
}

// Load 从 TOML 文件加载配置
func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	cfg := &Config{}
	if err := toml.Unmarshal(data, cfg); err != nil {
		return nil, err
	}

	return cfg, nil
}

// GetGitHubToken 获取 GitHub Token，优先从配置文件读取，其次从环境变量读取
func (s *Settings) GetGitHubToken() string {
	if s.GitHubToken != "" {
		return s.GitHubToken
	}
	if s.GitHubTokenEnv != "" {
		return os.Getenv(s.GitHubTokenEnv)
	}
	return os.Getenv("GITHUB_TOKEN")
}
