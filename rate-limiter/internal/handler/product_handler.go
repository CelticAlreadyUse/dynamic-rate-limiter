package handler

import (
	"net/http"
	"rate-limiter-doitpay/internal/helper/response"
	"rate-limiter-doitpay/internal/model"
	"rate-limiter-doitpay/internal/usecase"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

type ProductHandler struct {
	logger *logrus.Logger
	uc usecase.ProductIUsecase
}

func NewProductHandler(log *logrus.Logger, uc usecase.ProductIUsecase) *ProductHandler{
	return &ProductHandler{
		logger: log,
		uc: uc,
	}
}

func (h *ProductHandler) Create(c *gin.Context) {
	var req model.ItemRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid request body",
		})
		return
	}

	item, err := h.uc.Create(c.Request.Context(), req)
	if err != nil {
		response.Error(c,err.StatusCode,err.Message,err)
		return
	}

	c.JSON(http.StatusCreated, item)
}

func (h *ProductHandler) Get(c *gin.Context) {
	id := c.Param("id")

	item, err := h.uc.Get(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "internal error",
		})
		return
	}

	if item == nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "item not found",
		})
		return
	}

	c.JSON(http.StatusOK, item)
}
func (h *ProductHandler)List(c *gin.Context){
	items,err := h.uc.List(c.Request.Context())
	if err != nil {
		response.Error(c,err.StatusCode,err.Message,err)
		return
	}
	c.JSON(http.StatusOK,items)
}
func (h *ProductHandler) Update(c *gin.Context) {
	id := c.Param("id")

	var req model.ItemRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid request body",
		})
		return
	}

	item, err := h.uc.Update(c.Request.Context(), id,&req)
	if err != nil {
		response.Error(c,err.StatusCode,err.Message,err)
		return
	}

	c.JSON(http.StatusOK, item)
}
func (h *ProductHandler) Delete(c *gin.Context) {
	id := c.Param("id")

	if err := h.uc.Delete(c.Request.Context(), id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "failed to delete",
		})
		return
	}

	c.Status(http.StatusNoContent)
}