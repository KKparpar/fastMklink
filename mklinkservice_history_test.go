package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func withTempHistoryDir(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	old := historyDirOverride
	historyDirOverride = dir
	t.Cleanup(func() { historyDirOverride = old })
	return dir
}

func sampleHistory() []HistoryEntry {
	return []HistoryEntry{
		{ID: "2", CreatedAt: "2026-12-04 08:00:00", Target: `C:\src\b.txt`, Link: `D:\links\b.txt`, Type: LinkTypeFile, Success: true, Message: "已创建文件符号链接"},
		{ID: "1", CreatedAt: "2026-12-04 07:00:00", Target: `C:\src\a.txt`, Link: `D:\links\a.txt`, Type: LinkTypeFile, Success: false, Message: "创建失败"},
	}
}

func TestSaveHistoryAtomicRoundTrip(t *testing.T) {
	dir := withTempHistoryDir(t)

	s := &MklinkService{loaded: true, history: sampleHistory()}
	s.saveHistoryLocked()

	// 主文件存在且可解析
	data, err := os.ReadFile(filepath.Join(dir, "history.json"))
	if err != nil {
		t.Fatalf("history.json 未写出: %v", err)
	}
	var entries []HistoryEntry
	if err := json.Unmarshal(data, &entries); err != nil {
		t.Fatalf("history.json 不可解析: %v", err)
	}
	if len(entries) != 2 || entries[0].ID != "2" {
		t.Fatalf("内容不符: %+v", entries)
	}
	// 临时文件不应残留
	if _, err := os.Stat(filepath.Join(dir, "history.json.tmp")); !os.IsNotExist(err) {
		t.Fatalf("残留 tmp 文件")
	}
}

func TestSaveHistoryCreatesBackup(t *testing.T) {
	dir := withTempHistoryDir(t)

	s := &MklinkService{loaded: true, history: sampleHistory()}
	s.saveHistoryLocked()
	// 第二次保存不同内容，应把上一份写入 .bak
	s.history = append([]HistoryEntry{{ID: "3", CreatedAt: "x", Link: "y", Type: LinkTypeJunction, Success: true}}, s.history...)
	s.saveHistoryLocked()

	bak, err := os.ReadFile(filepath.Join(dir, "history.json.bak"))
	if err != nil {
		t.Fatalf("缺少备份: %v", err)
	}
	var entries []HistoryEntry
	if err := json.Unmarshal(bak, &entries); err != nil {
		t.Fatalf("备份不可解析: %v", err)
	}
	if len(entries) != 2 || entries[0].ID != "2" {
		t.Fatalf("备份内容应为上一份: %+v", entries)
	}
}

func TestLoadHistoryFallsBackToBackup(t *testing.T) {
	dir := withTempHistoryDir(t)

	// 先正常写一份历史，再制造一份损坏的主文件
	s := &MklinkService{loaded: true, history: sampleHistory()}
	s.saveHistoryLocked()
	s.history = nil
	s.saveHistoryLocked() // 此时 .bak 保留了上一次的 2 条记录
	if err := os.WriteFile(filepath.Join(dir, "history.json"), []byte("{truncated"), 0644); err != nil {
		t.Fatal(err)
	}

	loaded := &MklinkService{}
	loaded.ensureHistoryLoaded()
	if len(loaded.history) != 2 {
		t.Fatalf("主文件损坏时应回退到 .bak，实际: %d 条", len(loaded.history))
	}
	if !strings.Contains(loaded.history[0].Link, "b.txt") {
		t.Fatalf("回退内容不符: %+v", loaded.history)
	}
}

func TestLoadHistoryBothCorrupt(t *testing.T) {
	dir := withTempHistoryDir(t)
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatal(err)
	}
	_ = os.WriteFile(filepath.Join(dir, "history.json"), []byte("garbage"), 0644)
	_ = os.WriteFile(filepath.Join(dir, "history.json.bak"), []byte("garbage"), 0644)

	loaded := &MklinkService{}
	loaded.ensureHistoryLoaded() // 不应 panic
	if len(loaded.history) != 0 {
		t.Fatalf("两份都损坏时应为空: %+v", loaded.history)
	}
}
