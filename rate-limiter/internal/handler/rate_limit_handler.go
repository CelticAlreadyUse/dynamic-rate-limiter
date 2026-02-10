package handler

import (
	"net/http"
	"rate-limiter-doitpay/internal/entity"
	"rate-limiter-doitpay/internal/model"
	"rate-limiter-doitpay/internal/usecase"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

type RateLimitConfigHandler struct {
	logger *logrus.Logger
	uc     usecase.RateLimitConfigUsecase
}

func NewRateLimitConfigHandler(logger *logrus.Logger, uc usecase.RateLimitConfigUsecase) *RateLimitConfigHandler {
	return &RateLimitConfigHandler{
		logger: logger,
		uc:     uc,
	}
}


func (h *RateLimitConfigHandler) CreateConfig(c *gin.Context) {
	var req model.CreateRateLimitConfigRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.logger.WithError(err).Warn("Invalid request body")
		c.JSON(http.StatusBadRequest, model.ErrorResponse{
			Error:   "invalid request body",
			Message: err.Error(),
		})
		return
	}

	config, err := h.uc.CreateConfig(c.Request.Context(), req)
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusCreated, config)
}


func (h *RateLimitConfigHandler) UpdateConfig(c *gin.Context) {
	clientID := c.Param("client_id")
	if clientID == "" {
		c.JSON(http.StatusBadRequest, model.ErrorResponse{
			Error:   "client_id is required",
			Message: "client_id path parameter is missing",
		})
		return
	}

	var req model.UpdateRateLimitConfigRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.logger.WithError(err).Warn("Invalid request body")
		c.JSON(http.StatusBadRequest, model.ErrorResponse{
			Error:   "invalid request body",
			Message: err.Error(),
		})
		return
	}

	config, err := h.uc.UpdateConfig(c.Request.Context(), clientID, req)
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, config)
}

func (h *RateLimitConfigHandler) GetConfig(c *gin.Context) {
	clientID := c.Param("client_id")
	if clientID == "" {
		c.JSON(http.StatusBadRequest, model.ErrorResponse{
			Error:   "client_id is required",
			Message: "client_id path parameter is missing",
		})
		return
	}

	config, err := h.uc.GetConfig(c.Request.Context(), clientID)
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, config)
}


func (h *RateLimitConfigHandler) GetAllConfigs(c *gin.Context) {
	configs, err := h.uc.GetAllConfigs(c.Request.Context())
	if err != nil {
		h.handleError(c, err)
		return
	}

	response := model.RateLimitConfigListResponse{
		Configs: configs,
		Total:   len(configs),
	}

	c.JSON(http.StatusOK, response)
}


func (h *RateLimitConfigHandler) DeleteConfig(c *gin.Context) {
	clientID := c.Param("client_id")
	if clientID == "" {
		c.JSON(http.StatusBadRequest, model.ErrorResponse{
			Error:   "client_id is required",
			Message: "client_id path parameter is missing",
		})
		return
	}

	if err := h.uc.DeleteConfig(c.Request.Context(), clientID); err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, model.SuccessResponse{
		Message: "Rate limit configuration deleted successfully",
	})
}


func (h *RateLimitConfigHandler) handleError(c *gin.Context, err error) {
	h.logger.WithError(err).Error("Handler error")

	
	switch err {
	case entity.ErrConfigNotFound:
		c.JSON(http.StatusNotFound, model.ErrorResponse{
			Error:   "not found",
			Code:    "CONFIG_NOT_FOUND",
			Message: err.Error(),
		})
	case entity.ErrInvalidClientID, entity.ErrInvalidMaxRequests, entity.ErrInvalidWindowSeconds, entity.ErrInvalidBurst:
		c.JSON(http.StatusBadRequest, model.ErrorResponse{
			Error:   "validation error",
			Message: err.Error(),
		})
	default:
		
		if appErr, ok := err.(*entity.AppError); ok {
			statusCode := http.StatusBadRequest
			if appErr.Code == "CONFIG_NOT_FOUND" {
				statusCode = http.StatusNotFound
			}
			c.JSON(statusCode, model.ErrorResponse{
				Error:   appErr.Error(),
				Code:    appErr.Code,
				Message: appErr.Message,
			})
			return
		}

		c.JSON(http.StatusInternalServerError, model.ErrorResponse{
			Error:   "internal server error",
			Message: err.Error(),
		})
	}
}