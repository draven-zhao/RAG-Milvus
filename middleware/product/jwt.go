package product

import (
	"fmt"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v4"
	"net/http"
	"strings"
	"time"
)

// JWT配置结果
type JWTConfig struct {
	Secret         string        // 密钥
	Expireation    time.Duration // 过期时间
	SigningMethond *jwt.SigningMethodHMAC
}

// 自定义Claims 保护租户ID
type CustomClaims struct {
	TenantID string `json:"tenant_id"`
	UserID   string `json:"user_id,omitempty"`
	Role     string `json:"role,omitempty"`
	jwt.RegisteredClaims
}

// JWTAuth 创建JWT认证中间件
func JWTAuth(config JWTConfig) gin.HandlerFunc {
	return func(c *gin.Context) {
		// 从header获取token
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, gin.H{
				"code":    http.StatusUnauthorized,
				"message": "未提供认证令牌",
			})
			c.Abort()
			return
		}
		// 检查Bearer前缀
		parts := strings.SplitN(authHeader, " ", 2)
		if !(len(parts) == 2 && parts[0] == "Bearer") {
			c.JSON(http.StatusUnauthorized, gin.H{
				"code":    http.StatusUnauthorized,
				"message": "令牌格式错误，应为Bearer格式",
			})
			c.Abort()
			return
		}
		// 解析JWT Token
		tokenString := parts[1]
		claims := &CustomClaims{}
		token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
			// 验证签名方法
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, fmt.Errorf("非法的签名方法: %v", token.Header["alg"])
			}
			return []byte(config.Secret), nil
		})
		if err != nil {
			// 根据错误类型返回不同的错误信息
			statusCode := http.StatusUnauthorized
			message := "令牌验证失败"
			if ve, ok := err.(*jwt.ValidationError); ok {
				if ve.Errors&jwt.ValidationErrorMalformed != 0 {
					message = "令牌格式错误"
				} else if ve.Errors&jwt.ValidationErrorExpired != 0 {
					message = "令牌已过期"
					statusCode = http.StatusForbidden
				} else if ve.Errors&jwt.ValidationErrorNotValidYet != 0 {
					message = "令牌尚未生效"
				} else {
					message = "非法的令牌"
				}
			}
			c.JSON(statusCode, gin.H{
				"code":    statusCode,
				"message": message,
				"erros":   err.Error(),
			})
			c.Abort()
			return
		}
		if !token.Valid {
			c.JSON(http.StatusUnauthorized, gin.H{
				"code":    http.StatusUnauthorized,
				"message": "非法的令牌",
			})
			c.Abort()
			return
		}
		// 将租户ID和其他claims信息写入上下文
		c.Set("tenant_id", claims.TenantID)
		c.Set("user_id", claims.UserID)
		c.Set("role", claims.Role)
		c.Set("jwt_claims", claims)

		c.Next()
	}
}
func GenerateToken(config JWTConfig, tenantID, userID, role string) (string, error) {
	// 设置claims
	claims := &CustomClaims{
		TenantID: tenantID,
		UserID:   userID,
		Role:     role,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(config.Expireation)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			NotBefore: jwt.NewNumericDate(time.Now()),
			Subject:   userID,
			Issuer:    "RAG",
		},
	}
	// 创建token
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	// 签名token
	return token.SignedString([]byte(config.Secret))
}
func RefreshToken(config JWTConfig, oldToken string) (string, error) {
	claims := &CustomClaims{}
	// 解析但不验证过期
	token, err := jwt.ParseWithClaims(oldToken, claims, func(token *jwt.Token) (interface{}, error) {
		return []byte(config.Secret), nil
	}, jwt.WithoutClaimsValidation())
	if err != nil || !token.Valid {
		return "", fmt.Errorf("非法的令牌:%v", err)
	}
	// 检查是否在可刷新时间内
	if time.Until(claims.ExpiresAt.Time) > 30*time.Minute {
		return "", fmt.Errorf("令牌尚未过期，无需刷新")
	}
	//生成新token
	claims.ExpiresAt = jwt.NewNumericDate(time.Now().Add(config.Expireation))
	claims.IssuedAt = jwt.NewNumericDate(time.Now())
	newToken := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return newToken.SignedString([]byte(config.Secret))
}

// GetTenantIDFromContext 从上下文中获取租户ID
func GetTenantIDFromContext(c *gin.Context) (string, bool) {
	tenantID, exists := c.Get("tenant_id")
	if !exists {
		return "", false
	}
	return tenantID.(string), true
}

// GetUserIDFromContext 从上下文中获取用户ID
func GetUserIDFromContext(c *gin.Context) (string, bool) {
	userID, exists := c.Get("user_id")
	if !exists {
		return "", false
	}
	return userID.(string), true
}
