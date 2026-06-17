package assets

import (
	"archive/zip"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"
)

const (
	exportDirPerm  = 0o755
	exportFilePerm = 0o644
	defaultZipName = "export.zip"
)

type exportSource struct {
	cleanPath string
	baseName  string
	isDir     bool
}

// ExportZipOptions 定义导出 zip 时的附加选项。
type ExportZipOptions struct {
	IgnoreRootDir bool
	ZipName       string
}

// Export 将 embed 中的文件或目录导出到系统目标目录，支持普通导出和 zip 导出。
func Export(srcPaths []string, targetDir string, zipOptions *ExportZipOptions) error {
	sources, err := resolveExportSources(FS, srcPaths)
	if err != nil {
		return err
	}
	if strings.TrimSpace(targetDir) == "" {
		return fmt.Errorf("目标目录不能为空")
	}
	if err := os.MkdirAll(targetDir, exportDirPerm); err != nil {
		return fmt.Errorf("创建目标目录失败: %w", err)
	}

	if zipOptions == nil {
		return exportToDirectory(FS, sources, targetDir)
	}
	return exportToZip(FS, sources, targetDir, zipOptions)
}

func resolveExportSources(fsys fs.FS, srcPaths []string) ([]exportSource, error) {
	if len(srcPaths) == 0 {
		return nil, fmt.Errorf("源路径不能为空")
	}

	sources := make([]exportSource, 0, len(srcPaths))
	for _, srcPath := range srcPaths {
		cleanPath, err := normalizeEmbeddedPath(srcPath)
		if err != nil {
			return nil, err
		}

		info, err := fs.Stat(fsys, cleanPath)
		if err != nil {
			return nil, fmt.Errorf("读取 embed 路径失败: %w", err)
		}

		sources = append(sources, exportSource{
			cleanPath: cleanPath,
			baseName:  path.Base(cleanPath),
			isDir:     info.IsDir(),
		})
	}
	return sources, nil
}

func exportToDirectory(fsys fs.FS, sources []exportSource, targetDir string) error {
	for _, source := range sources {
		targetPath := filepath.Join(targetDir, source.baseName)
		if source.isDir {
			if err := exportDirectoryToDisk(fsys, source.cleanPath, targetPath); err != nil {
				return err
			}
			continue
		}
		if err := exportFileToDisk(fsys, source.cleanPath, targetPath); err != nil {
			return err
		}
	}
	return nil
}

func exportToZip(fsys fs.FS, sources []exportSource, targetDir string, zipOptions *ExportZipOptions) (err error) {
	zipName := resolveZipName(sources, zipOptions)
	zipPath := filepath.Join(targetDir, zipName)

	zipFile, err := os.Create(zipPath)
	if err != nil {
		return fmt.Errorf("创建 zip 文件失败: %w", err)
	}
	defer func() {
		closeErr := zipFile.Close()
		if err == nil && closeErr != nil {
			err = fmt.Errorf("关闭 zip 文件失败: %w", closeErr)
		}
	}()

	zipWriter := zip.NewWriter(zipFile)
	defer func() {
		closeErr := zipWriter.Close()
		if err == nil && closeErr != nil {
			err = fmt.Errorf("关闭 zip 写入器失败: %w", closeErr)
		}
	}()

	ignoreRootDir := len(sources) == 1 && sources[0].isDir && zipOptions.IgnoreRootDir
	for _, source := range sources {
		if source.isDir {
			zipRoot := source.baseName
			if ignoreRootDir {
				zipRoot = ""
			}
			if err := addDirectoryToZip(fsys, zipWriter, source.cleanPath, zipRoot); err != nil {
				return err
			}
			continue
		}
		if err := addFileToZip(fsys, zipWriter, source.cleanPath, source.baseName); err != nil {
			return err
		}
	}
	return nil
}

func exportFileToDisk(fsys fs.FS, srcPath, dstPath string) error {
	data, err := fs.ReadFile(fsys, srcPath)
	if err != nil {
		return fmt.Errorf("读取 embed 文件失败: %w", err)
	}
	if err := os.MkdirAll(filepath.Dir(dstPath), exportDirPerm); err != nil {
		return fmt.Errorf("创建目标目录失败: %w", err)
	}
	if err := os.WriteFile(dstPath, data, exportFilePerm); err != nil {
		return fmt.Errorf("写入目标文件失败: %w", err)
	}
	return nil
}

