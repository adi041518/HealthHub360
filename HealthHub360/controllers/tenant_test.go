package controllers

import (
	"bytes"
	"log"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func SetupTestRouter() *gin.Engine {
	gin.SetMode(gin.TestMode)
	router := gin.Default()
	router.Use(func(c *gin.Context) {
		c.Set("code", "S0001")
		c.Set("collection", "SUPERADMIN")
		c.Next()
	})
	Tenant(router)
	return router
}

func TestCreateTenant_InvalidBody(t *testing.T) {
	router := SetupTestRouter()
	reqBody := []byte(`{ invalid json }`)
	req, _ := http.NewRequest("POST", "/tenant/create", bytes.NewBuffer(reqBody))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	log.Println(w.Code)
	assert.Equal(t, http.StatusBadRequest, w.Code)
}
func TestFetchTenantByCode_NoParam(t *testing.T) {
	router := SetupTestRouter()
	req, _ := http.NewRequest("GET", "/tenant/fetch/", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	assert.Equal(t, http.StatusMovedPermanently, w.Code)
}

func TestUpdateTenantByCode_NoParam(t *testing.T) {
	router := SetupTestRouter()
	req, _ := http.NewRequest("PUT", "/tenant/update/", nil)

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	assert.Equal(t, 404, w.Code)
}
func TestDeleteTenantByCode_NoParam(t *testing.T) {
	router := SetupTestRouter()
	req, _ := http.NewRequest("DELETE", "/tenant/delete/", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	assert.Equal(t, 404, w.Code)
}

func TestUpdateTenantByCode_InvalidParam(t *testing.T) {
	router := SetupTestRouter()
	req, _ := http.NewRequest("PUT", "/tenant/update/T0010", nil)

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	assert.Equal(t, 400, w.Code)
}

func TestUpdateTenantByCode_ValidParamButNoMongoCOnnected(t *testing.T) {
	router := SetupTestRouter()
	req, _ := http.NewRequest("PUT", "/tenant/update/T0001", nil)
	//req.Header.Set("Authorization", "Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJjb2RlIjoiUzAwMDEiLCJlbWFpbCI6InJhaHVsLnNoYXJtYUBnbWFpbC5jb20iLCJyb2xlQ29kZSI6IlIwMDAxIiwiY29sbGVjdGlvbiI6IlNVUEVSQURNSU4iLCJ0ZW5hbnRJZCI6IiIsImlzU3VwZXJBZG1pbiI6dHJ1ZSwiZXhwIjoxNzY2NzU0NTYwfQ.mk48JH0zlKkdz1tWExgc8AhGSLhF9_oz54y_DjWOm7k")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	assert.Equal(t, 400, w.Code)
}
