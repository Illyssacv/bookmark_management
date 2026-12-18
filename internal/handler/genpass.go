// Package handler implements HTTP handlers for API endpoints.
package handler

import (
	"awesomeProject1/internal/service"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog/log"
)

const defaultPasswordLength = 12

// GenPass defines HTTP handlers for password generation endpoints.
type GenPass interface {
	// GeneratePassword handles requests to generate a random password.
	GeneratePassword(ctx *gin.Context)
}

type genPassHandler struct {
	genPassService service.GenPass
}

// NewGenPass creates a new GenPass handler backed by the given password generation service.
func NewGenPass(genPassSvc service.GenPass) GenPass {
	return &genPassHandler{
		genPassService: genPassSvc,
	}
}

// GeneratePassword generates a random password of default length and writes it as JSON.
// It responds with HTTP 200 and {"password": "..."} on success, or HTTP 500 on error.
// @Summary Generate a random password
// @Description Generates a random password of default length and writes it as JSON.
// @Tags password
// @Produce application/json
// @Success 200 {object} map[string]string "message"
// @Failure 500 {object} object "Internal Server Error!"
// @Router /genpass [get]
func (h *genPassHandler) GeneratePassword(ctx *gin.Context) {
	pass, err := h.genPassService.GeneratePassword(defaultPasswordLength)
	if err != nil {
		log.Error().Err(err).Msg("GeneratePassword failed")
		ctx.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "Internal Server Error!"})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"password": pass})
}
