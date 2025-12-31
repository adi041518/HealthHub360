package services

import (
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func TestParseTenantUpdateFields_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)

	c, _ := gin.CreateTestContext(nil)
	c.Set("code", "SUPER001")

	input := map[string]interface{}{
		"name":    "Aditya",
		"email":   "aditya@gmail.com",
		"phoneNo": "9381130000",
	}

	update, err := ParseTenantUpdateFields(c, input)

	assert.NoError(t, err)
	assert.Equal(t, "Aditya", update["name"])
	assert.Equal(t, "aditya@gmail.com", update["email"])
	assert.Equal(t, "9381130000", update["phoneNo"])
	assert.NotNil(t, update["updatedAt"])
	assert.Equal(t, "SUPER001", update["updatedBy"])
}
func TestParseTenantUpdateFields_NoFields(t *testing.T) {
	gin.SetMode(gin.TestMode)

	c, _ := gin.CreateTestContext(nil)
	c.Set("code", "SUPER001")

	input := map[string]interface{}{}

	update, err := ParseTenantUpdateFields(c, input)

	assert.Error(t, err)
	assert.Nil(t, update)
}
