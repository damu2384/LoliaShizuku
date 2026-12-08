package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestStartupTunnelsConfig(t *testing.T) {
	manager := NewManager()
	manager.configPath = filepath.Join(t.TempDir(), "config.json")
	if err := os.WriteFile(manager.configPath, []byte(`{"app":{"closeToTray":true}}`), 0600); err != nil {
		t.Fatal(err)
	}
	if err := manager.Load(); err != nil {
		t.Fatal(err)
	}
	app := manager.GetConfig().App
	if app.StartupTunnelsEnabled || app.StartupTunnels == nil || len(app.StartupTunnels) != 0 || !app.CloseToTray {
		t.Fatalf("旧配置迁移错误：%+v", app)
	}
	sel := StartupSelection{Center: "https://example.com", UserID: 42, TunnelIDs: map[string]int64{"one": 1}}
	if _, err := manager.SetStartupTunnels(true, []string{"one"}, sel); err != nil {
		t.Fatal(err)
	}
	if err := manager.UpdateConfig(`{"app":{"startupTunnels":["other"],"startupTunnelsEnabled":true}}`); err != nil {
		t.Fatal(err)
	}
	if err := manager.Load(); err != nil {
		t.Fatal(err)
	}
	snapshot := manager.GetConfig()
	snapshot.App.StartupTunnels[0] = "other"
	snapshot.StartupSelection.TunnelIDs["one"] = 2
	cfg := manager.GetConfig()
	if !cfg.App.StartupTunnelsEnabled || cfg.App.StartupTunnels[0] != "one" || cfg.StartupSelection.TunnelIDs["one"] != 1 || cfg.StartupSelection.UserID != 42 {
		t.Fatalf("选择或身份未正确保留：%+v", cfg)
	}
	manager.configPath = filepath.Join(t.TempDir(), "missing", "config.json")
	if _, err := manager.SetStartupTunnels(false, nil, StartupSelection{}); err == nil || !manager.GetConfig().App.StartupTunnelsEnabled {
		t.Fatal("保存失败应保留原设置")
	}
}
