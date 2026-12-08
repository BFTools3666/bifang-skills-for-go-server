package main

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"debug/buildinfo"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"strings"
)

type publicFile struct {
	Path   string `json:"path"`
	Size   int64  `json:"size"`
	SHA256 string `json:"sha256"`
}

func checkPublicBytes(reader io.Reader, file publicFile) ([]byte, error) {
	data, err := io.ReadAll(io.LimitReader(reader, file.Size+1))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) != file.Size || fmt.Sprintf("%x", sha256.Sum256(data)) != file.SHA256 {
		return nil, fmt.Errorf("公开验证材料与构建预览不匹配: %s", file.Path)
	}
	return data, nil
}

func publicEntry(name string) bool {
	clean := path.Clean(strings.ReplaceAll(name, "\\", "/"))
	first, _, _ := strings.Cut(strings.TrimPrefix(clean, "/"), "/")
	return strings.EqualFold(first, "update-verification")
}

func bundle(archive, output, root string, public []publicFile) (err error) {
	files, err := zip.OpenReader(archive)
	if err != nil {
		return err
	}
	defer files.Close()
	file, err := os.OpenFile(output, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return err
	}
	defer func() {
		if closeErr := file.Close(); err == nil {
			err = closeErr
		}
	}()
	writer := zip.NewWriter(file)
	for _, entry := range files.File {
		if publicEntry(entry.Name) {
			return fmt.Errorf("原始 ZIP 已占用公开验证材料目录: %s", entry.Name)
		}
		if err := writer.Copy(entry); err != nil {
			return err
		}
	}
	for _, expected := range public {
		source, err := os.Open(filepath.Join(root, filepath.FromSlash(expected.Path)))
		if err != nil {
			return err
		}
		data, readErr := checkPublicBytes(source, expected)
		closeErr := source.Close()
		if readErr != nil {
			return readErr
		}
		if closeErr != nil {
			return closeErr
		}
		header := &zip.FileHeader{Name: expected.Path, Method: zip.Deflate}
		header.SetMode(0644)
		entry, err := writer.CreateHeader(header)
		if err != nil {
			return err
		}
		if _, err := entry.Write(data); err != nil {
			return err
		}
	}
	return writer.Close()
}

func verify(archive, expectedConfig, target, binary string, public []publicFile) error {
	files, err := zip.OpenReader(archive)
	if err != nil {
		return err
	}
	defer files.Close()
	entries := make(map[string]*zip.File, 2)
	declared := make(map[string]publicFile, len(public))
	for _, file := range public {
		declared[file.Path] = file
	}
	for _, entry := range files.File {
		isPublic := len(public) > 0 && publicEntry(entry.Name)
		if entry.Name != "config.yaml" && entry.Name != binary && !isPublic {
			continue
		}
		if entries[entry.Name] != nil || !entry.Mode().IsRegular() || entry.UncompressedSize64 == 0 {
			return fmt.Errorf("ZIP 中的 %s 应为唯一且非空的普通文件", entry.Name)
		}
		entries[entry.Name] = entry
		if isPublic {
			file, ok := declared[entry.Name]
			if !ok {
				return fmt.Errorf("ZIP 含未声明的公开验证材料: %s", entry.Name)
			}
			reader, err := entry.Open()
			if err != nil {
				return err
			}
			_, readErr := checkPublicBytes(reader, file)
			reader.Close()
			if readErr != nil {
				return readErr
			}
			delete(declared, entry.Name)
		}
	}
	if len(declared) != 0 {
		return fmt.Errorf("ZIP 缺少已声明的公开验证材料")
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
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) != 5 && len(args) != 6 {
		return fmt.Errorf("需要 ZIP 操作与公开验证材料清单")
	}
	data, err := os.ReadFile(args[len(args)-1])
	if err != nil {
		return err
	}
	var public []publicFile
	if err := json.Unmarshal(data, &public); err != nil {
		return err
	}
	switch {
	case args[0] == "bundle" && len(args) == 5:
		return bundle(args[1], args[2], args[3], public)
	case args[0] == "verify" && len(args) == 6:
		return verify(args[1], args[2], args[3], args[4], public)
	default:
		return fmt.Errorf("无效的 ZIP 操作")
	}
}
