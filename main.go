package main

import (
	"fmt"
	"go-rag/prometheus"
	"go-rag/route"
	"go-rag/service"

	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()
	route.Api(r)
	route.Crontab(r)
	alerts, _ := prometheus.FetchActiveAlerts()
	//var results []map[string]interface{}
	for _, alert := range alerts {
		alertName, instance := prometheus.BuildQuery(alert)
		// RAG
		fmt.Println(alertName, instance, "-----------")
		ask, _ := service.Ask(alertName)
		// 直接返回结果
		fmt.Println(alertName, instance, "处理方法", ask)
	}
	r.Run(":8080")
}
