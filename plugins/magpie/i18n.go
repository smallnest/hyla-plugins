package main

import "strings"

type cardMessages struct {
	Title   string
	Calls   string
	Cost    string
	Tokens  string
	Latest  string
	Session string
	Down    string
	Refresh string
}

var (
	enMessages = cardMessages{
		Title:   "Magpie",
		Calls:   "Calls today",
		Cost:    "Cost",
		Tokens:  "Tokens",
		Latest:  "Latest call",
		Session: "This conversation",
		Down:    "Magpie is not running",
		Refresh: "Refresh",
	}
	zhHansMessages = cardMessages{
		Title:   "Magpie",
		Calls:   "今日调用",
		Cost:    "费用",
		Tokens:  "Token",
		Latest:  "最近调用",
		Session: "本对话",
		Down:    "Magpie 未运行",
		Refresh: "刷新",
	}
	jaMessages = cardMessages{
		Title:   "Magpie",
		Calls:   "今日の呼び出し",
		Cost:    "コスト",
		Tokens:  "トークン",
		Latest:  "最新の呼び出し",
		Session: "この会話",
		Down:    "Magpie は動作していません",
		Refresh: "更新",
	}
)

func messagesFor(locale string) cardMessages {
	norm := strings.ToLower(strings.TrimSpace(strings.ReplaceAll(locale, "_", "-")))
	switch {
	case norm == "zh" || norm == "zh-cn" || norm == "zh-sg" || strings.HasPrefix(norm, "zh-hans"):
		return zhHansMessages
	case norm == "ja" || strings.HasPrefix(norm, "ja-"):
		return jaMessages
	default:
		return enMessages
	}
}
