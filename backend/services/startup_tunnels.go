package services

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/Mxmilu666/LoliaShizuku/backend/config"
)

// ResolveStartupSelection 在用户启用时保存可验证的身份信息，不持久化凭据。
func ResolveStartupSelection(s *CenterService, enabled bool, names []string) ([]string, config.StartupSelection, error) {
	names = normalizeTunnelNames(names)
	var selection config.StartupSelection
	if !enabled {
		return names, selection, nil
	}
	if len(names) == 0 {
		return nil, selection, errors.New("请至少选择一条启动隧道")
	}
	ctx, cancel := context.WithTimeout(context.Background(), defaultHTTPTimeout)
	defer cancel()
	user, err := s.api.GetUserInfo(ctx)
	if err != nil {
		return nil, selection, fmt.Errorf("读取当前账号失败：%w", err)
	}
	if user.ID <= 0 {
		return nil, selection, errors.New("无法确认当前账号身份")
	}
	selection = config.StartupSelection{Center: s.baseURL, UserID: user.ID, TunnelIDs: make(map[string]int64, len(names))}
	for _, name := range names {
		detail, err := s.api.GetTunnelDetail(ctx, name)
		if err != nil {
			return nil, selection, fmt.Errorf("读取隧道 %q 失败：%w", name, err)
		}
		if detail == nil || detail.ID <= 0 || strings.TrimSpace(detail.Name) != name {
			return nil, selection, fmt.Errorf("无法确认隧道 %q 的身份", name)
		}
		selection.TunnelIDs[name] = detail.ID
	}
	return names, selection, nil
}

// RunStartupTunnels 由 Windows 启动入口调用一次。错误保存在 runner 状态中，供前端稍后读取。
func RunStartupTunnels(parent context.Context, s *CenterService, cfg *config.Config) {
	if !cfg.App.StartupTunnelsEnabled {
		return
	}
	ctx, cancel := context.WithTimeout(parent, defaultHTTPTimeout)
	defer cancel()
	if err := s.startSelectedTunnels(ctx, cfg); err != nil && parent.Err() == nil {
		s.runnerMu.Lock()
		defer s.runnerMu.Unlock()
		s.runnerLastError = "隧道自动启动失败：" + err.Error()
		s.appendRunnerLogLocked("[runner] " + s.runnerLastError)
	}
}

func (s *CenterService) startSelectedTunnels(ctx context.Context, cfg *config.Config) error {
	selection := cfg.StartupSelection
	names := cfg.App.StartupTunnels
	if selection.Center != s.baseURL || selection.UserID <= 0 || len(names) == 0 || len(names) != len(selection.TunnelIDs) || len(normalizeTunnelNames(names)) != len(names) {
		return errors.New("启动隧道配置不完整或中心地址已变化，请重新选择")
	}
	for _, name := range names {
		if selection.TunnelIDs[name] <= 0 {
			return errors.New("启动隧道身份缺失，请重新选择")
		}
	}
	user, err := s.api.GetUserInfo(ctx)
	if err != nil {
		return fmt.Errorf("读取当前账号失败：%w", err)
	}
	if user.ID != selection.UserID {
		return errors.New("当前账号与保存启动隧道的账号不一致")
	}
	_, err = s.startRunner(ctx, names, selection.TunnelIDs)
	return err
}
