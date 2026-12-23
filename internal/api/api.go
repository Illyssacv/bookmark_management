// Package api wires HTTP routes, handlers, and server lifecycle for the application.
package api

import (
	"awesomeProject1/internal/handler"
	"awesomeProject1/internal/repository"
	"awesomeProject1/internal/service"
	"awesomeProject1/pkg/redis"
	"fmt"
	"net/http"
	_ "awesomeProject1/docs" // registers swagger spec

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	goredis "github.com/redis/go-redis/v9" // alias: clashes with pkg/redis
)

// Engine defines the HTTP server interface for starting the API.
type Engine interface {
	// Start runs the HTTP server and blocks until it stops or returns an error.
	Start() error
	ServeHTTP(w http.ResponseWriter, r *http.Request)
}

type engine struct {
	app         *gin.Engine
	cfg         *Config
	redisClient *goredis.Client
}

// NewEngine initializes a Gin engine, registers all HTTP routes, and returns an Engine.
func NewEngine(cfg *Config) Engine {
	// No Ping here: go-redis connects lazily, so tests without Redis still build the engine.
	redisClient, err := redis.NewClient(envPrefix)
	if err != nil {
		panic(err)
	}
	e := &engine{
		app:         gin.Default(),
		cfg:         cfg,
		redisClient: redisClient,
	}
	if err := e.InitRoute(); err != nil {
		panic(err)
	}
	return e
}
func (e *engine) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	e.app.ServeHTTP(w, r)
}

// Start starts the HTTP server on the configured port.
func (e *engine) Start() error {
	err := e.app.Run(fmt.Sprintf(":%s", e.cfg.AppPort))
	if err != nil {
		return fmt.Errorf("Start http server failed : %w", err)
	}
	return nil
}

// InitRoute initializes services and handlers, then registers API endpoints on the Gin router.
func (e *engine) InitRoute() error {
	// Gin trusts every proxy by default, which lets clients spoof their IP and dodge the rate limit.
	if err := e.app.SetTrustedProxies(e.cfg.TrustedProxies); err != nil {
		return fmt.Errorf("set trusted proxies: %w", err)
	}

	healthCheckStatus := service.HealthStatus{
		InstanceID:  e.cfg.InstanceId,
		ServiceName: e.cfg.ServiceName,
	}
	genPassSvc := service.NewGenPass()
	genPassHnd := handler.NewGenPass(genPassSvc)

	healCheckSvc := service.NewHealthCheckService(healthCheckStatus)
	healCheckHnd := handler.NewHeathCheckHandler(healCheckSvc)

	urlStorage := repository.NewURLStorage(e.redisClient)
	shortenSvc := service.NewShortenURLService(urlStorage, genPassSvc)
	shortenHnd := handler.NewShortenURLHandler(shortenSvc)

	e.app.GET("/genpass", genPassHnd.GeneratePassword)
	e.app.GET("/health-check", healCheckHnd.HealthCheck)

	limiter := repository.NewRateLimiter(e.redisClient, e.cfg.RateLimitCapacity, e.cfg.RateLimitPerSecond)
	links := e.app.Group("/v1/links", handler.RateLimit(limiter))
	links.POST("/shorten", shortenHnd.ShortenURL)
	links.GET("/redirect/:code", shortenHnd.Redirect)

	e.app.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
	return nil
}
