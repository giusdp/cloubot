package bot

import (
	"fmt"
	"log/slog"
	"testing"

	tgbot "github.com/go-telegram/bot"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newTestMembers(t *testing.T, statuses map[string]string) (*Members, *fakeTelegram) {
	t.Helper()
	fake, srv := newFakeTelegram(t)
	fake.members = statuses
	b, err := newBot(testToken, testMiniAppURL, slog.New(slog.DiscardHandler), tgbot.WithServerURL(srv.URL))
	require.NoError(t, err)
	return b.Members(testChatID), fake
}

func TestIsMember(t *testing.T) {
	tests := []struct {
		name   string
		member string
		want   bool
	}{
		{"creator", `{"status":"creator","user":{"id":1}}`, true},
		{"administrator", `{"status":"administrator","user":{"id":1}}`, true},
		{"member", `{"status":"member","user":{"id":1}}`, true},
		{"restricted but in the group", `{"status":"restricted","user":{"id":1},"is_member":true}`, true},
		{"restricted and gone", `{"status":"restricted","user":{"id":1},"is_member":false}`, false},
		{"left", `{"status":"left","user":{"id":1}}`, false},
		{"banned", `{"status":"kicked","user":{"id":1}}`, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			members, _ := newTestMembers(t, map[string]string{"1": tt.member})

			got, err := members.IsMember(t.Context(), 1)

			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestIsMemberCachesAnswers(t *testing.T) {
	members, fake := newTestMembers(t, map[string]string{"3": `{"status":"member","user":{"id":3}}`})

	for range 3 {
		ok, err := members.IsMember(t.Context(), 3)
		require.NoError(t, err)
		assert.True(t, ok)
	}

	calls := fake.recorded()
	require.Len(t, calls, 1)
	assert.Equal(t, fmt.Sprint(testChatID), calls[0].form.Get("chat_id"))
}

func TestIsMemberFallsBackToLastAnswerWhenTelegramFails(t *testing.T) {
	members, fake := newTestMembers(t, nil)
	members.cache[3] = membership{member: true}
	fake.down = true

	for range 3 {
		got, err := members.IsMember(t.Context(), 3)
		require.NoError(t, err)
		assert.True(t, got)
	}

	assert.Len(t, fake.recorded(), 1)
}

func TestIsMemberFailsWithoutAnEarlierAnswer(t *testing.T) {
	members, fake := newTestMembers(t, nil)
	fake.down = true

	_, err := members.IsMember(t.Context(), 3)

	require.Error(t, err)
}
