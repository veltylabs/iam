package tests

import (
	"testing"

	"webtyp.com/orm"
	"webtyp.com/storage/mem"
	"github.com/veltylabs/iam/config"
	appbackend "github.com/veltylabs/iam/config/backend"
)

func TestProductionBackend_DoesNotMigrate(t *testing.T) {
	t.Setenv(appbackend.EnvGoogleClientID, "test-client-id")
	t.Setenv(appbackend.EnvGoogleSecret, "test-client-secret")
	t.Setenv(appbackend.EnvGoogleRedirectURL, "http://localhost:8080/oauth/callback/google")
	t.Setenv(appbackend.EnvJWTSecret, "test-jwt-secret-32-bytes-long-0000")
	t.Setenv(config.EnvPanelOrigin, "https://iam.velty.cl")

	// DB is intentionally empty (no tables migrated).
	db := orm.New(mem.New())
	ids, err := config.NewIDs()
	if err != nil {
		t.Fatalf("ids: %v", err)
	}

	backend, err := appbackend.NewProductionBackend(db, ids)
	if err != nil {
		t.Fatalf("NewProductionBackend failed against empty DB: %v", err)
	}
	if backend == nil {
		t.Fatal("expected non-nil backend")
	}
}
