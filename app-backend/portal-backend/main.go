package main

import (
	_ "go.uber.org/automaxprocs"

	"github.com/apadlab/portal-backend/cmds"
	"github.com/apadlab/portal-backend/pkg/log4v"
)

func main() {
	log4v.Init()
	if err := cmd.Execute(); err != nil {
		log4v.Fatal(err)
	}
}
