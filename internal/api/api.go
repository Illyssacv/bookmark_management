// Package api wires HTTP routes, handlers, and server lifecycle for the application.
package api

import (
	"awesomeProject1/internal/handler"
	"awesomeProject1/internal/service"
	"fmt"

	"github.com/gin-gonic/gin"
)

// Engine defines the HTTP server interface for starting the API.
type Engine interface {
	// Start runs the HTTP server and blocks until it stops or returns an error.
	Start() error
}

type engine struct {
	app *gin.Engine
}

// NewEngine initializes a Gin engine, registers all HTTP routes, and returns an Engine.
func NewEngine() Engine {
	e := &engine{
		app: gin.Default(),
	}
	e.InitRoute()
	return e
}

// Start starts the HTTP server on localhost:8080.
func (e *engine) Start() error {
	err := e.app.Run("localhost:8080")
	if err != nil {
		return fmt.Errorf("Start http server failed : %w", err)
	}
	return nil
}

// InitRoute initializes services and handlers, then registers API endpoints on the Gin router.
func (e *engine) InitRoute() error {
	genPassSvc := service.NewGenPass()
	genPassHnd := handler.NewGenPass(genPassSvc)
	e.app.GET("/genpass", genPassHnd.GeneratePassword)
	return nil
}
