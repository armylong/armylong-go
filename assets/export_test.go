package assets

import (
	"os"
	"path/filepath"
	"testing"
)

// TestExportToDirectory 验证普通导出会把文件和目录写入目标目录。
func TestExportToDirectory(t *testing.T) {

	homeDir, err := os.UserHomeDir()
	if err != nil {
		t.Fatalf("获取用户目录失败: %v", err)
	}
	targetDir := filepath.Join(homeDir, `test`)
	err = Export([]string{"static/_common"}, targetDir, &ExportZipOptions{
		IgnoreRootDir: true,
		ZipName:       "long.zip",
	})
	if err != nil {
		t.Fatalf("zip 导出失败: %v", err)
	}
}
