package event

import (
	"context"
	"time"

	"github.com/enoro/eiger-webapp/miniapps/event/backend/internal/domain"
	"github.com/enoro/eiger-webapp/miniapps/event/backend/internal/domain/entity"
	"github.com/enoro/eiger-webapp/miniapps/event/backend/internal/domain/repository"
	"github.com/enoro/eiger-webapp/miniapps/event/backend/internal/usecase/membership"
	"github.com/enoro/eiger-webapp/miniapps/event/backend/internal/usecase/port"
)

// ParticipantSummary は、管理者が見る、申込者 1 人分の内容。
type ParticipantSummary struct {
	UserID    string
	Nickname  string
	Status    entity.ParticipationStatus
	Answers   map[string][]string
	AppliedAt time.Time
}

type ListParticipantsInput struct {
	EventID  string
	MemberID string
}

type ListParticipantsUseCase struct {
	events         repository.EventRepository
	participations repository.ParticipationRepository
	members        membership.Directory
	nicknames      port.Nicknames
}

func NewListParticipants(events repository.EventRepository, participations repository.ParticipationRepository, members membership.Directory, nicknames port.Nicknames) *ListParticipantsUseCase {
	return &ListParticipantsUseCase{events: events, participations: participations, members: members, nicknames: nicknames}
}

// Execute は、イベントの申込者を、申し込んだ順に返す。見られるのは、そのイベントのサークルの管理者のみ。
func (uc *ListParticipantsUseCase) Execute(ctx context.Context, in ListParticipantsInput) ([]ParticipantSummary, error) {
	e, err := uc.events.FindByID(ctx, in.EventID)
	if err != nil {
		return nil, err
	}
	if err := membership.RequireAdmin(ctx, uc.members, e.CircleID, in.MemberID); err != nil {
		return nil, err
	}
	all, err := uc.participations.ListByEvent(ctx, e.ID)
	if err != nil {
		return nil, err
	}
	ids := make([]string, 0, len(all))
	for _, p := range all {
		ids = append(ids, p.UserID)
	}
	names, err := uc.nicknames.DisplayNames(ctx, ids)
	if err != nil {
		return nil, err
	}
	out := make([]ParticipantSummary, 0, len(all))
	for _, p := range all {
		name := names[p.UserID]
		if name == "" {
			name = "名前未設定"
		}
		out = append(out, ParticipantSummary{UserID: p.UserID, Nickname: name, Status: p.Status, Answers: p.Answers, AppliedAt: p.CreatedAt})
	}
	return out, nil
}

type DecideParticipantsInput struct {
	EventID  string
	MemberID string
	UserIDs  []string
	Status   entity.ParticipationStatus
}

type DecideParticipantsUseCase struct {
	events         repository.EventRepository
	participations repository.ParticipationRepository
	members        membership.Directory
	clock          port.Clock
	messenger      port.Messenger
}

// messenger が nil の場合、通知は送らない。
func NewDecideParticipants(events repository.EventRepository, participations repository.ParticipationRepository, members membership.Directory, clock port.Clock, messenger port.Messenger) *DecideParticipantsUseCase {
	if messenger == nil {
		messenger = port.NopMessenger{}
	}
	return &DecideParticipantsUseCase{events: events, participations: participations, members: members, clock: clock, messenger: messenger}
}

// Execute は、指定した人たちを、参加可か見送りにする(1 人でも複数人でも同じ)。
// 決められるのは、そのイベントのサークルの管理者のみ。決めた後でも、別の結果に変えられる(イベントの確定後は、変えられない)。
// 一括の中に、申し込んでいない人が 1 人でもいれば、誰も変えずに ErrNotFound を返す(全員成功か、何も変えないか)。
// 参加可に変わった人には、LINE グループの URL(設定されていれば)を、本人に送る。すでに参加可だった人には送り直さない。
// 通知は付随で、送れなくても決定は成功のまま(Messenger は失敗を返さない)。
func (uc *DecideParticipantsUseCase) Execute(ctx context.Context, in DecideParticipantsInput) error {
	e, err := uc.events.FindByID(ctx, in.EventID)
	if err != nil {
		return err
	}
	if err := membership.RequireAdmin(ctx, uc.members, e.CircleID, in.MemberID); err != nil {
		return err
	}
	if e.IsConfirmed() {
		return domain.ErrEventConfirmed
	}
	if in.Status != entity.StatusConfirmed && in.Status != entity.StatusRejected {
		return domain.ErrInvalidStatus
	}
	ids := uniqueNonEmpty(in.UserIDs)
	if len(ids) == 0 {
		return domain.ErrNoTargets
	}
	newlyConfirmed, err := uc.notYetConfirmed(ctx, e.ID, ids, in.Status)
	if err != nil {
		return err
	}
	if err := uc.participations.UpdateStatuses(ctx, e.ID, ids, in.Status, uc.clock.Now()); err != nil {
		return err
	}
	if e.LineGroupURL != nil {
		for _, id := range newlyConfirmed {
			uc.messenger.Send(ctx, id, confirmedMessage(e.Title, *e.LineGroupURL))
		}
	}
	return nil
}

// notYetConfirmed は、参加可にする場合に、まだ参加可ではない人(=通知の対象)を、指定の順で返す。見送りの場合は空。
// 申し込んでいない人がいれば ErrNotFound(更新も同じ結果になるが、通知の対象を決めるため、先に読む)。
func (uc *DecideParticipantsUseCase) notYetConfirmed(ctx context.Context, eventID string, ids []string, status entity.ParticipationStatus) ([]string, error) {
	if status != entity.StatusConfirmed {
		return nil, nil
	}
	var out []string
	for _, id := range ids {
		p, err := uc.participations.Find(ctx, eventID, id)
		if err != nil {
			return nil, err
		}
		if p.Status != entity.StatusConfirmed {
			out = append(out, id)
		}
	}
	return out, nil
}

func confirmedMessage(title, lineGroupURL string) string {
	return "【" + title + "】の参加が決まりました。\n参加者の LINE グループはこちらです。\n" + lineGroupURL
}

func uniqueNonEmpty(ids []string) []string {
	seen := map[string]bool{}
	out := make([]string, 0, len(ids))
	for _, id := range ids {
		if id != "" && !seen[id] {
			seen[id] = true
			out = append(out, id)
		}
	}
	return out
}
