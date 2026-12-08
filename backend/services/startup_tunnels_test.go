package services

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/Mxmilu666/LoliaShizuku/backend/api"
	"github.com/Mxmilu666/LoliaShizuku/backend/config"
	"github.com/Mxmilu666/LoliaShizuku/backend/httpclient"
)

func TestStartupTunnels(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/user/info", func(w http.ResponseWriter, _ *http.Request) { fmt.Fprint(w, `{"id":42}`) })
	for id, name := range []string{"one", "two"} {
		mux.HandleFunc("/user/tunnel/"+name, func(w http.ResponseWriter, _ *http.Request) {
			fmt.Fprintf(w, `{"id":%d,"name":%q,"tunnel_token":"dummy"}`, id+1, name)
		})
	}
	server := httptest.NewServer(mux)
	defer server.Close()
	s := &CenterService{baseURL: server.URL, api: api.NewCenterAPI(httpclient.New(httpclient.Options{BaseURL: server.URL, HTTPClient: server.Client()}))}
	names, selection, err := ResolveStartupSelection(s, true, []string{" one ", "two", "one", ""})
	if err != nil || !slices.Equal(names, []string{"one", "two"}) || selection.UserID != 42 {
		t.Fatalf("保存选择失败：%v %v %v", names, selection, err)
	}
	for _, count := range []int{1, 2} {
		targets, _, err := s.prepareRunnerStart(t.Context(), names[:count], selection.TunnelIDs)
		if err != nil {
			t.Fatal(err)
		}
		args, _, err := s.buildRunnerArgs(t.Context(), "mock-frpc", targets)
		if err != nil || !slices.Equal(args, []string{"-t", "1:dummy", "-t", "2:dummy"}[:count*2]) {
			t.Fatalf("参数错误：%v %v", args, err)
		}
	}
	for _, tc := range []struct {
		name     string
		names    []string
		user, id int64
		want     string
	}{
		{"空列表", nil, 42, 2, "配置不完整"},
		{"其他账号", names, 7, 2, "账号不一致"},
		{"同名重建", names, 42, 99, "身份已变化"},
		{"已删除", []string{"one", "deleted"}, 42, 2, "404"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ids := map[string]int64{}
			for i, name := range tc.names {
				ids[name] = []int64{1, tc.id}[i]
			}
			cfg := &config.Config{App: config.AppConfig{StartupTunnelsEnabled: true, StartupTunnels: tc.names}, StartupSelection: config.StartupSelection{Center: server.URL, UserID: tc.user, TunnelIDs: ids}}
			RunStartupTunnels(context.Background(), s, cfg)
			status, _ := s.GetRunnerRuntimeStatus()
			if status.Running || !strings.Contains(status.LastError, tc.want) || !strings.Contains(status.LogLines[len(status.LogLines)-1], tc.want) {
				t.Fatalf("错误反馈不符合预期：%+v", status)
			}
		})
	}
}

func TestStartupDisabledDoesNotAccessCenter(t *testing.T) {
	s := &CenterService{}
	RunStartupTunnels(t.Context(), s, &config.Config{})
	if _, _, err := ResolveStartupSelection(s, false, []string{"one"}); err != nil {
		t.Fatal(err)
	}
	if _, _, err := ResolveStartupSelection(s, true, []string{" "}); err == nil {
		t.Fatal("不应允许启用空选择")
	}
}
