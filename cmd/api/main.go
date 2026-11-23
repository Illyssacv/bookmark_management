package main

import "awesomeProject1/internal/api"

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
