package telegram

import (
	"testing"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"

	"github.com/dikyayodihamzah/expense-tracer/internal/model"
)

func TestPersonOf_And_ViewOf(t *testing.T) {
	tc := &Controller{wifeUserID: 42}
	if got := tc.personOf(&tgbotapi.User{ID: 42}); got != model.PersonWife {
		t.Errorf("wife = %q", got)
	}
	if got := tc.personOf(&tgbotapi.User{ID: 7}); got != model.PersonDiky {
		t.Errorf("other = %q", got)
	}
	if got := (&Controller{}).personOf(&tgbotapi.User{ID: 42}); got != model.PersonDiky {
		t.Errorf("unset WIFE_USER_ID must make everyone Diky, got %q", got)
	}

	msg := &tgbotapi.Message{Text: "/today me", From: &tgbotapi.User{ID: 42},
		Entities: []tgbotapi.MessageEntity{{Type: "bot_command", Offset: 0, Length: 6}}}
	if got := tc.viewOf(msg); got != model.PersonWife {
		t.Errorf("/today me = %q, want Wife", got)
	}
	msg.Text = "/today"
	if got := tc.viewOf(msg); got != "" {
		t.Errorf("/today = %q, want household view", got)
	}
}
