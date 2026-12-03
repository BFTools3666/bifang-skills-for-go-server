package main

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"debug/buildinfo"
	"fmt"
	"io"
	"os"
	"strings"
)

func verify(archive, expectedConfig, target, binary string) error {
	files, err := zip.OpenReader(archive)
	if err != nil {
		return err
	}
	defer files.Close()
	entries := make(map[string]*zip.File, 2)
	for _, entry := range files.File {
		if entry.Name != "config.yaml" && entry.Name != binary {
			continue
		}
		if entries[entry.Name] != nil || !entry.Mode().IsRegular() || entry.UncompressedSize64 == 0 {
			return fmt.Errorf("ZIP 中的 %s 应为唯一且非空的普通文件", entry.Name)
		}
		entries[entry.Name] = entry
	}
	if entries["config.yaml"] == nil || entries[binary] == nil {
		return fmt.Errorf("ZIP 根目录需要 %s 和 config.yaml", binary)
	}
	if !strings.HasSuffix(binary, ".exe") && entries[binary].Mode().Perm()&0111 == 0 {
		return fmt.Errorf("ZIP 中的 %s 缺少可执行权限", binary)
	}
	config, err := entries["config.yaml"].Open()
	if err != nil {
		return err
	}
	defer config.Close()
	const maxConfig = 16 << 20
	content, err := io.ReadAll(io.LimitReader(config, maxConfig+1))
	if err != nil {
		return err
	}
	if len(content) > maxConfig {
		return fmt.Errorf("ZIP 中的 config.yaml 超出 16 MiB")
	}
	if expectedConfig != "" {
		expected, err := os.ReadFile(expectedConfig)
		if err != nil {
			return err
		}
		if !bytes.Equal(content, expected) {
			return fmt.Errorf("ZIP 中的 config.yaml 与所选阶段的合并配置不一致")
		}
	}
	executable, err := entries[binary].Open()
	if err != nil {
		return err
	}
	defer executable.Close()
	// Read the complete entry so archive/zip also checks its CRC before inspecting build metadata.
	temporary, err := os.CreateTemp(".", ".server-inspect-*")
	if err != nil {
		return err
	}
	defer os.Remove(temporary.Name())
	_, readErr := io.Copy(temporary, executable)
	closeErr := temporary.Close()
	if readErr != nil {
		return readErr
	}
	if closeErr != nil {
		return closeErr
	}
	info, err := buildinfo.ReadFile(temporary.Name())
	if err != nil {
		return fmt.Errorf("ZIP 中的 %s 缺少有效的 Go 构建信息: %w", binary, err)
	}
	settings := map[string]string{}
	for _, setting := range info.Settings {
		settings[setting.Key] = setting.Value
	}
	if actual := settings["GOOS"] + "/" + settings["GOARCH"]; actual != target {
		return fmt.Errorf("ZIP 中的 Go 二进制目标为 %s，预期 %s", actual, target)
	}
	fmt.Printf("%x\n", sha256.Sum256(content))
	return nil
}

func main() {
	if len(os.Args) != 5 {
		fmt.Fprintln(os.Stderr, "需要 ZIP、合并配置、目标和二进制文件名")
		os.Exit(2)
	}
	if err := verify(os.Args[1], os.Args[2], os.Args[3], os.Args[4]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
