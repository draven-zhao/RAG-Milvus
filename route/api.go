package route

import (
	"go-rag/controller"

	"github.com/gin-gonic/gin"
)

func Api(r *gin.Engine) {
	//临时使用
	//r.Use(middleware.JwtAuth())
	// 生成级别
	//jwtConfig := product.JWTConfig{
	//	Secret:      "yxxxxxxxx", // 生产环境应从环境变量或配置中心获取
	//	Expireation: time.Hour * 24,
	//}
	//r.Use(product.JWTAuth(jwtConfig))
	// 登录路由
	r.POST("/login", controller.Login)
	r.POST("/insert", controller.InsertHandler)
	r.POST("/ask", controller.AskHandler)
}
