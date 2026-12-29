package http_test

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/rs/zerolog"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	httphandler "github.com/enoro/eiger-webapp/backend/internal/handler/http"
	circleuc "github.com/enoro/eiger-webapp/backend/internal/usecase/circle"
	"github.com/enoro/eiger-webapp/backend/pkg/apperrors"
	"github.com/enoro/eiger-webapp/backend/pkg/linemsg"
)

const webhookSecret = "channel-secret"

type fakeApprover struct {
	inputs []circleuc.ApproveFromLineInput
	out    *circleuc.ApproveFromLineOutput
	err    error
}

func (f *fakeApprover) Execute(_ context.Context, in circleuc.ApproveFromLineInput) (*circleuc.ApproveFromLineOutput, error) {
	f.inputs = append(f.inputs, in)
	return f.out, f.err
}

type fakeReplier struct {
	tokens []string
	texts  []string
}

func (f *fakeReplier) Reply(_ context.Context, token string, msgs ...linemsg.Message) error {
	f.tokens = append(f.tokens, token)
	for _, m := range msgs {
		f.texts = append(f.texts, m["text"].(string))
	}
	return nil
}

func sign(body string) string {
	h := hmac.New(sha256.New, []byte(webhookSecret))
	h.Write([]byte(body))
	return base64.StdEncoding.EncodeToString(h.Sum(nil))
}

func postbackBody(userID, data string) string {
	return `{"events":[{"type":"postback","replyToken":"rt-1","source":{"userId":"` + userID + `"},"postback":{"data":"` + data + `"}}]}`
}

