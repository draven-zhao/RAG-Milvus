package route

import (
	"go-rag/controller"

	"github.com/gin-gonic/gin"
)

func Api(r *gin.Engine) {
	//临时使用
	//r.Use(middleware.JwtAuth())
	// 生成级别
	r.POST("/insert", controller.InsertHandler)
	r.POST("/ask", controller.AskHandler)
}
