package extractor

import (
	"archive/tar"
	"archive/zip"
	"compress/bzip2"
	"compress/gzip"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// Result 提取结果
type Result struct {
	FilePath string
	Size     int64
}

// Client 提取器
type Client struct {
	OutputDir string
}

// NewClient 创建提取器
func NewClient(outputDir string) *Client {
	return &Client{
		OutputDir: outputDir,
	}
}

// Extract 根据提取类型提取文件
// extractType: targz, tarbz, tarxz, zip, zipfile, gz, bin
// localFile: 本地下载文件路径
// archivePath: 压缩包中文件的路径（支持正则提取）
// outputName: 输出文件名
func (c *Client) Extract(extractType string, localFile string, archivePath string, outputName string) (*Result, error) {
	switch extractType {
	case "targz":
		return c.extractTarGz(localFile, archivePath, outputName)
	case "tarbz":
		return c.extractTarBz2(localFile, archivePath, outputName)
	case "tarxz":
		return c.extractTarXz(localFile, archivePath, outputName)
	case "zip":
		return c.extractZip(localFile, archivePath, outputName)
	case "zipfile":
		return c.extractZipFile(localFile, archivePath, outputName)
	case "gz":
		return c.extractGz(localFile, outputName)
	case "bin":
		return c.extractBin(localFile, outputName)
	default:
		return nil, fmt.Errorf("不支持的提取类型: %s", extractType)
	}
}

// ResolveBinName 根据压缩包文件名解析实际路径
// 如果 archivePath 是 sed 风格的正则表达式（s|...|...|p），则应用该正则
func ResolveBinName(archivePath string, archiveFileName string) string {
	if strings.HasPrefix(archivePath, "s|") && strings.HasSuffix(archivePath, "|p") {
		inner := archivePath[2 : len(archivePath)-2]
		parts := strings.SplitN(inner, "|", 2)
		if len(parts) == 2 {
			pattern := parts[0]
			replacement := parts[1]
			return strings.ReplaceAll(archiveFileName, pattern, replacement)
		}
	}
	return archivePath
}

func (c *Client) openFile(path string) (io.ReadCloser, error) {
	return os.Open(path)
}

func (c *Client) outputPath(name string) string {
	return filepath.Join(c.OutputDir, name)
}

// extractTarGz 从 tar.gz 中提取
func (c *Client) extractTarGz(localFile string, archivePath string, outputName string) (*Result, error) {
	f, err := os.Open(localFile)
	if err != nil {
		return nil, fmt.Errorf("打开文件失败: %w", err)
	}
	defer f.Close()

	gzReader, err := gzip.NewReader(f)
	if err != nil {
		return nil, fmt.Errorf("创建 gzip reader 失败: %w", err)
	}
	defer gzReader.Close()

	return c.extractFromTar(tar.NewReader(gzReader), archivePath, outputName)
}

// extractTarBz2 从 tar.bz2 中提取
func (c *Client) extractTarBz2(localFile string, archivePath string, outputName string) (*Result, error) {
	f, err := os.Open(localFile)
	if err != nil {
		return nil, fmt.Errorf("打开文件失败: %w", err)
	}
	defer f.Close()

	bzReader := bzip2.NewReader(f)
	return c.extractFromTar(tar.NewReader(bzReader), archivePath, outputName)
}

// extractTarXz 从 tar.xz 中提取（调用系统 xz 命令）
func (c *Client) extractTarXz(localFile string, archivePath string, outputName string) (*Result, error) {
	xzCmd := exec.Command("xz", "-dc", localFile)
	xzStdout, err := xzCmd.StdoutPipe()
	if err != nil {
		return nil, fmt.Errorf("创建 xz pipe 失败: %w", err)
	}

	if err := xzCmd.Start(); err != nil {
		return nil, fmt.Errorf("启动 xz 失败: %w", err)
	}
	defer xzCmd.Wait()

	return c.extractFromTar(tar.NewReader(xzStdout), archivePath, outputName)
}

func (c *Client) extractFromTar(tarReader *tar.Reader, targetName string, outputName string) (*Result, error) {
	for {
		header, err := tarReader.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("读取 tar 头失败: %w", err)
		}

		headerName := strings.TrimPrefix(header.Name, "./")
		if headerName == "" {
			continue
		}

		// 匹配目标文件（支持简单路径匹配）
		if !c.matchTarEntry(headerName, targetName) {
			continue
		}

		if header.Typeflag != tar.TypeReg && header.Typeflag != tar.TypeRegA {
			continue
		}

		return c.writeOutput(tarReader, outputName)
	}

	return nil, fmt.Errorf("在压缩包中未找到文件: %s", targetName)
}

