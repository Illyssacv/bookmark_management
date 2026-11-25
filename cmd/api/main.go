package main

import "awesomeProject1/internal/api"

// @title Bookmark Management API
// @version 1.0
// @description API for managing bookmarks
func main() {
	cfg, err := api.Load()
	if err != nil {
		panic(err)
	}
	app := api.NewEngine(cfg)
	err = app.Start()
	if err != nil {
		panic(err)
	}

}
