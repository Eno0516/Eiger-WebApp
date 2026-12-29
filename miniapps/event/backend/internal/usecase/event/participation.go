package event

import (
	"context"
	"errors"
	"time"

	"github.com/enoro/eiger-webapp/miniapps/event/backend/internal/domain"
	"github.com/enoro/eiger-webapp/miniapps/event/backend/internal/domain/entity"
	"github.com/enoro/eiger-webapp/miniapps/event/backend/internal/domain/repository"
	"github.com/enoro/eiger-webapp/miniapps/event/backend/internal/usecase/membership"
	"github.com/enoro/eiger-webapp/miniapps/event/backend/internal/usecase/port"
)

// sameQuestionIDs は、2 つの質問の並びが、同じ ID・同じ順かを返す。
func sameQuestionIDs(a, b []entity.Question) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i].ID != b[i].ID {
			return false
		}
	}
	return true
}

// ---- 参加申込 ----

type ApplyInput struct {
	EventID  string
	MemberID string
	// Answers は、質問の ID → 回答。
	Answers map[string][]string
}

type ApplyUseCase struct {
	events         repository.EventRepository
	questions      repository.EventQuestionRepository
	participations repository.ParticipationRepository
	members        membership.Directory
	clock          port.Clock
}

func NewApply(events repository.EventRepository, questions repository.EventQuestionRepository, participations repository.ParticipationRepository, members membership.Directory, clock port.Clock) *ApplyUseCase {
	return &ApplyUseCase{events: events, questions: questions, participations: participations, members: members, clock: clock}
}

// Execute は、参加を申し込む(申込中になる)。申し込めるのは、そのイベントのサークルのメンバーのみで、1 人 1 回まで。確定後は申し込めない。
// 回答は、質問に照らして検証する(必須の質問への回答が必要)。
func (uc *ApplyUseCase) Execute(ctx context.Context, in ApplyInput) error {
	e, err := uc.events.FindByID(ctx, in.EventID)
	if err != nil {
		return err
	}
	if err := membership.RequireMember(ctx, uc.members, e.CircleID, in.MemberID); err != nil {
		return err
	}
	if e.IsConfirmed() {
		return domain.ErrEventConfirmed
	}
	questions, err := uc.questions.ListByEvent(ctx, e.ID)
	if err != nil {
		return err
	}
	answers, err := entity.NormalizeAnswers(questions, in.Answers)
	if err != nil {
		return err
	}
	now := uc.clock.Now()
	if err := uc.participations.Create(ctx, entity.Participation{
		EventID: e.ID, UserID: in.MemberID, Status: entity.StatusApplied,
		Answers: answers, CreatedAt: now, UpdatedAt: now,
	}); err != nil {
		return err
	}
	// 検証してから保存するまでの間に、管理者が質問を置き換えていたら、古い質問への回答が残ってしまう。
	// 保存の後でもう一度質問を読み、変わっていたら、この申込を取り消して、やり直してもらう。
	after, err := uc.questions.ListByEvent(ctx, e.ID)
	if err == nil && sameQuestionIDs(questions, after) {
		return nil
	}
	if delErr := uc.participations.Delete(ctx, e.ID, in.MemberID); delErr != nil {
		return delErr
	}
	if err != nil {
		return err
	}
	return domain.ErrQuestionsChanged
}

// ---- 回答の変更 ----

type UpdateAnswersInput struct {
	EventID  string
	MemberID string
	Answers  map[string][]string
}

type UpdateAnswersUseCase struct {
	events         repository.EventRepository
	questions      repository.EventQuestionRepository
	participations repository.ParticipationRepository
	members        membership.Directory
	clock          port.Clock
}

func NewUpdateAnswers(events repository.EventRepository, questions repository.EventQuestionRepository, participations repository.ParticipationRepository, members membership.Directory, clock port.Clock) *UpdateAnswersUseCase {
	return &UpdateAnswersUseCase{events: events, questions: questions, participations: participations, members: members, clock: clock}
}

// Execute は、自分の回答を置き換える。変えられるのは、申込中と参加可の人(見送りの人は変えられない)。状態は変わらない。確定後は変えられない。
func (uc *UpdateAnswersUseCase) Execute(ctx context.Context, in UpdateAnswersInput) error {
	e, err := uc.events.FindByID(ctx, in.EventID)
	if err != nil {
		return err
	}
	if err := membership.RequireMember(ctx, uc.members, e.CircleID, in.MemberID); err != nil {
		return err
	}
	if e.IsConfirmed() {
		return domain.ErrEventConfirmed
	}
	p, err := uc.participations.Find(ctx, e.ID, in.MemberID)
	if errors.Is(err, domain.ErrNotFound) {
		return domain.ErrNotApplied
	}
	if err != nil {
		return err
	}
	if p.Status == entity.StatusRejected {
		return domain.ErrApplicationClosed
	}
	questions, err := uc.questions.ListByEvent(ctx, e.ID)
	if err != nil {
		return err
	}
	answers, err := entity.NormalizeAnswers(questions, in.Answers)
	if err != nil {
		return err
	}
	return uc.participations.UpdateAnswers(ctx, e.ID, in.MemberID, answers, uc.clock.Now())
}

