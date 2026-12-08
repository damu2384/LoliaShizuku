package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"sync"
)

// Config 表示应用程序配置
type Config struct {
	StartupSelection StartupSelection `json:"startupSelection,omitempty"`
	Version          string           `json:"version"`  // 配置版本号
	App              AppConfig        `json:"app"`      // 应用程序相关设置
	Theme            ThemeConfig      `json:"theme"`    // 主题相关设置
	Window           WindowConfig     `json:"window"`   // 窗口相关设置
	Advanced         AdvancedConfig   `json:"advanced"` // 高级设置
}

// StartupSelection 记录保存选择时的账号及隧道身份，避免换号或同名重建后误启动。
type StartupSelection struct {
	Center    string           `json:"center,omitempty"`
	UserID    int64            `json:"userId,omitempty"`
	TunnelIDs map[string]int64 `json:"tunnelIds,omitempty"`
}

// AppConfig 包含应用程序特定的设置
type AppConfig struct {
	StartupTunnels        []string `json:"startupTunnels"`
	StartupTunnelsEnabled bool     `json:"startupTunnelsEnabled"`
	AutoStart             bool     `json:"autoStart"`   // 是否自动启动
	CloseToTray           bool     `json:"closeToTray"` // 关闭窗口时隐藏到系统托盘
}

// ThemeConfig 包含主题设置
type ThemeConfig struct {
	Mode        string `json:"mode"`        // 主题模式：light, dark, auto
	AccentColor string `json:"accentColor"` // 强调颜色
}

// WindowConfig 包含窗口尺寸设置
type WindowConfig struct {
	Width     int  `json:"width"`     // 窗口宽度
	Height    int  `json:"height"`    // 窗口高度
	Maximised bool `json:"maximised"` // 是否最大化
}

// AdvancedConfig 包含高级设置
type AdvancedConfig struct {
	LogLevel  string `json:"logLevel"`  // 日志级别
	DebugMode bool   `json:"debugMode"` // 是否启用调试模式
}

// Manager 处理配置操作
type Manager struct {
	mu         sync.RWMutex
	configPath string
	config     *Config
}

// NewManager 创建一个新的配置管理器
func NewManager() *Manager {
	return &Manager{
		config: getDefaultConfig(),
	}
}

// getDefaultConfig 返回默认配置
func getDefaultConfig() *Config {
	return &Config{
		Version: "0.0.1",
		App: AppConfig{
			StartupTunnels: []string{},
		},
		Theme: ThemeConfig{
			Mode:        "auto",
			AccentColor: "#6200EE",
		},
		Window: WindowConfig{
			Width:     950,
			Height:    600,
			Maximised: false,
		},
		Advanced: AdvancedConfig{
			LogLevel:  "info",
			DebugMode: false,
		},
	}
}

// Initialize 设置配置管理器并加载配置
func (m *Manager) Initialize() error {
	m.mu.Lock()
	defer m.mu.Unlock()
	// 获取配置目录
	configDir, err := os.UserConfigDir()
	if err != nil {
		return fmt.Errorf("无法获取配置目录: %w", err)
	}

	// 创建应用程序特定的配置目录
	appConfigDir := filepath.Join(configDir, "LoliaShizuku")
	if err := os.MkdirAll(appConfigDir, 0755); err != nil {
		return fmt.Errorf("无法创建配置目录: %w", err)
	}

	m.configPath = filepath.Join(appConfigDir, "config.json")

	// 如果配置文件存在则加载，否则创建默认配置
	if _, err := os.Stat(m.configPath); os.IsNotExist(err) {
		// 配置文件不存在，创建默认配置
		if err := m.save(m.config); err != nil {
			return fmt.Errorf("无法创建默认配置: %w", err)
		}
	} else {
		// 加载现有配置
		if err := m.load(); err != nil {
			return fmt.Errorf("无法加载配置: %w", err)
		}
	}

	return setAutoStart(m.config.App.AutoStart)
}

// Load 从文件中读取配置
func (m *Manager) Load() error {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.load()
}

func (m *Manager) load() error {
	data, err := os.ReadFile(m.configPath)
	if err != nil {
		return fmt.Errorf("无法读取配置文件: %w", err)
	}

	config := getDefaultConfig()
	if err := json.Unmarshal(data, config); err != nil {
		return fmt.Errorf("无法解析配置文件: %w", err)
	}

	if config.App.StartupTunnels == nil {
		config.App.StartupTunnels = []string{}
	}
	m.config = config
	return nil
}

// Save 将配置写入文件
func (m *Manager) Save() error {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.save(m.config)
}