func (c *Client) matchTarEntry(entryName string, targetName string) bool {
	entryName = strings.TrimPrefix(entryName, "./")
	targetName = strings.TrimPrefix(targetName, "./")

	if entryName == targetName {
		return true
	}

	if strings.HasSuffix(entryName, targetName) {
		return true
	}

	if strings.HasSuffix(entryName, "/"+targetName) {
		return true
	}

	return false
}

// extractGz 直接从 gz 流中读取
func (c *Client) extractGz(localFile string, outputName string) (*Result, error) {
	f, err := os.Open(localFile)
	if err != nil {
		return nil, fmt.Errorf("打开文件失败: %w", err)
	}
	defer f.Close()

	gzReader, err := gzip.NewReader(f)
	if err != nil {
		return nil, fmt.Errorf("创建 gzip reader 失败: %w", err)
	}
	defer gzReader.Close()

	return c.writeOutput(gzReader, outputName)
}

// extractZip 从 zip 中提取（流式，取第一个文件）
func (c *Client) extractZip(localFile string, archivePath string, outputName string) (*Result, error) {
	f, err := os.Open(localFile)
	if err != nil {
		return nil, fmt.Errorf("打开文件失败: %w", err)
	}
	defer f.Close()

	fi, err := f.Stat()
	if err != nil {
		return nil, fmt.Errorf("获取文件信息失败: %w", err)
	}

	zipReader, err := zip.NewReader(f, fi.Size())
	if err != nil {
		return nil, fmt.Errorf("读取 zip 失败: %w", err)
	}

	for _, file := range zipReader.File {
		name := strings.TrimPrefix(file.Name, "./")
		if !c.matchTarEntry(name, archivePath) {
			continue
		}

		rc, err := file.Open()
		if err != nil {
			return nil, fmt.Errorf("打开 zip 文件失败: %w", err)
		}
		defer rc.Close()

		return c.writeOutput(rc, outputName)
	}

	return nil, fmt.Errorf("在 zip 中未找到文件: %s", archivePath)
}

// extractZipFile 下载 zip 到临时文件，然后解压
func (c *Client) extractZipFile(localFile string, archivePath string, outputName string) (*Result, error) {
	return c.extractZip(localFile, archivePath, outputName)
}

// extractBin 直接复制二进制文件
func (c *Client) extractBin(localFile string, outputName string) (*Result, error) {
	f, err := os.Open(localFile)
	if err != nil {
		return nil, fmt.Errorf("打开文件失败: %w", err)
	}
	defer f.Close()

	return c.writeOutput(f, outputName)
}

func (c *Client) writeOutput(reader io.Reader, outputName string) (*Result, error) {
	if err := os.MkdirAll(c.OutputDir, 0755); err != nil {
		return nil, fmt.Errorf("创建输出目录失败: %w", err)
	}

	outPath := c.outputPath(outputName)
	outFile, err := os.Create(outPath)
	if err != nil {
		return nil, fmt.Errorf("创建输出文件失败: %w", err)
	}
	defer outFile.Close()

	n, err := io.Copy(outFile, reader)
	if err != nil {
		return nil, fmt.Errorf("写入输出文件失败: %w", err)
	}

	return &Result{
		FilePath: outPath,
		Size:     n,
	}, nil
}
