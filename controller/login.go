package controller

import (
	"go-rag/middleware/product"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

func Login(c *gin.Context) {
	tenantID := "tenantA"
	userID := "user123"
	role := "admin"
	jwtConfig := product.JWTConfig{
		Secret:      "yxxxxxxxx", // 生产环境应从环境变量或配置中心获取
		Expireation: time.Hour * 24,
	}
	token, err := product.GenerateToken(jwtConfig, userID, tenantID, role)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "生成令牌失败"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"token": token, "expires_in": int(jwtConfig.Expireation.Seconds())})
}
