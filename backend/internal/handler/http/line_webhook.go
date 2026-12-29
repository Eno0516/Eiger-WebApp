package http

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/rs/zerolog"

	circleuc "github.com/enoro/eiger-webapp/backend/internal/usecase/circle"
	"github.com/enoro/eiger-webapp/backend/pkg/apperrors"
	"github.com/enoro/eiger-webapp/backend/pkg/linemsg"
)

// LineApprover は、LINE のボタンからの承認を行うユースケース。
type LineApprover interface {
	Execute(ctx context.Context, in circleuc.ApproveFromLineInput) (*circleuc.ApproveFromLineOutput, error)
}

// LineGroupLinker は、グループの中の「連携」で、サークルと LINE グループを紐づけるユースケース。
type LineGroupLinker interface {
	Execute(ctx context.Context, in circleuc.LinkLineGroupInput) (*circleuc.LinkLineGroupOutput, error)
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
			Type    string `json:"type"`
			UserID  string `json:"userId"`
			GroupID string `json:"groupId"`
		} `json:"source"`
		Message struct {
			Type string `json:"type"`
			Text string `json:"text"`
		} `json:"message"`
		Postback struct {
			Data string `json:"data"`
		} `json:"postback"`
	} `json:"events"`
}

// NewLineWebhookHandler は LINE Messaging API の Webhook を受けるハンドラ（POST /webhook）。
// 署名（X-Line-Signature）が正しいリクエストだけを処理する。
// LINE には、処理の成否にかかわらず 200 を返す（失敗は、押した人への返信で伝える）。
func NewLineWebhookHandler(channelSecret string, approver LineApprover, linker LineGroupLinker, replier LineReplier, log zerolog.Logger) http.Handler {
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
			if ev.Type == "message" {
				handleGroupMessage(r.Context(), linker, replier, log, ev.ReplyToken, ev.Source.Type, ev.Source.UserID, ev.Source.GroupID, ev.Message.Type, ev.Message.Text)
				continue
			}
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
			if err != nil && apperrors.HTTPStatusCode(err) >= 500 {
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

// approvalReply は、承認の結果を押した人に伝える文面。内部のエラー文は載せない。
func approvalReply(out *circleuc.ApproveFromLineOutput, err error) string {
	switch {
	case err == nil:
		return fmt.Sprintf("%s さんを「%s」のメンバーとして承認しました。", out.ApplicantName, out.CircleName)
	case errors.Is(err, circleuc.ErrAlreadyHandled):
		return "この申請は、すでに処理されています。"
	case apperrors.HTTPStatusCode(err) == http.StatusForbidden:
		return "承認できるのは、そのサークルの admin だけです。"
	case apperrors.HTTPStatusCode(err) == http.StatusNotFound:
		return "対象の申請が見つかりませんでした。"
	default:
		return "承認に失敗しました。しばらくしてからもう一度お試しください。"
	}
}

// handleGroupMessage は、グループの中の「連携」「連携 サークル名」だけに反応する。ほかの会話には、何もしない(返信もしない)。
func handleGroupMessage(ctx context.Context, linker LineGroupLinker, replier LineReplier, log zerolog.Logger, replyToken, sourceType, userID, groupID, messageType, text string) {
	if sourceType != "group" || groupID == "" || userID == "" || messageType != "text" {
		return
	}
	circleName, ok := parseLinkCommand(text)
	if !ok {
		return
	}
	out, err := linker.Execute(ctx, circleuc.LinkLineGroupInput{ActorLineUserID: userID, GroupID: groupID, CircleName: circleName})
	if err != nil && apperrors.HTTPStatusCode(err) >= 500 {
		log.Error().Err(err).Msg("line webhook: link group failed")
	}
	if replyToken == "" {
		return
	}
	if rerr := replier.Reply(ctx, replyToken, linemsg.Text(linkReply(out, err))); rerr != nil {
		log.Warn().Err(rerr).Msg("line webhook: reply failed")
	}
}

// parseLinkCommand は、「連携」または「連携 サークル名」(半角・全角の空白どちらでも)なら、サークル名(なければ空)を返す。
// 「連携の件」のように、「連携」のあとに空白なしで続く文は、コマンドとみなさない。
func parseLinkCommand(text string) (circleName string, ok bool) {
	t := strings.TrimSpace(strings.ReplaceAll(text, "\u3000", " "))
	if t == "連携" {
		return "", true
	}
	if rest, found := strings.CutPrefix(t, "連携 "); found {
		return strings.TrimSpace(rest), true
	}
	return "", false
}

// linkReply は、連携の結果をグループに伝える文面。内部のエラー文は載せない。
func linkReply(out *circleuc.LinkLineGroupOutput, err error) string {
	switch {
	case err == nil:
		return fmt.Sprintf("このグループを「%s」と連携しました。", out.CircleName)
	case apperrors.HTTPStatusCode(err) == http.StatusForbidden:
		return "連携できるのは、サークルの admin だけです。"
	case apperrors.HTTPStatusCode(err) == http.StatusNotFound:
		return "あなたが admin のサークルの中に、その名前のサークルが見つかりませんでした。"
	case apperrors.HTTPStatusCode(err) == http.StatusBadRequest:
		return "admin のサークルが複数あります。「連携 サークル名」と送ってください。"
	case apperrors.HTTPStatusCode(err) == http.StatusConflict:
		return "このグループは、すでに別のサークルに連携されています。"
	default:
		return "連携に失敗しました。しばらくしてからもう一度お試しください。"
	}
}
