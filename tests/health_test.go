package tests

import (
	"testing"

	"webtyp.com/orm"
	"webtyp.com/router/backend/mock"
	"webtyp.com/storage/mem"
	appbackend "github.com/veltylabs/iam/config/backend"
)

func TestHealthDoesNotTouchDB(t *testing.T) {
	handler := appbackend.Health()
	ctx := &mock.Context{}
	handler(ctx)

	if ctx.Status != 200 {
		t.Errorf("status: got %d, want 200", ctx.Status)
	}
	if got := string(ctx.ResponseBody()); got != `{"ok":true}` {
		t.Errorf("body: got %q, want %q", got, `{"ok":true}`)
	}
}

func TestHealthDBReportsFailure(t *testing.T) {
	handler := appbackend.HealthDB(nil)
	ctx := &mock.Context{}
	handler(ctx)

	if ctx.Status != 503 {
		t.Errorf("status: got %d, want 503", ctx.Status)
	}
	if got := string(ctx.ResponseBody()); got != `{"ok":false}` {
		t.Errorf("body: got %q, want %q", got, `{"ok":false}`)
	}
}

func TestHealthDBReportsSuccess(t *testing.T) {
	db := orm.New(mem.New())
	handler := appbackend.HealthDB(db)
	ctx := &mock.Context{}
	handler(ctx)

	if ctx.Status != 200 {
		t.Errorf("status: got %d, want 200", ctx.Status)
	}
	if got := string(ctx.ResponseBody()); got != `{"ok":true}` {
		t.Errorf("body: got %q, want %q", got, `{"ok":true}`)
	}
}
