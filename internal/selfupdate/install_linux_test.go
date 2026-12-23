//go:build linux

package selfupdate

import (
	"archive/tar"
	"compress/gzip"
	"os"
	"path/filepath"
	"testing"
)

type tarEntry struct {
	name     string
	typeflag byte
	mode     int64
	body     string
	linkname string
}

func writeTestTarGz(t *testing.T, path string, entries []tarEntry) {
	t.Helper()
	f, err := os.Create(path)
	if err != nil {
		t.Fatalf("创建测试归档失败: %v", err)
	}
	gw := gzip.NewWriter(f)
	tw := tar.NewWriter(gw)
	for _, e := range entries {
		hdr := &tar.Header{
			Name:     e.name,
			Typeflag: e.typeflag,
			Mode:     e.mode,
			Size:     int64(len(e.body)),
			Linkname: e.linkname,
		}
		if e.typeflag == tar.TypeDir || e.typeflag == tar.TypeSymlink {
			hdr.Size = 0
		}
		if err := tw.WriteHeader(hdr); err != nil {
			t.Fatalf("写入 tar 头失败 (%s): %v", e.name, err)
		}
		if e.typeflag == tar.TypeReg && len(e.body) > 0 {
			if _, err := tw.Write([]byte(e.body)); err != nil {
				t.Fatalf("写入 tar 内容失败 (%s): %v", e.name, err)
			}
		}
	}
	if err := tw.Close(); err != nil {
		t.Fatalf("关闭 tar writer 失败: %v", err)
	}
	if err := gw.Close(); err != nil {
		t.Fatalf("关闭 gzip writer 失败: %v", err)
	}
	if err := f.Close(); err != nil {
		t.Fatalf("关闭归档文件失败: %v", err)
	}
}

func TestExtractArchiveValid(t *testing.T) {
	tmp := t.TempDir()
	archive := filepath.Join(tmp, "BailiDesk-linux-amd64.tar.gz")
	destDir := filepath.Join(tmp, "extract")

	writeTestTarGz(t, archive, []tarEntry{
		{name: "BailiDesk-linux-amd64/", typeflag: tar.TypeDir, mode: 0o755},
		{name: "BailiDesk-linux-amd64/BailiDesk", typeflag: tar.TypeReg, mode: 0o755, body: "#!/bin/sh\necho ok\n"},
	})

	if err := extractArchive(archive, destDir); err != nil {
		t.Fatalf("合法归档应解压成功: %v", err)
	}
	binPath := filepath.Join(destDir, "BailiDesk-linux-amd64", "BailiDesk")
	got, err := os.ReadFile(binPath)
	if err != nil {
		t.Fatalf("读取解压文件失败: %v", err)
	}
	if string(got) != "#!/bin/sh\necho ok\n" {
		t.Fatalf("解压文件内容不匹配: %q", string(got))
	}
}

func TestExtractArchiveRejectsZipSlipAndUnsafeEntries(t *testing.T) {
	tmp := t.TempDir()
	destDir := filepath.Join(tmp, "dest")
	siblingDir := destDir + "_evil"

	cases := []struct {
		name  string
		entry tarEntry
	}{
		{
			name:  "parent traversal",
			entry: tarEntry{name: "../escape.txt", typeflag: tar.TypeReg, mode: 0o644, body: "bad"},
		},
		{
			name:  "nested parent traversal",
			entry: tarEntry{name: "BailiDesk-linux-amd64/../../escape.txt", typeflag: tar.TypeReg, mode: 0o644, body: "bad"},
		},
		{
			name:  "absolute path",
			entry: tarEntry{name: "/tmp/escape.txt", typeflag: tar.TypeReg, mode: 0o644, body: "bad"},
		},
		{
			name:  "dot entry",
			entry: tarEntry{name: ".", typeflag: tar.TypeDir, mode: 0o755},
		},
		{
			name:  "sibling prefix traversal",
			entry: tarEntry{name: "../" + filepath.Base(siblingDir) + "/escape.txt", typeflag: tar.TypeReg, mode: 0o644, body: "bad"},
		},
		{
			name:  "symlink entry",
			entry: tarEntry{name: "BailiDesk-linux-amd64/link", typeflag: tar.TypeSymlink, mode: 0o777, linkname: "/etc/passwd"},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			archive := filepath.Join(tmp, tc.name+".tar.gz")
			if err := os.MkdirAll(filepath.Dir(archive), 0o755); err != nil {
				t.Fatalf("创建测试目录失败: %v", err)
			}
			writeTestTarGz(t, archive, []tarEntry{tc.entry})
			if err := extractArchive(archive, destDir); err == nil {
				t.Fatalf("应拒绝非法归档条目 %q", tc.entry.name)
			}
			if _, err := os.Stat(filepath.Join(tmp, "escape.txt")); !os.IsNotExist(err) {
				t.Fatalf("不应在解压目录外写出 escape.txt")
			}
			if _, err := os.Stat(filepath.Join(siblingDir, "escape.txt")); !os.IsNotExist(err) {
				t.Fatalf("不应在同前缀兄弟目录写出 escape.txt")
			}
		})
	}
}
