package handler_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"rate-limiter-doitpay/internal/handler"
	"rate-limiter-doitpay/internal/model"
	mocks "rate-limiter-doitpay/test/mock"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func setupRouter(mockUC *mocks.MockProductUsecase) *gin.Engine {
	gin.SetMode(gin.TestMode)

	r := gin.Default()
	logger := logrus.New()

	h := handler.NewProductHandler(logger, mockUC)

	r.POST("/products", h.Create)
	r.GET("/products/:id", h.Get)
	r.PUT("/products/:id", h.Update)
	r.DELETE("/products/:id", h.Delete)
	r.GET("/products",h.List)
	return r
}
func TestCreateProduct_Success(t *testing.T) {
	mockUC := new(mocks.MockProductUsecase)
	router := setupRouter(mockUC)

	reqBody := model.ItemRequest{
		Name:  "Test Product",
		Price: 1000,
	}

	expectedResponse := &model.ItemResponse{
		ID:    "123",
		Name:  "Test Product",
		Price: 1000,
	}

	mockUC.
		On("Create", mock.Anything, reqBody).
		Return(expectedResponse, nil)

	body, _ := json.Marshal(reqBody)

	req := httptest.NewRequest(http.MethodPost, "/products", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusCreated, w.Code)
	mockUC.AssertExpectations(t)
}
func TestGetProduct_Success(t *testing.T) {
	mockUC := new(mocks.MockProductUsecase)
	router := setupRouter(mockUC)

	expectedResponse := &model.ItemResponse{
		ID:    "123",
		Name:  "Test Product",
		Price: 1000,
	}

	mockUC.
		On("Get", mock.Anything, "123").
		Return(expectedResponse, nil)

	req := httptest.NewRequest(http.MethodGet, "/products/123", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	mockUC.AssertExpectations(t)
}
func TestUpdateProduct_Success(t *testing.T) {
	mockUC := new(mocks.MockProductUsecase)
	router := setupRouter(mockUC)

	reqBody := model.ItemRequest{
		Name:  "Updated",
		Price: 2000,
	}

	expectedResponse := &model.ItemResponse{
		ID:    "123",
		Name:  "Updated",
		Price: 2000,
	}

	mockUC.
		On("Update", mock.Anything, "123", &reqBody).
		Return(expectedResponse, nil)

	body, _ := json.Marshal(reqBody)

	req := httptest.NewRequest(http.MethodPut, "/products/123", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	mockUC.AssertExpectations(t)
}
func TestDeleteProduct_Success(t *testing.T) {
	mockUC := new(mocks.MockProductUsecase)
	router := setupRouter(mockUC)

	mockUC.
		On("Delete", mock.Anything, "123").
		Return(nil)

	req := httptest.NewRequest(http.MethodDelete, "/products/123", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNoContent, w.Code)
	mockUC.AssertExpectations(t)
}

func TestListProduct_Sucess(t *testing.T){
	mockUC := new(mocks.MockProductUsecase)
	router := setupRouter(mockUC)

	expectedResponse := []model.ItemResponse{
		{
			ID:    "123",
			Name:  "Test Product",
			Price: 1000,
		},
	}

	mockUC.
		On("List", mock.Anything).
		Return(expectedResponse, nil)

	req := httptest.NewRequest(http.MethodGet, "/products", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	mockUC.AssertExpectations(t)
}