package main

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/oroliy/xstreamingdesktop-go/auth"
	"github.com/oroliy/xstreamingdesktop-go/settings"
	"github.com/oroliy/xstreamingdesktop-go/streaming"
)

func TestDashboardNavigation(t *testing.T) {
	a := &app{prefs: settings.Defaults(), credentials: auth.NewSession("x"), titles: []streaming.Title{{TitleID: "1", Name: "Halo"}}}
	tt := ui.NewTester(a.view, 800, 700)
	if !tt.HasText("Your consoles") {
		t.Fatal(tt.Texts())
	}
	if err := tt.Click("Cloud games"); err != nil {
		t.Fatal(err)
	}
	if a.page != "cloud" || !tt.HasText("Halo") {
		t.Fatal(a.page, tt.Texts())
	}
	if err := tt.Click("Settings"); err != nil {
		t.Fatal(err)
	}
	if a.page != "settings" || !tt.HasText("Resolution") {
		t.Fatal(a.page, tt.Texts())
	}
	if err := tt.Click("Consoles"); err != nil {
		t.Fatal(err)
	}
	if a.page != "" || !tt.HasText("Your consoles") {
		t.Fatal(a.page, tt.Texts())
	}
}

func TestSignedOutCloudShowsSignIn(t *testing.T) {
	stopped := false
	a := &app{prefs: settings.Defaults(), controllerTestCancel: func() { stopped = true }}
	tt := ui.NewTester(a.view, 640, 480)
	if err := tt.Click("Cloud games"); err != nil {
		t.Fatal(err)
	}
	if !stopped {
		t.Fatal("controller test continued outside the console page")
	}
	if _, ok := tt.Find("Sign in with Microsoft"); !ok {
		t.Fatal("cloud page has no sign-in action", tt.Texts())
	}
	if _, ok := tt.Find("Search games"); ok {
		t.Fatal("empty signed-out catalog offers search")
	}
}

func TestClearCloudSearchRestoresCatalog(t *testing.T) {
	a := &app{page: "cloud", prefs: settings.Defaults(), credentials: auth.NewSession("x"), filter: "absent", titles: []streaming.Title{{TitleID: "1", Name: "Halo"}}}
	a.prefs.UILanguage = "简体中文"
	tt := ui.NewTester(a.view, 480, 480)
	if !tt.HasText("没有匹配的游戏。") {
		t.Fatal(tt.Texts())
	}
	if err := tt.Click("清除搜索"); err != nil {
		t.Fatal(err)
	}
	if a.filter != "" || !tt.HasText("Halo") {
		t.Fatal("clearing search did not restore games", tt.Texts())
	}
}