func exportDirectoryToDisk(fsys fs.FS, srcDir, dstDir string) error {
	if err := os.MkdirAll(dstDir, exportDirPerm); err != nil {
		return fmt.Errorf("创建目标目录失败: %w", err)
	}

	if err := fs.WalkDir(fsys, srcDir, func(currentPath string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}

		relPath := strings.TrimPrefix(currentPath, srcDir)
		relPath = strings.TrimPrefix(relPath, "/")

		targetPath := dstDir
		if relPath != "" {
			targetPath = filepath.Join(dstDir, filepath.FromSlash(relPath))
		}

		if entry.IsDir() {
			if err := os.MkdirAll(targetPath, exportDirPerm); err != nil {
				return fmt.Errorf("创建目标目录失败: %w", err)
			}
			return nil
		}
		return exportFileToDisk(fsys, currentPath, targetPath)
	}); err != nil {
		return fmt.Errorf("导出 embed 目录失败: %w", err)
	}

	return nil
}

func addDirectoryToZip(fsys fs.FS, zipWriter *zip.Writer, srcDir, zipRoot string) error {
	return fs.WalkDir(fsys, srcDir, func(currentPath string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}

		relPath := strings.TrimPrefix(currentPath, srcDir)
		relPath = strings.TrimPrefix(relPath, "/")

		zipPath := zipRoot
		if relPath != "" {
			if zipPath == "" {
				zipPath = relPath
			} else {
				zipPath = path.Join(zipPath, relPath)
			}
		}

		if entry.IsDir() {
			if zipPath == "" {
				return nil
			}
			return addZipDirEntry(zipWriter, zipPath)
		}
		if zipPath == "" {
			zipPath = path.Base(currentPath)
		}
		return addFileToZip(fsys, zipWriter, currentPath, zipPath)
	})
}

func addFileToZip(fsys fs.FS, zipWriter *zip.Writer, srcPath, zipPath string) error {
	data, err := fs.ReadFile(fsys, srcPath)
	if err != nil {
		return fmt.Errorf("读取 embed 文件失败: %w", err)
	}

	header := &zip.FileHeader{
		Name:   strings.TrimPrefix(path.Clean(zipPath), "/"),
		Method: zip.Deflate,
	}
	writer, err := zipWriter.CreateHeader(header)
	if err != nil {
		return fmt.Errorf("创建 zip 文件条目失败: %w", err)
	}
	if _, err := writer.Write(data); err != nil {
		return fmt.Errorf("写入 zip 文件内容失败: %w", err)
	}
	return nil
}

func addZipDirEntry(zipWriter *zip.Writer, zipPath string) error {
	dirPath := strings.TrimPrefix(path.Clean(zipPath), "/") + "/"
	header := &zip.FileHeader{
		Name:   dirPath,
		Method: zip.Store,
	}
	_, err := zipWriter.CreateHeader(header)
	if err != nil {
		return fmt.Errorf("创建 zip 目录条目失败: %w", err)
	}
	return nil
}

func resolveZipName(sources []exportSource, zipOptions *ExportZipOptions) string {
	if zipOptions != nil {
		zipName := strings.TrimSpace(zipOptions.ZipName)
		if zipName != "" {
			if !strings.HasSuffix(strings.ToLower(zipName), ".zip") {
				zipName += ".zip"
			}
			return zipName
		}
	}

	if len(sources) == 1 {
		return sources[0].baseName + ".zip"
	}
	return defaultZipName
}

func normalizeEmbeddedPath(srcPath string) (string, error) {
	cleanPath := path.Clean(strings.TrimSpace(srcPath))
	cleanPath = strings.TrimPrefix(cleanPath, "/")
	if cleanPath == "" || cleanPath == "." {
		return "", fmt.Errorf("源路径不能为空")
	}
	if !fs.ValidPath(cleanPath) {
		return "", fmt.Errorf("非法的 embed 路径: %s", srcPath)
	}
	return cleanPath, nil
}