func postWebhook(h http.Handler, body, signature string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodPost, "/webhook", strings.NewReader(body))
	if signature != "" {
		req.Header.Set("X-Line-Signature", signature)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestLineWebhook(t *testing.T) {
	data := linemsg.ApprovalData("c1", "u1")

	t.Run("正常系", func(t *testing.T) {
		t.Run("承認ボタンが押されたら、押した人の LINE ID と対象を渡して承認し、結果を返信する", func(t *testing.T) {
			// Arrange
			approver := &fakeApprover{out: &circleuc.ApproveFromLineOutput{CircleName: "テニス部", ApplicantName: "たろう"}}
			replier := &fakeReplier{}
			h := httphandler.NewLineWebhookHandler(webhookSecret, approver, &fakeLinker{}, replier, zerolog.Nop())
			body := postbackBody("U-admin", data)

			// Act
			rec := postWebhook(h, body, sign(body))

			// Assert
			assert.Equal(t, http.StatusOK, rec.Code)
			require.Len(t, approver.inputs, 1)
			assert.Equal(t, circleuc.ApproveFromLineInput{ActorLineUserID: "U-admin", CircleID: "c1", ApplicantUserID: "u1"}, approver.inputs[0])
			assert.Equal(t, []string{"rt-1"}, replier.tokens)
			assert.Contains(t, replier.texts[0], "たろう")
			assert.Contains(t, replier.texts[0], "テニス部")
		})

		t.Run("承認ボタン以外のイベント（友だち追加など）は、何もせず 200 を返す", func(t *testing.T) {
			// Arrange
			approver := &fakeApprover{}
			h := httphandler.NewLineWebhookHandler(webhookSecret, approver, &fakeLinker{}, &fakeReplier{}, zerolog.Nop())
			body := `{"events":[{"type":"follow","replyToken":"rt","source":{"userId":"U"}}]}`

			// Act
			rec := postWebhook(h, body, sign(body))

			// Assert
			assert.Equal(t, http.StatusOK, rec.Code)
			assert.Empty(t, approver.inputs)
		})
	})

	t.Run("異常系", func(t *testing.T) {
		t.Run("署名が正しくないリクエストは 401 で、承認しない", func(t *testing.T) {
			// Arrange
			approver := &fakeApprover{}
			h := httphandler.NewLineWebhookHandler(webhookSecret, approver, &fakeLinker{}, &fakeReplier{}, zerolog.Nop())

			// Act
			rec := postWebhook(h, postbackBody("U-admin", data), "wrong-signature")

			// Assert
			assert.Equal(t, http.StatusUnauthorized, rec.Code)
			assert.Empty(t, approver.inputs)
		})

		t.Run("署名がないリクエストは 401 で、承認しない", func(t *testing.T) {
			// Arrange
			approver := &fakeApprover{}
			h := httphandler.NewLineWebhookHandler(webhookSecret, approver, &fakeLinker{}, &fakeReplier{}, zerolog.Nop())

			// Act
			rec := postWebhook(h, postbackBody("U-admin", data), "")

			// Assert
			assert.Equal(t, http.StatusUnauthorized, rec.Code)
			assert.Empty(t, approver.inputs)
		})

		t.Run("admin でない人が押したら、承認できない旨を返信する（200）", func(t *testing.T) {
			// Arrange
			approver := &fakeApprover{err: apperrors.NewForbidden("only circle admins can approve", nil)}
			replier := &fakeReplier{}
			h := httphandler.NewLineWebhookHandler(webhookSecret, approver, &fakeLinker{}, replier, zerolog.Nop())
			body := postbackBody("U-stranger", data)

			// Act
			rec := postWebhook(h, body, sign(body))

			// Assert
			assert.Equal(t, http.StatusOK, rec.Code)
			require.Len(t, replier.texts, 1)
			assert.Contains(t, replier.texts[0], "admin")
		})

		t.Run("すでに承認済みなら、その旨を返信する（200）", func(t *testing.T) {
			// Arrange
			approver := &fakeApprover{err: circleuc.ErrAlreadyHandled}
			replier := &fakeReplier{}
			h := httphandler.NewLineWebhookHandler(webhookSecret, approver, &fakeLinker{}, replier, zerolog.Nop())
			body := postbackBody("U-admin", data)

			// Act
			rec := postWebhook(h, body, sign(body))

			// Assert
			assert.Equal(t, http.StatusOK, rec.Code)
			require.Len(t, replier.texts, 1)
			assert.Contains(t, replier.texts[0], "すでに")
		})

		t.Run("想定外のエラーでも 200 を返し、内部のエラー文は返信に含めない", func(t *testing.T) {
			// Arrange
			approver := &fakeApprover{err: apperrors.NewInternal("db", assert.AnError)}
			replier := &fakeReplier{}
			h := httphandler.NewLineWebhookHandler(webhookSecret, approver, &fakeLinker{}, replier, zerolog.Nop())
			body := postbackBody("U-admin", data)

			// Act
			rec := postWebhook(h, body, sign(body))

			// Assert
			assert.Equal(t, http.StatusOK, rec.Code)
			require.Len(t, replier.texts, 1)
			assert.NotContains(t, replier.texts[0], assert.AnError.Error())
		})
	})
}

type fakeLinker struct {
	inputs []circleuc.LinkLineGroupInput
	out    *circleuc.LinkLineGroupOutput
	err    error
}

func (f *fakeLinker) Execute(_ context.Context, in circleuc.LinkLineGroupInput) (*circleuc.LinkLineGroupOutput, error) {
	f.inputs = append(f.inputs, in)
	return f.out, f.err
}

func groupMessageBody(sourceType, userID, text string) string {
	return `{"events":[{"type":"message","replyToken":"rt-2","source":{"type":"` + sourceType + `","userId":"` + userID + `","groupId":"G1"},"message":{"type":"text","text":"` + text + `"}}]}`
}

// グループの中で「連携」と送ると、そのサークルと LINE グループが紐づく。
func TestLineWebhook_グループの連携(t *testing.T) {
	run := func(linker *fakeLinker, body string) (*fakeReplier, int) {
		replier := &fakeReplier{}
		h := httphandler.NewLineWebhookHandler(webhookSecret, &fakeApprover{}, linker, replier, zerolog.Nop())
		return replier, postWebhook(h, body, sign(body)).Code
	}

	t.Run("正常系", func(t *testing.T) {
		t.Run("グループで「連携」と送ると、送った人の LINE ID とグループ ID で連携し、サークル名を返信する", func(t *testing.T) {
			linker := &fakeLinker{out: &circleuc.LinkLineGroupOutput{CircleID: "c1", CircleName: "テニス部"}}
			replier, code := run(linker, groupMessageBody("group", "U-admin", "連携"))

			assert.Equal(t, http.StatusOK, code)
			assert.Equal(t, []circleuc.LinkLineGroupInput{{ActorLineUserID: "U-admin", GroupID: "G1"}}, linker.inputs)
			assert.Equal(t, []string{"rt-2"}, replier.tokens)
			assert.Contains(t, replier.texts[0], "テニス部")
		})

		t.Run("「連携 サークル名」(半角・全角どちらの空白でも)で、サークル名を渡す", func(t *testing.T) {
			for _, text := range []string{"連携 軽音部", "連携　軽音部", " 連携  軽音部 "} {
				linker := &fakeLinker{out: &circleuc.LinkLineGroupOutput{CircleName: "軽音部"}}
				run(linker, groupMessageBody("group", "U-admin", text))
				require.Len(t, linker.inputs, 1, text)
				assert.Equal(t, "軽音部", linker.inputs[0].CircleName, text)
			}
		})

		t.Run("複数人のトークルーム(room)では、連携しない", func(t *testing.T) {
			linker := &fakeLinker{}
			run(linker, groupMessageBody("room", "U-admin", "連携"))
			assert.Empty(t, linker.inputs)
		})
	})

	t.Run("無視するメッセージ", func(t *testing.T) {
		t.Run("個人のトークで「連携」と送られても、何もしない(グループが特定できないため)", func(t *testing.T) {
			linker := &fakeLinker{}
			replier, code := run(linker, groupMessageBody("user", "U-admin", "連携"))
			assert.Equal(t, http.StatusOK, code)
			assert.Empty(t, linker.inputs)
			assert.Empty(t, replier.texts)
		})

		t.Run("ふつうの会話や、「連携」で始まるだけの文は、何もしない(返信もしない)", func(t *testing.T) {
			for _, text := range []string{"こんにちは", "連携の件ですが", "連携します", "テニス部 連携"} {
				linker := &fakeLinker{}
				replier, _ := run(linker, groupMessageBody("group", "U-admin", text))
				assert.Empty(t, linker.inputs, text)
				assert.Empty(t, replier.texts, text)
			}
		})
	})

	t.Run("失敗したときの返信(内部のエラー文は載せない)", func(t *testing.T) {
		cases := map[string]struct {
			err  error
			want string
		}{
			"admin でない":   {apperrors.NewForbidden("secret-detail", nil), "admin だけ"},
			"名前が違う":       {apperrors.NewNotFound("secret-detail", nil), "見つかりませんでした"},
			"名前がない":       {apperrors.NewBadRequest("secret-detail", nil), "連携 サークル名"},
			"別のサークルに連携済み": {apperrors.NewConflict("secret-detail", nil), "すでに別のサークル"},
			"想定外":         {apperrors.NewInternal("secret-detail", nil), "しばらくしてから"},
		}
		for name, c := range cases {
			t.Run(name, func(t *testing.T) {
				replier, code := run(&fakeLinker{err: c.err}, groupMessageBody("group", "U-x", "連携"))
				assert.Equal(t, http.StatusOK, code)
				require.Len(t, replier.texts, 1)
				assert.Contains(t, replier.texts[0], c.want)
				assert.NotContains(t, replier.texts[0], "secret-detail")
			})
		}
	})

	t.Run("署名が正しくなければ、連携しない(401)", func(t *testing.T) {
		linker := &fakeLinker{}
		h := httphandler.NewLineWebhookHandler(webhookSecret, &fakeApprover{}, linker, &fakeReplier{}, zerolog.Nop())
		rec := postWebhook(h, groupMessageBody("group", "U-admin", "連携"), "wrong")
		assert.Equal(t, http.StatusUnauthorized, rec.Code)
		assert.Empty(t, linker.inputs)
	})
}
