package model

import "time"

// Alertmanager 告警结构
type Alert struct {
	Status      string            `json:"status"`
	Labels      map[string]string `json:"labels"`
	Annotations map[string]string `json:"annotations"`
	StartsAt    time.Time         `json:"startsAt"`
	EndsAt      time.Time         `json:"endsAt"`
}

// Alertmanager Webhook 外层
type AlertWrapper struct {
	Alerts []Alert `json:"alerts"`
}

// 钉钉消息结构
type DingtalkText struct {
	Title string `json:"title"`
	Text  string `json:"text"`
}

// @结构体
type Atobject struct {
	atMobiles []string `json:"atMobiles"`
	atUserIds []string `json:"atUserIds"`
	isAtAll   bool     `json:"isAtAll"`
}

// 发送的消息结构
type DingtalkMessage struct {
	MsgType  string       `json:"msgtype"`
	Markdown DingtalkText `json:"markdown"`
	At       Atobject     `json:"at"`
}
