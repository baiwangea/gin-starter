// Package telegram 是一个用长轮询收消息的 Telegram 机器人。
//
// 它和网页、/api 共用同一个 store，所以在聊天里记的账，刷新网页也能看到。
//
// 长轮询的意思是：程序主动一遍遍问 Telegram「有没有新消息」，
// 不用公网地址，也不用配置 HTTPS 回调。适合在自己电脑上学习。
// 没填 TELEGRAM_BOT_TOKEN 时，main 不会调用这里，网站照常启动。
package telegram

import (
	"context"
	"fmt"
	"log"

	"pocket-ledger/internal/store"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

// Run 连上 Telegram 并一直处理消息，直到 ctx 被取消。
// token 是 @BotFather 发的那串密钥，不要写进代码，放在 .env 里。
func Run(ctx context.Context, token, chatIDRaw string, pollTimeout int, db *store.SQLite) error {
	allowedChatID, err := ParseChatID(chatIDRaw)
	if err != nil {
		return err
	}

	// NewBotAPI 用 token 换一个可以发请求的客户端，并顺手调用 getMe 确认 token 有效。
	bot, err := tgbotapi.NewBotAPI(token)
	if err != nil {
		return fmt.Errorf("连接 Telegram 失败，检查 TELEGRAM_BOT_TOKEN：%w", err)
	}
	log.Printf("Telegram 机器人已启动：@%s", bot.Self.UserName)
	// 处理 /add 和把命令显示在输入框旁的菜单，是两件事。
	// 菜单要再调用一次 setMyCommands 告诉 Telegram。命令名只能是小写英文。
	if err := setCommandMenu(bot); err != nil {
		log.Printf("设置命令菜单失败：%v", err)
	} else {
		log.Printf("已登记命令菜单。重新打开聊天，点输入框左边的 / 菜单")
	}
	if allowedChatID == 0 {
		log.Printf("TELEGRAM_CHAT_ID 为空，任何聊天都能记账。建议在机器人里发送 /whoami 后填上")
	}

	// Offset 0 表示从还没确认过的更新开始。
	// Timeout 是这次请求最多等多少秒，对应 .env 的 TELEGRAM_POLL_TIMEOUT。
	if pollTimeout <= 0 {
		pollTimeout = 30
	}
	updatesConfig := tgbotapi.NewUpdate(0)
	updatesConfig.Timeout = pollTimeout
	updates := bot.GetUpdatesChan(updatesConfig)

	// ctx 结束时关掉接收。GetUpdatesChan 会跟着结束，下面的 for 才会退出。
	go func() {
		<-ctx.Done()
		bot.StopReceivingUpdates()
	}()

	for update := range updates {
		// 只处理普通文字消息。点按钮、发图片先不管，避免新手一下子碰到太多更新类型。
		if update.Message == nil || update.Message.Text == "" {
			continue
		}
		reply := Reply(ctx, db, allowedChatID, update.Message.Chat.ID, update.Message.Text)
		msg := tgbotapi.NewMessage(update.Message.Chat.ID, reply)
		// ModeHTML 才会把 <b>、<code>、<blockquote> 画成加粗、等宽和卡片。
		// 不设置的话，用户会看到标签原文。
		msg.ParseMode = tgbotapi.ModeHTML
		if _, err := bot.Send(msg); err != nil {
			log.Printf("发送 Telegram 回复失败：%v", err)
		}
	}
	return nil
}

// setCommandMenu 把命令登记成 Telegram 输入框旁边的菜单。
// Command 只能是小写英文字母、数字和下划线，所以菜单用 /add，不能用 /记。
// 聊天里直接发「/记 ...」或「支出 ...」仍然可以，那是 Reply 自己识别的。
func setCommandMenu(bot *tgbotapi.BotAPI) error {
	_, err := bot.Request(tgbotapi.NewSetMyCommands(
		tgbotapi.BotCommand{Command: "add", Description: "记一笔：/add 支出 18.50 餐饮 午餐"},
		tgbotapi.BotCommand{Command: "list", Description: "查看本月最近 5 笔"},
		tgbotapi.BotCommand{Command: "summary", Description: "查看本月收入、支出和结余"},
		tgbotapi.BotCommand{Command: "categories", Description: "查看收入和支出分类"},
		tgbotapi.BotCommand{Command: "whoami", Description: "查看自己的 chat id"},
		tgbotapi.BotCommand{Command: "help", Description: "查看全部用法"},
	))
	return err
}
