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

// 调用大模型生成最终答案
type ChatRequest struct {
	Model     string        `json:"model"`
	Messages  []ChatMessage `json:"messages"`
	Reasoning *Reasoning    `json:"reasoning,omitempty"`
}

// Reasoning定义推理配置
type Reasoning struct {
	Enabled bool `json:"enabled"`
}
type ChatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}
type ChatResponse struct {
	Choices []struct {
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
	} `json:"choices"`
	Error *string `json:"error,omitempty"`
}

func Generate(question, contextText string) (string, error) {
	apiKey := os.Getenv("OPENROUTER_APIKEY")
	url := "https://openrouter.ai/api/v1/chat/completions"
	if apiKey == "" {
		return "", fmt.Errorf("OPENROUTER_API_KEY 环境变量未设置")
	}
	// 构建提示词
	prompt := fmt.Sprintf(`你是一个专业助手，请基于以下知识回答问题：
知识：
%s

问题：
%s

请给出清晰，准确的回答`, contextText, question)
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
		return "", fmt.Errorf("序列化请求体失败: %w", err)
	}
	// 创建HTTP请求
	client := &http.Client{}
	req, err := http.NewRequestWithContext(context.Background(), "POST", url, bytes.NewBuffer(jsonData))
	if err != nil {
		return "", fmt.Errorf("创建请求失败: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+apiKey)
	req.Header.Set("Content-Type", "application/json")
	// 发起请求
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("API 调用失败: %w", err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("读取响应失败: %w", err)
	}
	if resp.StatusCode != 200 {
		return "", fmt.Errorf("API 返回错误状态码: %d, 响应: %s", resp.StatusCode, string(body))
	}
	var chatResp ChatResponse
	if err = json.Unmarshal(body, &chatResp); err != nil {
		return "", fmt.Errorf("解析响应失败: %w", err)
	}
	// 检查API返回的错误
	if chatResp.Error != nil {
		return "", fmt.Errorf("API 返回错误: %s", *chatResp.Error)
	}
	if len(chatResp.Choices) == 0 {
		return "", fmt.Errorf("响应中无聊天结果")
	}
	return chatResp.Choices[0].Message.Content, nil
}
