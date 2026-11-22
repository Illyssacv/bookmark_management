package main

import "awesomeProject1/internal/api"

func main() {
	app := api.NewEngine()
	err := app.Start()
	if err != nil {
		panic(err)
	}

}
