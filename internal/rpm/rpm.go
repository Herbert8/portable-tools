package rpm

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
)

// ExtractFromRPM 从 RPM 包中提取文件
// rpmFile: RPM 包文件路径
// outputDir: 输出目录
func ExtractFromRPM(rpmFile string, outputDir string) ([]string, error) {
	// 创建临时工作目录
	tmpDir, err := os.MkdirTemp("", "rpm-extract-*")
	if err != nil {
		return nil, fmt.Errorf("创建临时目录失败: %w", err)
	}
	defer os.RemoveAll(tmpDir)

	// 第一步：rpm2cpio | cpio -div
	if err := extractFiles(rpmFile, tmpDir); err != nil {
		return nil, err
	}

	// 第二步：复制 usr/bin 下的文件到输出目录
	var extracted []string
	usrBin := filepath.Join(tmpDir, "usr", "bin")
	entries, err := os.ReadDir(usrBin)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, fmt.Errorf("RPM 包中未找到 usr/bin 目录")
		}
		return nil, fmt.Errorf("读取 usr/bin 失败: %w", err)
	}

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		src := filepath.Join(usrBin, entry.Name())
		dst := filepath.Join(outputDir, entry.Name())

		srcFile, err := os.Open(src)
		if err != nil {
			continue
		}

		dstFile, err := os.Create(dst)
		if err != nil {
			srcFile.Close()
			continue
		}

		io.Copy(dstFile, srcFile)
		srcFile.Close()
		dstFile.Close()

		extracted = append(extracted, dst)
	}

	return extracted, nil
}

func extractFiles(rpmFile string, outputDir string) error {
	rpm2cpioCmd := exec.Command("rpm2cpio", rpmFile)
	cpioCmd := exec.Command("cpio", "-div")

	// 连接两个命令的管道
	pipe, err := rpm2cpioCmd.StdoutPipe()
	if err != nil {
		return fmt.Errorf("创建管道失败: %w", err)
	}
	cpioCmd.Stdin = pipe

	cpioCmd.Stdout = os.Stderr
	cpioCmd.Stderr = os.Stderr

	cpioCmd.Dir = outputDir

	if err := cpioCmd.Start(); err != nil {
		return fmt.Errorf("启动 cpio 失败: %w", err)
	}

	if err := rpm2cpioCmd.Run(); err != nil {
		return fmt.Errorf("运行 rpm2cpio 失败: %w", err)
	}

	if err := cpioCmd.Wait(); err != nil {
		return fmt.Errorf("运行 cpio 失败: %w", err)
	}

	return nil
}
