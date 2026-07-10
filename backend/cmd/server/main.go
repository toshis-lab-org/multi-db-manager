package main

import "github.com/example/multi-db-manager/backend/internal/bootstrap"

func main() {
	bootstrap.NewApp().Run()
}
