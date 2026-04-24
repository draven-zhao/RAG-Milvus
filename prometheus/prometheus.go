package prometheus

import (
	"encoding/json"
	"fmt"
	"go-rag/config"
	"go-rag/service"
	"net/http"
)

type Alert struct {
	Labels      map[string]string `json:"labels"`
	Annotations map[string]string `json:"annotations"`
	State       string            `json:"state"`
}
type PromResp struct {
	Status string `json:"status"`
	Data   struct {
		Alerts []Alert `json:"alerts"`
	} `json:"data"`
}

var prometheusUrl = "http://10.172.82.172:59029/api/v1/alerts"

func BasicResource() {
	alerts, _ := FetchActiveAlerts()
	var results []map[string]interface{}
	collector := make(map[string]interface{})
	for _, alert := range alerts {
		alertName, instance := BuildQuery(alert)
		// RAG
		fmt.Println(alertName, instance, "-----------")
		ask, _ := service.Ask(alertName)
		// 汇总结果
		collector["告警名称"] = alertName
		collector["实例"] = instance
		collector["处理方法"] = ask
		results = append(results, collector)
	}
	//todo 将结果写入钉钉或者邮件
}

func FetchActiveAlerts() ([]Alert, error) {
	c := config.Init()
	req, err := http.NewRequest("GET", c.PrometheusUrl.DcosAddr, nil)
	if err != nil {
		return nil, err
	}
	// 设置basic auth
	req.SetBasicAuth("monitor", "%WDf^cUJxM%r@yDV")
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	var result PromResp
	if err = json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}
	var active []Alert
	for _, alert := range result.Data.Alerts {
		// 只要active
		if alert.State == "firing" {
			active = append(active, alert)
		}
	}
	return active, nil
}
