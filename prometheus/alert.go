package prometheus

func BuildQuery(a Alert) (string, string) {
	alertName := Normalize(a.Labels["alertname"])
	return alertName, a.Labels["instance"]
}
func Normalize(name string) string {
	switch name {
	case "node_disk_utilization_rate":
		return "磁盘使用率过高"
	case "node_memory_utilization_rat":
		return "内存使用率过高"
	}
	return name
	// todo 根据alertname做返回和召回，不要全部返回
}
