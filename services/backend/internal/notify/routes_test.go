package notify

import "testing"

func TestMergeKeepsTokenWhenEmpty(t *testing.T) {
	current := Config{TelegramToken: "123:abc", TelegramChatID: "42"}
	next, err := merge(current, PublicConfig{TelegramChatID: "42", NtfyURL: "https://ntfy.sh/x"})
	if err != nil || next.TelegramToken != "123:abc" || next.NtfyURL != "https://ntfy.sh/x" {
		t.Fatalf("merge = %+v, %v", next, err)
	}
	cleared, _ := merge(current, PublicConfig{ClearTelegram: true})
	if cleared.TelegramToken != "" || cleared.TelegramChatID != "" {
		t.Fatal("ClearTelegram deve apagar token e chat")
	}
	for _, bad := range []PublicConfig{{NtfyURL: "ftp://x"}, {TelegramToken: "semdoispontos"}, {TelegramChatID: "abc"}, {AlertDailyUsageMB: -1}} {
		if _, err := merge(current, bad); err == nil {
			t.Errorf("esperava erro para %+v", bad)
		}
	}
	if (Config{TelegramToken: "1:x"}).Public().TelegramToken != "" {
		t.Fatal("token nunca pode ir para o painel")
	}
}
