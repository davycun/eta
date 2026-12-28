package menu_srv

import (
	"testing"

	"github.com/davycun/eta/pkg/core/dto"
	"github.com/davycun/eta/pkg/core/iface"
	"github.com/davycun/eta/pkg/core/service/hook"
	"github.com/davycun/eta/pkg/module/menu"
)

func TestBlankLink(t *testing.T) {
	for _, raw := range []string{"https://example.org/a?q=1#top", "HTTP://localhost:8080", "/报表", "../reports", "report?id=1"} {
		if !validLink(raw) {
			t.Errorf("rejected %q", raw)
		}
	}
	for _, raw := range []string{"", " ", "//example.org", "/\\evil", "\\evil", "https:relative", "https://", "http://:80", "JaVaScript:alert(1)", "data:text/html,x", "java\nscript:x", " //evil", "ftp://example.org", "/%zz"} {
		if validLink(raw) {
			t.Errorf("accepted %q", raw)
		}
	}
	if validateLinks([]menu.Menu{{Type: menu.Page}, {Type: menu.Blank}}) == nil {
		t.Fatal("missing URL accepted")
	}
}

func TestBlankPatch(t *testing.T) {
	cfg := &hook.SrvConfig{Method: iface.MethodUpdate, Param: &dto.Param{}}
	old := []menu.Menu{{Type: menu.Page}, {Type: menu.Blank, Url: "/ok"}}
	old[0].ID = "1"
	old[1].ID = "2"
	patch := menu.Menu{Type: menu.Blank}
	patch.ID = "1"
	if validatePatches(cfg, old, []menu.Menu{patch}) == nil {
		t.Fatal("converted page without URL")
	}
	patch.Url = "/ok"
	other := menu.Menu{Name: "renamed"}
	other.ID = "2"
	if err := validatePatches(cfg, old, []menu.Menu{other, patch}); err != nil {
		t.Fatal(err)
	}
	cfg.Param.Columns = []string{"url"}
	if validatePatches(cfg, old, []menu.Menu{patch, other}) == nil {
		t.Fatal("cleared URL in batch")
	}
}
