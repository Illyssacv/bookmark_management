// Package api wires HTTP routes, handlers, and server lifecycle for the application.
package api

import (
	_ "awesomeProject1/docs" // registers swagger spec
	"awesomeProject1/internal/handler"
	"awesomeProject1/internal/service"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

// Engine defines the HTTP server interface for starting the API.
type Engine interface {
	// Start runs the HTTP server and blocks until it stops or returns an error.
	Start() error
	ServeHTTP(w http.ResponseWriter, r *http.Request)
}

type engine struct {
	app *gin.Engine
	cfg *Config
}

// NewEngine initializes a Gin engine, registers all HTTP routes, and returns an Engine.
func NewEngine(cfg *Config) Engine {
	e := &engine{
		app: gin.Default(),
		cfg: cfg,
	}
	err := e.InitRoute()
	if err != nil {
		panic(err)
		return nil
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
	healthCheckStatus := service.HealthStatus{
		InstanceID:  e.cfg.InstanceId,
		ServiceName: e.cfg.ServiceName,
	}
	genPassSvc := service.NewGenPass()
	genPassHnd := handler.NewGenPass(genPassSvc)

	healCheckSvc := service.NewHealthCheckService(healthCheckStatus)
	healCheckHnd := handler.NewHeathCheckHandler(healCheckSvc)

	e.app.GET("/genpass", genPassHnd.GeneratePassword)
	e.app.GET("/health-check", healCheckHnd.HealthCheck)
	e.app.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
	return nil
}
