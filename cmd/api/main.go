package main

import (
	"awesomeProject1/internal/api"
	"awesomeProject1/pkg/logger"

	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
)

// @title Bookmark Management API
// @version 1.0
// @description API for managing bookmarks
func main() {
	zerolog.TimeFieldFormat = zerolog.TimeFormatUnix // tùy chọn
	cfg, err := api.Load()
	if err != nil {
		panic(err)
	}
	logger.SetLogLevel(cfg.LogLevel)

	log.Info().Msg("server starting")
	log.Info().Str("port", "8080").Int("workers", 4).Msg("config loaded")
	log.Debug().Msg("chi tiết debug")

	app := api.NewEngine(cfg)
	err = app.Start()
	if err != nil {
		panic(err)
	}

}