// ---- イベントページ(見る人の状態で、見せる内容が変わる) ----

// ViewState は、見ている人の、そのイベントへの参加の状態。
type ViewState string

const (
	StateNotApplied ViewState = "not_applied" // 未申込
	StateApplied    ViewState = "applied"     // 申込中
	StateConfirmed  ViewState = "confirmed"   // 参加可
	StateRejected   ViewState = "rejected"    // 見送り
)

// ParticipantInfo は、参加可になった人にだけ見せる内容。
type ParticipantInfo struct {
	Notes        string
	LineGroupURL *string
	// Participants は、参加可の人のあだ名(申し込んだ順)。本名や ID は含めない。
	Participants []string
}

// View は、イベントページの内容。
// Participant は、参加可の人にだけ入る(ほかの状態では nil)。参加者限定の内容が、別の状態の人に渡らないようにするため、
// 通常の項目と分けている。
type View struct {
	ID          string
	Title       string
	Date        time.Time
	Description string
	State       ViewState
	// Confirmed は、イベントが確定済みか(確定後は、申込や回答の変更ができない)。
	Confirmed bool
	// Questions と MyAnswers は、未申込・申込中・参加可の人にだけ入る(見送りの人には、結果だけを見せる)。
	Questions []entity.Question
	MyAnswers map[string][]string
	// Participant は、参加可の人にだけ入る。
	Participant *ParticipantInfo
}

type GetInput struct {
	EventID  string
	MemberID string
}

type GetUseCase struct {
	events         repository.EventRepository
	questions      repository.EventQuestionRepository
	participations repository.ParticipationRepository
	members        membership.Directory
	nicknames      port.Nicknames
}

func NewGet(events repository.EventRepository, questions repository.EventQuestionRepository, participations repository.ParticipationRepository, members membership.Directory, nicknames port.Nicknames) *GetUseCase {
	return &GetUseCase{events: events, questions: questions, participations: participations, members: members, nicknames: nicknames}
}

// Execute は、見ている人の状態に合わせたイベントページの内容を返す。見られるのは、そのイベントのサークルのメンバーのみ。
func (uc *GetUseCase) Execute(ctx context.Context, in GetInput) (View, error) {
	e, err := uc.events.FindByID(ctx, in.EventID)
	if err != nil {
		return View{}, err
	}
	if err := membership.RequireMember(ctx, uc.members, e.CircleID, in.MemberID); err != nil {
		return View{}, err
	}
	v := View{ID: e.ID, Title: e.Title, Date: e.Date, Description: e.Description, State: StateNotApplied, Confirmed: e.IsConfirmed()}

	p, err := uc.participations.Find(ctx, e.ID, in.MemberID)
	if err != nil && !errors.Is(err, domain.ErrNotFound) {
		return View{}, err
	}
	applied := err == nil
	if applied {
		v.State = ViewState(p.Status)
	}
	if v.State == StateRejected {
		return v, nil
	}
	if v.Questions, err = uc.questions.ListByEvent(ctx, e.ID); err != nil {
		return View{}, err
	}
	if applied {
		v.MyAnswers = p.Answers
	}
	if v.State != StateConfirmed {
		return v, nil
	}
	names, err := uc.confirmedNicknames(ctx, e.ID)
	if err != nil {
		return View{}, err
	}
	v.Participant = &ParticipantInfo{Notes: e.ParticipantNotes, LineGroupURL: e.LineGroupURL, Participants: names}
	return v, nil
}

func (uc *GetUseCase) confirmedNicknames(ctx context.Context, eventID string) ([]string, error) {
	all, err := uc.participations.ListByEvent(ctx, eventID)
	if err != nil {
		return nil, err
	}
	var ids []string
	for _, p := range all {
		if p.Status == entity.StatusConfirmed {
			ids = append(ids, p.UserID)
		}
	}
	byID, err := uc.nicknames.DisplayNames(ctx, ids)
	if err != nil {
		return nil, err
	}
	names := make([]string, 0, len(ids))
	for _, id := range ids {
		name := byID[id]
		if name == "" {
			name = "名前未設定"
		}
		names = append(names, name)
	}
	return names, nil
}
