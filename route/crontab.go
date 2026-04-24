package route

import (
	"go-rag/prometheus"

	"github.com/gin-gonic/gin"
	"github.com/robfig/cron"
)

func Crontab(g *gin.Engine) {
	c := cron.New()
	c.Start()
	// 拉取数据，结合大模型做输出
	c.AddFunc("@every 300s", prometheus.BasicResource)
}
