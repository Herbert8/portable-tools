package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/Herbert8/common-tools-extractor/internal/checksum"
	"github.com/Herbert8/common-tools-extractor/internal/config"
	"github.com/Herbert8/common-tools-extractor/internal/downloader"
	"github.com/Herbert8/common-tools-extractor/internal/extractor"
	"github.com/Herbert8/common-tools-extractor/internal/github"
	"github.com/Herbert8/common-tools-extractor/internal/rpm"
)

func main() {
	outputPath := flag.String("o", "", "工具输出目录")
	configPath := flag.String("c", "", "配置文件路径 (TOML)")
	useAria2 := flag.Bool("aria2", false, "使用 aria2c 下载")
	flag.Parse()

	if *configPath == "" {
		fmt.Fprintf(os.Stderr, "用法: extractor -c <配置文件路径> [-o <输出目录>]\n")
		flag.PrintDefaults()
		os.Exit(1)
	}

	cfg, err := config.Load(*configPath)
	if err != nil {
		log.Fatalf("加载配置文件失败: %v", err)
	}

	if *outputPath == "" {
		*outputPath = cfg.Settings.OutputPath
	}
	if *outputPath == "" {
		log.Fatal("请通过 -o 参数或在配置文件中指定输出目录")
	}

	// 确保输出目录存在
	if err := os.MkdirAll(*outputPath, 0755); err != nil {
		log.Fatalf("创建输出目录失败: %v", err)
	}

	// 检查 aria2c
	if *useAria2 {
		*useAria2 = commandExists("aria2c")
		if !*useAria2 {
			log.Println("警告: aria2c 不可用，将使用 HTTP 下载")
		}
	}

	// 初始化各模块
	token := cfg.Settings.GetGitHubToken()
	ghClient := github.NewClient(token)
	dlClient := &downloader.Client{
		GitHubToken: token,
		UseAria2c:  *useAria2,
	}
	extractorClient := extractor.NewClient(*outputPath)

	total := len(cfg.Tools)
	success := 0
	fail := 0

	for i, tool := range cfg.Tools {
		log.Printf("[%d/%d] 处理工具: %s", i+1, total, tool.Name)

		fmt.Printf("[%d/%d] %s ... ", i+1, total, tool.Name)

		binPath := filepath.Join(*outputPath, tool.Bin)
		if checksum.Verify(binPath) {
			log.Println("(已是最新，跳过)")
			fmt.Println("OK (已是最新)")
			success++
			continue
		}

		// 解析下载地址
		downloadURL := tool.URL
		if !tool.HasURL() && tool.IsGitHub() && tool.HasFilter() {
			ownerRepo := github.OwnerRepo(tool.Homepage)
			if ownerRepo != "" {
				log.Printf("  查询 GitHub API: %s", ownerRepo)
				release, apiErr := ghClient.GetLatestRelease(ownerRepo)
				if apiErr != nil {
					fmt.Printf("FAIL (GitHub API: %v)\n", apiErr)
					fail++
					continue
				}
				filteredURL, filterErr := github.FilterAsset(release, tool.Filter)
				if filterErr != nil {
					fmt.Printf("FAIL (过滤资源: %v)\n", filterErr)
					fail++
					continue
				}
				downloadURL = filteredURL
				log.Printf("  下载地址: %s", downloadURL)
			}
		}

		if downloadURL == "" {
			fmt.Println("FAIL (无有效下载地址)")
			fail++
			continue
		}

		// 创建临时目录存放下载文件
		tmpDownloadDir, err := os.MkdirTemp("", "extractor-dl-*")
		if err != nil {
			fmt.Printf("FAIL (创建临时目录: %v)\n", err)
			fail++
			continue
		}
		dlClient.OutputDir = tmpDownloadDir

		// 下载
		localFile, err := dlClient.Download(downloadURL, tool.Name)
		if err != nil {
			os.RemoveAll(tmpDownloadDir)
			fmt.Printf("FAIL (下载: %v)\n", err)
			fail++
			continue
		}

		// 处理 RPM 特殊逻辑
		if tool.Extractor == "rpm" {
			files, rpmErr := rpm.ExtractFromRPM(localFile, *outputPath)
			os.RemoveAll(tmpDownloadDir)
			if rpmErr != nil {
				fmt.Printf("FAIL (RPM 提取: %v)\n", rpmErr)
				fail++
				continue
			}
			for _, f := range files {
				checksum.Generate(f)
				log.Printf("  提取: %s", f)
			}
			fmt.Println("OK")
			success++
			continue
		}

		// 解析压缩包内文件名
		archiveName := filepath.Base(downloadURL)
		binInArchive := extractor.ResolveBinName(tool.BinInArchive, archiveName)

		// 提取
		result, extractErr := extractorClient.Extract(tool.Extractor, localFile, binInArchive, tool.Bin)
		os.RemoveAll(tmpDownloadDir)

		if extractErr != nil {
			fmt.Printf("FAIL (提取: %v)\n", extractErr)
			fail++
			continue
		}

		if err := checksum.Generate(result.FilePath); err != nil {
			log.Printf("  生成校验文件失败: %v", err)
		}

		fmt.Println("OK")
		success++
	}

	fmt.Println()
	fmt.Println(strings.Repeat("=", 60))
	fmt.Printf("处理完成: 成功 %d 个, 失败 %d 个, 总计 %d 个\n", success, fail, total)
}

func commandExists(name string) bool {
	_, err := exec.LookPath(name)
	return err == nil
}
