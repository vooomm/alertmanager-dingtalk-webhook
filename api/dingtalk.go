package api

import (
	"alertmanager-dingtalk-webhook/model"
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
)

// 发送到钉钉机器人
func SendToWechat(msg model.DingtalkMessage, webhookKey string) error {
	// 拼接url
	url := fmt.Sprintf("https://oapi.dingtalk.com/robot/send?access_token=%s", webhookKey)
	body, _ := json.Marshal(msg)

	resp, err := http.Post(url, "application/json", bytes.NewBuffer(body))
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("钉钉返回状态码: %d", resp.StatusCode)
	}
	return nil
}