func (m *Manager) save(next *Config) error {
	data, err := json.MarshalIndent(next, "", "  ")
	if err != nil {
		return fmt.Errorf("无法序列化配置: %w", err)
	}

	tmp, err := os.CreateTemp(filepath.Dir(m.configPath), ".config-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	_, writeErr := tmp.Write(data)
	if err := errors.Join(writeErr, tmp.Close()); err != nil {
		return err
	}
	if err := os.Rename(tmp.Name(), m.configPath); err != nil {
		return fmt.Errorf("无法写入配置文件: %w", err)
	}

	return nil
}

// IsInitialized 判断配置管理器是否已初始化
func (m *Manager) IsInitialized() bool {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.configPath != ""
}

// GetConfig 返回当前配置
func (m *Manager) GetConfig() *Config {
	m.mu.RLock()
	defer m.mu.RUnlock()
	snapshot := *m.config
	snapshot.App.StartupTunnels = slices.Clone(snapshot.App.StartupTunnels)
	snapshot.StartupSelection.TunnelIDs = maps.Clone(snapshot.StartupSelection.TunnelIDs)
	return &snapshot
}

// GetConfigJSON 以 JSON 字符串形式返回配置
func (m *Manager) GetConfigJSON() (string, error) {
	data, err := json.MarshalIndent(m.GetConfig(), "", "  ")
	if err != nil {
		return "", fmt.Errorf("无法将配置序列化为 JSON: %w", err)
	}
	return string(data), nil
}

// UpdateConfig 从 JSON 字符串更新配置
func (m *Manager) UpdateConfig(jsonStr string) error {
	config := getDefaultConfig()
	if err := json.Unmarshal([]byte(jsonStr), config); err != nil {
		return fmt.Errorf("无法解析配置 JSON: %w", err)
	}

	m.mu.Lock()
	defer m.mu.Unlock()
	// 通用 JSON 更新没有已认证的隧道身份，保留专用设置接口保存的选择。
	config.App.StartupTunnels = m.config.App.StartupTunnels
	config.App.StartupTunnelsEnabled = m.config.App.StartupTunnelsEnabled
	config.StartupSelection = m.config.StartupSelection
	return m.commit(config)
}

// commit 在持锁期间同步系统启动项并保存配置；保存失败时恢复原启动项。
func (m *Manager) commit(next *Config) error {
	changed := next.App.AutoStart != m.config.App.AutoStart
	if changed {
		if err := setAutoStart(next.App.AutoStart); err != nil {
			return err
		}
	}
	if err := m.save(next); err != nil {
		if changed {
			return errors.Join(err, setAutoStart(m.config.App.AutoStart))
		}
		return err
	}
	m.config = next
	return nil
}

func (m *Manager) SetGeneralSetting(key string, enabled bool) (AppConfig, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	next := *m.config
	switch key {
	case "autoStart":
		next.App.AutoStart = enabled
	case "closeToTray":
		next.App.CloseToTray = enabled
	default:
		return m.config.App, fmt.Errorf("未知的通用设置 %q", key)
	}
	if runtime.GOOS != "windows" {
		return m.config.App, fmt.Errorf("该设置仅支持 Windows")
	}
	if next.App.AutoStart == m.config.App.AutoStart && next.App.CloseToTray == m.config.App.CloseToTray {
		return next.App, nil
	}
	err := m.commit(&next)
	return m.config.App, err
}

func (m *Manager) SetStartupTunnels(enabled bool, names []string, selection StartupSelection) (AppConfig, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	next := *m.config
	next.App.StartupTunnelsEnabled = enabled
	next.App.StartupTunnels = append([]string{}, names...)
	next.StartupSelection = selection
	err := m.commit(&next)
	return m.config.App, err
}

// UpdateWindowSize 更新窗口尺寸配置
func (m *Manager) UpdateWindowSize(width, height int) error {
	if width <= 0 || height <= 0 {
		return nil
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.configPath == "" {
		return nil
	}
	if m.config == nil {
		m.config = getDefaultConfig()
	}
	if m.config.Window.Width == width && m.config.Window.Height == height {
		return nil
	}

	next := *m.config
	next.Window.Width = width
	next.Window.Height = height
	return m.commit(&next)
}

// UpdateWindowMaximised updates the window maximised state.
func (m *Manager) UpdateWindowMaximised(maximised bool) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.configPath == "" {
		return nil
	}
	if m.config == nil {
		m.config = getDefaultConfig()
	}
	if m.config.Window.Maximised == maximised {
		return nil
	}

	next := *m.config
	next.Window.Maximised = maximised
	return m.commit(&next)
}

// GetWindowSize returns the window size and maximised state.
func (m *Manager) GetWindowSize() (int, int, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.config.Window.Width, m.config.Window.Height, m.config.Window.Maximised
}

// GetConfigPath 返回配置文件路径
func (m *Manager) GetConfigPath() string {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.configPath
}

// ResetToDefaults 重置配置为默认值
func (m *Manager) ResetToDefaults() error {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.commit(getDefaultConfig())
}
