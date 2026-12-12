// Package line は、LINE Messaging API を使った通知の実装。
package line

import (
	"context"
	"fmt"
	"strings"

	"github.com/rs/zerolog"

	circleuc "github.com/enoro/eiger-webapp/backend/internal/usecase/circle"
	"github.com/enoro/eiger-webapp/backend/pkg/linemsg"
)

// Pusher は、LINE にメッセージを送る（linemsg.Client が満たす）。
type Pusher interface {
	Push(ctx context.Context, to string, messages ...linemsg.Message) error
}

// Notifier は circleuc.MemberNotifier を LINE の push で実装する。
// 送信の失敗はログに残すだけで、呼び出し側には返さない（通知は付随的なもの）。
type Notifier struct {
	pusher Pusher
	log    zerolog.Logger
}

func NewNotifier(pusher Pusher, log zerolog.Logger) *Notifier {
	return &Notifier{pusher: pusher, log: log}
}

var _ circleuc.MemberNotifier = (*Notifier)(nil)

func (n *Notifier) NotifyApplication(ctx context.Context, notice circleuc.ApplicationNotice) {
	body := fmt.Sprintf("%s さんが「%s」への参加を申請しました。", notice.ApplicantName, notice.CircleName)
	if detail := profileLine(notice); detail != "" {
		body += "\n" + detail
	}
	msg := linemsg.ApprovalRequest("参加申請が届きました", body, notice.CircleID, notice.ApplicantUserID)
	for _, to := range notice.AdminLineUserIDs {
		if err := n.pusher.Push(ctx, to, msg); err != nil {
			n.log.Warn().Err(err).Msg("line notify: push application failed")
		}
	}
}

func (n *Notifier) NotifyApproved(ctx context.Context, notice circleuc.ApprovalNotice) {
	msg := linemsg.Text(fmt.Sprintf("「%s」への参加が承認されました。", notice.CircleName))
	if err := n.pusher.Push(ctx, notice.ApplicantLineUserID, msg); err != nil {
		n.log.Warn().Err(err).Msg("line notify: push approval failed")
	}
}

// profileLine は、申請者のプロフィール（大学・学部・学年）を 1 行にまとめる。無ければ空。
func profileLine(n circleuc.ApplicationNotice) string {
	var parts []string
	if n.University != "" {
		parts = append(parts, n.University)
	}
	if n.Faculty != "" {
		parts = append(parts, n.Faculty)
	}
	if n.Grade > 0 {
		parts = append(parts, fmt.Sprintf("%d年", n.Grade))
	}
	return strings.Join(parts, " ")
}
