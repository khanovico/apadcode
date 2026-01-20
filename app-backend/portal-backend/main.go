package main

import (
	_ "go.uber.org/automaxprocs"

	"github.com/apadlab/portal-backend/cmds"
	"github.com/apadlab/portal-backend/pkg/log4v"
)

// @title APAD Portal Backend
// @version 1.0
// @description API for APAD Portal (workspace-scoped B2B SaaS)
// @BasePath /
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @scheme bearer
// @bearerFormat JWT
func main() {
	log4v.Init()
	if err := cmd.Execute(); err != nil {
		log4v.Fatal(err)
	}
}
