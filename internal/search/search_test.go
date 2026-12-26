package search

import (
	"context"
	"testing"

	"github.com/OpenListTeam/OpenList/v4/internal/errs"
	"github.com/OpenListTeam/OpenList/v4/internal/model"
)

func TestFailedSwitchKeepsEngine(t *testing.T) {
	if err := Init("database_non_full_text"); err != nil {
		t.Fatal(err)
	}
	defer Init("none")
	old := instance
	if Init("unknown") == nil || instance != old {
		t.Error("failed switch dropped working engine")
	}
	if err := Init("none"); err != nil {
		t.Fatal(err)
	}
	if _, _, err := Search(context.Background(), model.SearchReq{}); err != errs.SearchNotAvailable {
		t.Errorf("disabled engine returned %v", err)
	}
}

func TestBusyIndex(t *testing.T) {
	maintenance.Lock()
	defer maintenance.Unlock()
	if err := Init("none"); err != errs.BuildIndexIsRunning {
		t.Fatal(err)
	}
	if err := Clear(context.Background()); err != errs.BuildIndexIsRunning {
		t.Fatal(err)
	}
	if err := StartIndex([]string{"/"}, 20, true); err != errs.BuildIndexIsRunning {
		t.Fatal(err)
	}
}

func TestIgnorePaths(t *testing.T) {
	paths := []string{"/音乐/", "", "\r"}
	old := ignored.Swap(&paths)
	defer ignored.Store(old)
	if isIgnorePath("/") || isIgnorePath("/音乐会") || !isIgnorePath("/音乐/资料") {
		t.Fatal("incorrect directory boundary")
	}
}
