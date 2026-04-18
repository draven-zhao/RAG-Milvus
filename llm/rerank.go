package llm

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
)

func Rerank(query string, docs []string) ([]string, error) {
	apiKey := os.Getenv("OPENROUTER_APIKEY")
	url := "https://openrouter.ai/api/v1/chat/completions"
	prompt := fmt.Sprintf(`
请根据问题对以下内容按相关性排序：

问题：
%s

内容：
%v

只返回排序后的结果列表
`, query, docs)
	reqBody := ChatRequest{
		Model: "nvidia/nemotron-3-super-120b-a12b:free",
		Messages: []ChatMessage{
			{
				Role:    "user",
				Content: prompt,
			},
		},
		Reasoning: &Reasoning{
			Enabled: true,
		},
	}
	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("序列化请求体失败: %w", err)
	}
	// 创建HTTP请求
	client := &http.Client{}
	req, err := http.NewRequestWithContext(context.Background(), "POST", url, bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, fmt.Errorf("创建请求失败: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+apiKey)
	req.Header.Set("Content-Type", "application/json")
	// 发起请求
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("API 调用失败: %w", err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("读取响应失败: %w", err)
	}
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("API 返回错误状态码: %d, 响应: %s", resp.StatusCode, string(body))
	}
	var chatResp ChatResponse
	if err = json.Unmarshal(body, &chatResp); err != nil {
		return nil, fmt.Errorf("解析响应失败: %w", err)
	}
	// 检查API返回的错误
	if chatResp.Error != nil {
		return nil, fmt.Errorf("API 返回错误: %s", *chatResp.Error)
	}
	if len(chatResp.Choices) == 0 {
		return nil, fmt.Errorf("响应中无聊天结果")
	}
	return []string{chatResp.Choices[0].Message.Content}, nil
}
