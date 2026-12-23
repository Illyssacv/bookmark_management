package handler

import (
	"awesomeProject1/internal/service"
	"errors"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog/log"
)

type ShortenURLHandler interface {
	ShortenURL(ctx *gin.Context)
	Redirect(ctx *gin.Context)
}
type shortenURLHandler struct {
	service service.ShortenURLService
}
type shortenURLRequest struct {
	URL string `json:"url" binding:"required,http_url" example:"https://www.google.com"`
	TTL int    `json:"ttl" binding:"min=1,max=31536000" example:"604800"`
}
type redirectRequest struct {
	Code string `uri:"code" binding:"required,alphanum,len=7"`
}
type shortenURLResponse struct {
	ShortURL string `json:"short_url" example:"abc123"`
}
type errorResponse struct {
	Error string `json:"error" example:"FAILED"`
}

func NewShortenURLHandler(svc service.ShortenURLService) ShortenURLHandler {
	return &shortenURLHandler{service: svc}
}

// ShortenURL godoc
// @Summary Shorten a URL
// @Description Shorten a URL
// @Tags ShortenURL
// @Accept application/json
// @Produce application/json
// @Param request body shortenURLRequest true "Shorten URL request"
// @Success 200 {object} shortenURLResponse
// @Failure 400 {object} errorResponse
// @Failure 429 {object} errorResponse
// @Failure 500 {object} errorResponse
// @Router /v1/links/shorten [post]
func (h *shortenURLHandler) ShortenURL(ctx *gin.Context) {
	req := shortenURLRequest{TTL: 604800}
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, errorResponse{Error: err.Error()})
		return
	}
	code, err := h.service.CreateShortenLink(ctx.Request.Context(), req.URL, time.Duration(req.TTL)*time.Second)
	if err != nil {
		log.Error().Err(err).Msg("CreateShortenLink failed")
		ctx.AbortWithStatusJSON(http.StatusInternalServerError, errorResponse{Error: "Internal Server Error"})
		return
	}
	ctx.JSON(http.StatusOK, shortenURLResponse{ShortURL: code})
}

// Redirect godoc
// @Summary Redirect to original URL
// @Description Redirect to original URL
// @Tags ShortenURL
// @Accept application/json
// @Produce application/json
// @Param code path string true "Short code"
// @Success 302 {string} string "Redirect to original URL"
// @Failure 400 {object} errorResponse
// @Failure 404 {object} errorResponse
// @Failure 429 {object} errorResponse
// @Failure 500 {object} errorResponse
// @Router /v1/links/redirect/{code} [get]
func (h *shortenURLHandler) Redirect(ctx *gin.Context) {
	var req redirectRequest
	if err := ctx.ShouldBindUri(&req); err != nil {
		ctx.AbortWithStatusJSON(http.StatusBadRequest, errorResponse{Error: "Code must be 7 letters or digits"})
		return
	}
	log.Debug().Msgf("Redirecting to %s", req.Code)
	url, err := h.service.GetURLFromCode(ctx.Request.Context(), req.Code)
	if errors.Is(err, service.ErrCodeNotFound) {
		ctx.AbortWithStatusJSON(http.StatusNotFound, errorResponse{Error: "Code not found"})
		return
	}
	if err != nil {
		log.Error().Err(err).Str("code", req.Code).Msg("GetURLFromCode failed")
		ctx.AbortWithStatusJSON(http.StatusInternalServerError, errorResponse{Error: "Internal Server Error"})
		return
	}
	ctx.Redirect(http.StatusFound, url)
}
