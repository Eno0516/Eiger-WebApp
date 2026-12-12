package linemsg_test

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/enoro/eiger-webapp/backend/pkg/linemsg"
)

func sign(secret string, body []byte) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(body)
	return base64.StdEncoding.EncodeToString(mac.Sum(nil))
}

func TestClient(t *testing.T) {
	t.Run("Push は、宛先とメッセージを、アクセストークンつきで push API に送る", func(t *testing.T) {
		// Arrange
		var gotPath, gotAuth string
		var gotBody map[string]any
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			gotPath = r.URL.Path
			gotAuth = r.Header.Get("Authorization")
			b, _ := io.ReadAll(r.Body)
			_ = json.Unmarshal(b, &gotBody)
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte("{}"))
		}))
		defer srv.Close()
		c := linemsg.NewClientWithBaseURL("token-1", srv.URL)

		// Act
		err := c.Push(context.Background(), "U-admin", linemsg.Text("こんにちは"))

		// Assert
		require.NoError(t, err)
		assert.Equal(t, "/v2/bot/message/push", gotPath)
		assert.Equal(t, "Bearer token-1", gotAuth)
		assert.Equal(t, "U-admin", gotBody["to"])
		msgs := gotBody["messages"].([]any)
		require.Len(t, msgs, 1)
		assert.Equal(t, "text", msgs[0].(map[string]any)["type"])
		assert.Equal(t, "こんにちは", msgs[0].(map[string]any)["text"])
	})

	t.Run("Reply は、返信トークンを指定して reply API に送る", func(t *testing.T) {
		// Arrange
		var gotPath string
		var gotBody map[string]any
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			gotPath = r.URL.Path
			b, _ := io.ReadAll(r.Body)
			_ = json.Unmarshal(b, &gotBody)
			_, _ = w.Write([]byte("{}"))
		}))
		defer srv.Close()
		c := linemsg.NewClientWithBaseURL("t", srv.URL)

		// Act
		err := c.Reply(context.Background(), "reply-token", linemsg.Text("承認しました"))

		// Assert
		require.NoError(t, err)
		assert.Equal(t, "/v2/bot/message/reply", gotPath)
		assert.Equal(t, "reply-token", gotBody["replyToken"])
	})

	t.Run("LINE がエラーを返したら、ステータスと内容を含むエラーにする（トークンは含めない）", func(t *testing.T) {
		// Arrange
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"message":"The user hasn't added the LINE Official Account as a friend"}`))
		}))
		defer srv.Close()
		c := linemsg.NewClientWithBaseURL("secret-token", srv.URL)

		// Act
		err := c.Push(context.Background(), "U1", linemsg.Text("x"))

		// Assert
		require.Error(t, err)
		assert.Contains(t, err.Error(), "400")
		assert.Contains(t, err.Error(), "friend")
		assert.NotContains(t, err.Error(), "secret-token")
	})
}

func TestVerifySignature(t *testing.T) {
	body := []byte(`{"events":[]}`)

	t.Run("チャネルシークレットで署名した値なら、検証に通る", func(t *testing.T) {
		assert.True(t, linemsg.VerifySignature("secret", body, sign("secret", body)))
	})

	t.Run("別のシークレットで署名した値は、通らない", func(t *testing.T) {
		assert.False(t, linemsg.VerifySignature("secret", body, sign("other", body)))
	})

	t.Run("本文が書き換えられていたら、通らない", func(t *testing.T) {
		assert.False(t, linemsg.VerifySignature("secret", []byte(`{"events":[1]}`), sign("secret", body)))
	})

	t.Run("署名が空・壊れていたら、通らない", func(t *testing.T) {
		assert.False(t, linemsg.VerifySignature("secret", body, ""))
		assert.False(t, linemsg.VerifySignature("secret", body, "not-base64!!"))
	})

	t.Run("シークレットが未設定のときは、空のシークレットで作った署名でも通さない", func(t *testing.T) {
		assert.False(t, linemsg.VerifySignature("", body, sign("", body)))
	})
}

func TestApprovalData(t *testing.T) {
	t.Run("承認ボタンのデータは、サークルと申請者を取り出せる", func(t *testing.T) {
		data := linemsg.ApprovalData("circle-1", "user-1")

		circleID, userID, ok := linemsg.ParseApprovalData(data)

		assert.True(t, ok)
		assert.Equal(t, "circle-1", circleID)
		assert.Equal(t, "user-1", userID)
	})

	t.Run("承認以外の操作や、欠けたデータは、承認として扱わない", func(t *testing.T) {
		_, _, ok := linemsg.ParseApprovalData("action=delete&circle_id=c&user_id=u")
		assert.False(t, ok)
		_, _, ok = linemsg.ParseApprovalData("action=approve&circle_id=c")
		assert.False(t, ok)
		_, _, ok = linemsg.ParseApprovalData("%%%")
		assert.False(t, ok)
	})
}

func TestApprovalRequest(t *testing.T) {
	t.Run("承認ボタンつきのメッセージは、ボタンを押すと承認のデータが postback で届く", func(t *testing.T) {
		msg := linemsg.ApprovalRequest("代替テキスト", "本文", "circle-1", "user-1")

		b, err := json.Marshal(msg)
		require.NoError(t, err)
		var got struct {
			Type     string `json:"type"`
			AltText  string `json:"altText"`
			Template struct {
				Type    string `json:"type"`
				Text    string `json:"text"`
				Actions []struct {
					Type  string `json:"type"`
					Label string `json:"label"`
					Data  string `json:"data"`
				} `json:"actions"`
			} `json:"template"`
		}
		require.NoError(t, json.Unmarshal(b, &got))
		assert.Equal(t, "template", got.Type)
		assert.Equal(t, "buttons", got.Template.Type)
		require.Len(t, got.Template.Actions, 1)
		assert.Equal(t, "postback", got.Template.Actions[0].Type)
		assert.Equal(t, "承認する", got.Template.Actions[0].Label)
		circleID, userID, ok := linemsg.ParseApprovalData(got.Template.Actions[0].Data)
		assert.True(t, ok)
		assert.Equal(t, "circle-1", circleID)
		assert.Equal(t, "user-1", userID)
	})

	t.Run("本文が長すぎるときは、LINE の上限（160 文字）に収める", func(t *testing.T) {
		long := strings.Repeat("あ", 300)

		msg := linemsg.ApprovalRequest("alt", long, "c", "u")

		b, _ := json.Marshal(msg)
		var got struct {
			Template struct {
				Text string `json:"text"`
			} `json:"template"`
		}
		require.NoError(t, json.Unmarshal(b, &got))
		assert.LessOrEqual(t, utf8.RuneCountInString(got.Template.Text), 160)
	})
}
