package http

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"

	"github.com/rs/zerolog"

	circleuc "github.com/enoro/eiger-webapp/backend/internal/usecase/circle"
	"github.com/enoro/eiger-webapp/backend/pkg/apperrors"
	"github.com/enoro/eiger-webapp/backend/pkg/linemsg"
)

// LineApprover は、LINE のボタンからの承認を行うユースケース。
type LineApprover interface {
	Execute(ctx context.Context, in circleuc.ApproveFromLineInput) (*circleuc.ApproveFromLineOutput, error)
}

// LineReplier は、Webhook のイベントに返信する。
type LineReplier interface {
	Reply(ctx context.Context, replyToken string, messages ...linemsg.Message) error
}

const maxWebhookBody = 1 << 20

type lineWebhookPayload struct {
	Events []struct {
		Type       string `json:"type"`
		ReplyToken string `json:"replyToken"`
		Source     struct {
			UserID string `json:"userId"`
		} `json:"source"`
		Postback struct {
			Data string `json:"data"`
		} `json:"postback"`
	} `json:"events"`
}

// NewLineWebhookHandler は LINE Messaging API の Webhook を受けるハンドラ（POST /webhook）。
// 署名（X-Line-Signature）が正しいリクエストだけを処理する。
// LINE には、処理の成否にかかわらず 200 を返す（失敗は、押した人への返信で伝える）。
func NewLineWebhookHandler(channelSecret string, approver LineApprover, replier LineReplier, log zerolog.Logger) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /webhook", func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(io.LimitReader(r.Body, maxWebhookBody))
		if err != nil || !linemsg.VerifySignature(channelSecret, body, r.Header.Get("X-Line-Signature")) {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		var p lineWebhookPayload
		if err := json.Unmarshal(body, &p); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		for _, ev := range p.Events {
			if ev.Type != "postback" {
				continue
			}
			circleID, applicantID, ok := linemsg.ParseApprovalData(ev.Postback.Data)
			if !ok || ev.Source.UserID == "" {
				continue
			}
			out, err := approver.Execute(r.Context(), circleuc.ApproveFromLineInput{
				ActorLineUserID: ev.Source.UserID, CircleID: circleID, ApplicantUserID: applicantID,
			})
			if err != nil && isFailure(err) {
				log.Error().Err(err).Msg("line webhook: approve failed")
			}
			if ev.ReplyToken == "" {
				continue
			}
			if rerr := replier.Reply(r.Context(), ev.ReplyToken, linemsg.Text(approvalReply(out, err))); rerr != nil {
				log.Warn().Err(rerr).Msg("line webhook: reply failed")
			}
		}
		w.WriteHeader(http.StatusOK)
	})
	return mux
}

// isFailure は、利用者の操作が原因ではない失敗(異常・想定外)かを返す。
func isFailure(err error) bool {
	kind := apperrors.KindOf(err)
	return kind == apperrors.KindInternal || kind == apperrors.KindUnknown
}

// approvalReply は、承認の結果を押した人に伝える文面。内部のエラー文は載せない。
func approvalReply(out *circleuc.ApproveFromLineOutput, err error) string {
	switch {
	case err == nil:
		return fmt.Sprintf("%s さんを「%s」のメンバーとして承認しました。", out.ApplicantName, out.CircleName)
	case errors.Is(err, circleuc.ErrAlreadyHandled):
		return "この申請は、すでに処理されています。"
	case apperrors.KindOf(err) == apperrors.KindForbidden:
		return "承認できるのは、そのサークルの admin だけです。"
	case apperrors.KindOf(err) == apperrors.KindNotFound:
		return "対象の申請が見つかりませんでした。"
	default:
		return "承認に失敗しました。しばらくしてからもう一度お試しください。"
	}
}
