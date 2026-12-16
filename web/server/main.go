package main

import (
	"log"

	"github.com/veltylabs/iam/config"
	appbackend "github.com/veltylabs/iam/config/backend"
	"webtyp.com/env"
	"webtyp.com/orm"
	"webtyp.com/server/httpd"
	"webtyp.com/storage/mem"
)

const (
	devPort      = "8080"
	devPublicDir = "web/public"
)

func runServer() error {
	db := orm.New(mem.New())
	ids, err := config.NewIDs()
	if err != nil {
		return err
	}

	backend, err := appbackend.NewLocalBackend(db, ids)
	if err != nil {
		return err
	}

	adminEmails := appbackend.PanelAdminList()
	if len(adminEmails) == 0 {
		if a := env.Arg("server_admin_emails"); a != "" {
			adminEmails = []string{a}
		} else {
			adminEmails = []string{appbackend.LocalScenarios[0].Email}
		}
	}

	s := httpd.New(httpd.Config{
		Port:      devPort,
		PublicDir: devPublicDir,
		Gzip:      true,
		Health:    true,
		TLS:       httpd.TLSConfig{PlainHTTP: false},
		Authn:     backend.Auth.Authenticate(),
		Authorize: appbackend.Authorizer(backend.RBAC),
	})

	appbackend.RegisterRoutes(s.Router(), backend, adminEmails)
	return s.ListenAndServe()
}

func main() {
	if err := runServer(); err != nil {
		log.Fatal(err)
	}
}
