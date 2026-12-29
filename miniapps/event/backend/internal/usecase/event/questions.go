package event

import (
	"context"

	"github.com/enoro/eiger-webapp/miniapps/event/backend/internal/domain"
	"github.com/enoro/eiger-webapp/miniapps/event/backend/internal/domain/entity"
	"github.com/enoro/eiger-webapp/miniapps/event/backend/internal/domain/repository"
	"github.com/enoro/eiger-webapp/miniapps/event/backend/internal/usecase/membership"
	"github.com/enoro/eiger-webapp/miniapps/event/backend/internal/usecase/port"
)

// newQuestions は、質問の中身に、新しい ID を付けて、イベントの質問にする。
func newQuestions(ids port.IDGenerator, drafts []entity.QuestionDraft) []entity.Question {
	out := make([]entity.Question, 0, len(drafts))
	for _, d := range drafts {
		out = append(out, entity.Question{ID: ids.NewID(), QuestionDraft: d})
	}
	return out
}

// ---- サークルの標準の質問 ----

type SetDefaultQuestionsInput struct {
	CircleID  string
	MemberID  string
	Questions []entity.QuestionDraft
}

type SetDefaultQuestionsUseCase struct {
	defaults repository.DefaultQuestionRepository
	members  membership.Directory
}

func NewSetDefaultQuestions(defaults repository.DefaultQuestionRepository, members membership.Directory) *SetDefaultQuestionsUseCase {
	return &SetDefaultQuestionsUseCase{defaults: defaults, members: members}
}

// Execute は、サークルの標準の質問を、まるごと置き換える。設定できるのは、そのサークルの管理者のみ。
// 1 つでも不正な質問があれば、何も変えない。
func (uc *SetDefaultQuestionsUseCase) Execute(ctx context.Context, in SetDefaultQuestionsInput) ([]entity.QuestionDraft, error) {
	if err := membership.RequireAdmin(ctx, uc.members, in.CircleID, in.MemberID); err != nil {
		return nil, err
	}
	questions, err := entity.NormalizeDrafts(in.Questions)
	if err != nil {
		return nil, err
	}
	if err := uc.defaults.Replace(ctx, in.CircleID, questions); err != nil {
		return nil, err
	}
	return questions, nil
}

type ListDefaultQuestionsInput struct {
	CircleID string
	MemberID string
}

type ListDefaultQuestionsUseCase struct {
	defaults repository.DefaultQuestionRepository
	members  membership.Directory
}

func NewListDefaultQuestions(defaults repository.DefaultQuestionRepository, members membership.Directory) *ListDefaultQuestionsUseCase {
	return &ListDefaultQuestionsUseCase{defaults: defaults, members: members}
}

// Execute は、サークルの標準の質問を返す。見られるのは、そのサークルの管理者のみ(設定画面で使う)。
func (uc *ListDefaultQuestionsUseCase) Execute(ctx context.Context, in ListDefaultQuestionsInput) ([]entity.QuestionDraft, error) {
	if err := membership.RequireAdmin(ctx, uc.members, in.CircleID, in.MemberID); err != nil {
		return nil, err
	}
	return uc.defaults.List(ctx, in.CircleID)
}

// ---- イベントの質問 ----

type SetQuestionsInput struct {
	EventID   string
	MemberID  string
	Questions []entity.QuestionDraft
}

type SetQuestionsUseCase struct {
	events       repository.EventRepository
	questions    repository.EventQuestionRepository
	applications port.Applications
	members      membership.Directory
	ids          port.IDGenerator
}

func NewSetQuestions(events repository.EventRepository, questions repository.EventQuestionRepository, applications port.Applications, members membership.Directory, ids port.IDGenerator) *SetQuestionsUseCase {
	return &SetQuestionsUseCase{events: events, questions: questions, applications: applications, members: members, ids: ids}
}

// Execute は、イベントの質問を、まるごと置き換える(追加・削除・並べ替えは、これで行う)。
// 設定できるのは、そのイベントのサークルの管理者のみ。参加申込が 1 件でも入った後は、変更できない
// (答えた後で、質問や選択肢が変わるのを防ぐため)。1 つでも不正な質問があれば、何も変えない。
func (uc *SetQuestionsUseCase) Execute(ctx context.Context, in SetQuestionsInput) ([]entity.Question, error) {
	e, err := uc.events.FindByID(ctx, in.EventID)
	if err != nil {
		return nil, err
	}
	if err := membership.RequireAdmin(ctx, uc.members, e.CircleID, in.MemberID); err != nil {
		return nil, err
	}
	if e.IsConfirmed() {
		return nil, domain.ErrEventConfirmed
	}
	drafts, err := entity.NormalizeDrafts(in.Questions)
	if err != nil {
		return nil, err
	}
	applied, err := uc.applications.HasApplications(ctx, e.ID)
	if err != nil {
		return nil, err
	}
	if applied {
		return nil, domain.ErrQuestionsLocked
	}
	previous, err := uc.questions.ListByEvent(ctx, e.ID)
	if err != nil {
		return nil, err
	}
	questions := newQuestions(uc.ids, drafts)
	if err := uc.questions.Replace(ctx, e.ID, questions); err != nil {
		return nil, err
	}
	// 「申込がない」と確かめてから置き換えるまでの間に、申込が入ったかもしれない。
	// もう一度確かめ、入っていたら、前の質問に戻して、変更できなかったことにする。
	applied, err = uc.applications.HasApplications(ctx, e.ID)
	if err == nil && !applied {
		return questions, nil
	}
	if restoreErr := uc.questions.Replace(ctx, e.ID, previous); restoreErr != nil {
		return nil, restoreErr
	}
	if err != nil {
		return nil, err
	}
	return nil, domain.ErrQuestionsLocked
}

type ListQuestionsInput struct {
	EventID  string
	MemberID string
}

type ListQuestionsUseCase struct {
	events    repository.EventRepository
	questions repository.EventQuestionRepository
	members   membership.Directory
}

func NewListQuestions(events repository.EventRepository, questions repository.EventQuestionRepository, members membership.Directory) *ListQuestionsUseCase {
	return &ListQuestionsUseCase{events: events, questions: questions, members: members}
}

// Execute は、イベントの質問を、設定した順で返す。見られるのは、そのイベントのサークルのメンバーのみ。
func (uc *ListQuestionsUseCase) Execute(ctx context.Context, in ListQuestionsInput) ([]entity.Question, error) {
	e, err := uc.events.FindByID(ctx, in.EventID)
	if err != nil {
		return nil, err
	}
	if err := membership.RequireMember(ctx, uc.members, e.CircleID, in.MemberID); err != nil {
		return nil, err
	}
	return uc.questions.ListByEvent(ctx, e.ID)
}
