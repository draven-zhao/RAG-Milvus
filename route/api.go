package route

import (
	"go-rag/controller"

	"github.com/gin-gonic/gin"
)

func Api(r *gin.Engine) {
	r.POST("/insert", controller.InsertHandler)
	r.POST("/ask", controller.AskHandler)
}
