package bot

import (
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path"
	"strings"
	"sync"
	"testing"

	tgbot "github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	testToken      = "1:test-token"
	testMiniAppURL = "https://t.me/clouga_bot/dashboard"
	testChatID     = -100123
	testMessageID  = 42
)

type apiCall struct {
	method string
	form   url.Values
}

type fakeTelegram struct {
	mu      sync.Mutex
	calls   []apiCall
	members map[string]string
	down    bool
}

func newFakeTelegram(t *testing.T) (*fakeTelegram, *httptest.Server) {
	t.Helper()
	f := &fakeTelegram{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseMultipartForm(1 << 20)
		method := path.Base(r.URL.Path)

		var body string
		switch method {
		case "getMe":
			body = `{"ok":true,"result":{"id":1,"is_bot":true,"first_name":"cloubot","username":"clouga_bot"}}`
		case "sendMessage":
			body = fmt.Sprintf(`{"ok":true,"result":{"message_id":%d,"date":0,"chat":{"id":%s,"type":"supergroup"}}}`,
				testMessageID, r.FormValue("chat_id"))
		case "pinChatMessage":
			body = `{"ok":true,"result":true}`
		case "getChatMember":
			f.mu.Lock()
			member, down := f.members[r.FormValue("user_id")], f.down
			f.mu.Unlock()
			if down {
				body = `{"ok":false,"error_code":502,"description":"Bad Gateway"}`
			} else {
				body = `{"ok":true,"result":` + member + `}`
			}
		default:
			t.Errorf("unexpected Telegram API call %q", method)
			body = `{"ok":false,"error_code":404,"description":"Not Found"}`
		}

		if method != "getMe" {
			f.mu.Lock()
			f.calls = append(f.calls, apiCall{method: method, form: r.Form})
			f.mu.Unlock()
		}

		_, err := io.WriteString(w, body)
		assert.NoError(t, err)
	}))
	t.Cleanup(srv.Close)
	return f, srv
}

func (f *fakeTelegram) recorded() []apiCall {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.calls
}

func textUpdate(text string) *models.Update {
	msg := &models.Message{
		ID:   1,
		Chat: models.Chat{ID: testChatID, Type: models.ChatTypeSupergroup},
		Text: text,
	}
	if strings.HasPrefix(text, "/") {
		cmd, _, _ := strings.Cut(text, " ")
		msg.Entities = []models.MessageEntity{{Type: models.MessageEntityTypeBotCommand, Offset: 0, Length: len(cmd)}}
	}
	return &models.Update{ID: 1, Message: msg}
}

func TestDashboardCommand(t *testing.T) {
	tests := []struct {
		name          string
		text          string
		wantDashboard bool
	}{
		{"plain command", "/dashboard", true},
		{"command addressed to this bot", "/dashboard@clouga_bot", true},
		{"command addressed to another bot", "/dashboard@other_bot", false},
		{"plain text is ignored", "hello", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fake, srv := newFakeTelegram(t)
			b, err := newBot(testToken, testMiniAppURL, slog.New(slog.DiscardHandler),
				tgbot.WithServerURL(srv.URL),
				tgbot.WithNotAsyncHandlers(),
			)
			require.NoError(t, err)

			b.tg.ProcessUpdate(t.Context(), textUpdate(tt.text))

			calls := fake.recorded()
			if !tt.wantDashboard {
				assert.Empty(t, calls)
				return
			}

			require.Len(t, calls, 2)
			send, pin := calls[0], calls[1]

			assert.Equal(t, "sendMessage", send.method)
			assert.Equal(t, fmt.Sprint(testChatID), send.form.Get("chat_id"))
			assert.Equal(t, "📺 Cloubot Dashboard", send.form.Get("text"))
			var markup models.InlineKeyboardMarkup
			require.NoError(t, json.Unmarshal([]byte(send.form.Get("reply_markup")), &markup))
			assert.Equal(t, [][]models.InlineKeyboardButton{{{Text: "Open dashboard", URL: testMiniAppURL}}}, markup.InlineKeyboard)

			assert.Equal(t, "pinChatMessage", pin.method)
			assert.Equal(t, fmt.Sprint(testChatID), pin.form.Get("chat_id"))
			assert.Equal(t, fmt.Sprint(testMessageID), pin.form.Get("message_id"))
			assert.Equal(t, "true", pin.form.Get("disable_notification"))
		})
	}
}
