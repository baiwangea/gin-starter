package telegram

import (
	"context"
	"path/filepath"
	"strings"
	"testing"

	"pocket-ledger/internal/store"
)

func TestSplitCommand(t *testing.T) {
	cmd, args := splitCommand("/记@pocket_bot 支出 18.50 餐饮 午餐")
	if cmd != "记" || args != "支出 18.50 餐饮 午餐" {
		t.Fatalf("命令解析不对：%q %q", cmd, args)
	}
	cmd, args = splitCommand("收入 100 工资")
	if cmd != "记" || args != "收入 100 工资" {
		t.Fatalf("裸句子应当成记账：%q %q", cmd, args)
	}
}

func TestReplyAddAndList(t *testing.T) {
	db, err := store.Open(filepath.Join(t.TempDir(), "ledger.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })

	reply := Reply(context.Background(), db, 42, 7, "/记 支出 18.50 餐饮 午餐")
	if !strings.Contains(reply, "无法记账") || !strings.Contains(reply, ">7<") {
		t.Fatalf("非授权聊天应被拒绝：%s", reply)
	}

	reply = Reply(context.Background(), db, 42, 42, "支出 18.50 餐饮 午餐")
	if !strings.Contains(reply, "已记下") || !strings.Contains(reply, "18.50") || !strings.Contains(reply, "<blockquote>") {
		t.Fatalf("记账回复不对：%s", reply)
	}

	reply = Reply(context.Background(), db, 0, 1, "/summary")
	if !strings.Contains(reply, "18.50") || !strings.Contains(reply, "餐饮") || !strings.Contains(reply, "占 ") {
		t.Fatalf("汇总应包含刚记的账：%s", reply)
	}

	reply = Reply(context.Background(), db, 0, 1, "/add 支出 1 餐饮 <午餐>")
	if strings.Contains(reply, "<午餐>") || !strings.Contains(reply, "&lt;午餐&gt;") {
		t.Fatalf("备注里的 < 必须转义，否则 Telegram 会拒收：%s", reply)
	}
}

func TestParseChatID(t *testing.T) {
	id, err := ParseChatID("")
	if err != nil || id != 0 {
		t.Fatalf("空 chat id 应表示不限制：%d %v", id, err)
	}
	if _, err := ParseChatID("abc"); err == nil {
		t.Fatal("非法 chat id 应该失败")
	}
}
