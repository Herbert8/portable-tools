package checksum

import (
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

// Generate 为文件生成 SHA256 校验文件
func Generate(filePath string) error {
	f, err := os.Open(filePath)
	if err != nil {
		return fmt.Errorf("打开文件失败: %w", err)
	}
	defer f.Close()

	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return fmt.Errorf("计算哈希失败: %w", err)
	}

	sumFile := filePath + ".sum"
	checksum := fmt.Sprintf("%x *%s\n", h.Sum(nil), filepath.Base(filePath))

	if err := os.WriteFile(sumFile, []byte(checksum), 0644); err != nil {
		return fmt.Errorf("写入校验文件失败: %w", err)
	}

	return nil
}

// Verify 验证文件的 SHA256 校验值
func Verify(filePath string) bool {
	sumFile := filePath + ".sum"
	data, err := os.ReadFile(sumFile)
	if err != nil {
		return false
	}

	// 解析 "CHECKSUM *FILENAME" 格式
	var expectedSum string
	var expectedFile string
	fmt.Sscanf(string(data), "%x *%s", &expectedSum, &expectedFile)

	if filepath.Base(filePath) != expectedFile {
		return false
	}

	f, err := os.Open(filePath)
	if err != nil {
		return false
	}
	defer f.Close()

	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return false
	}

	actualSum := fmt.Sprintf("%x", h.Sum(nil))
	return actualSum == expectedSum
}
