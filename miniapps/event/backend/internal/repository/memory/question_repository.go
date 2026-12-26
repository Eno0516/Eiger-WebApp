package memory

import (
	"context"
	"fmt"
	"sync"

	"github.com/enoro/eiger-webapp/miniapps/event/backend/internal/domain/entity"
)

func copyOptions(o []string) []string {
	if len(o) == 0 {
		return nil
	}
	return append([]string(nil), o...)
}

func copyDraft(d entity.QuestionDraft) entity.QuestionDraft {
	d.Options = copyOptions(d.Options)
	return d
}

// DefaultQuestionRepository は、サークルの標準の質問。
type DefaultQuestionRepository struct {
	mu    sync.RWMutex
	items map[string][]entity.QuestionDraft
}

func NewDefaultQuestionRepository() *DefaultQuestionRepository {
	return &DefaultQuestionRepository{items: map[string][]entity.QuestionDraft{}}
}

func (r *DefaultQuestionRepository) List(_ context.Context, circleID string) ([]entity.QuestionDraft, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]entity.QuestionDraft, 0, len(r.items[circleID]))
	for _, d := range r.items[circleID] {
		out = append(out, copyDraft(d))
	}
	return out, nil
}

func (r *DefaultQuestionRepository) Replace(_ context.Context, circleID string, questions []entity.QuestionDraft) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	saved := make([]entity.QuestionDraft, 0, len(questions))
	for _, d := range questions {
		saved = append(saved, copyDraft(d))
	}
	r.items[circleID] = saved
	return nil
}

// EventQuestionRepository は、イベントの質問。
type EventQuestionRepository struct {
	mu    sync.RWMutex
	items map[string][]entity.Question
}

func NewEventQuestionRepository() *EventQuestionRepository {
	return &EventQuestionRepository{items: map[string][]entity.Question{}}
}

func (r *EventQuestionRepository) ListByEvent(_ context.Context, eventID string) ([]entity.Question, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]entity.Question, 0, len(r.items[eventID]))
	for _, q := range r.items[eventID] {
		q.QuestionDraft = copyDraft(q.QuestionDraft)
		out = append(out, q)
	}
	return out, nil
}

func (r *EventQuestionRepository) Replace(_ context.Context, eventID string, questions []entity.Question) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	saved := make([]entity.Question, 0, len(questions))
	seen := map[string]bool{}
	for _, q := range questions {
		if seen[q.ID] {
			return fmt.Errorf("質問の ID が重複しています: %s", q.ID)
		}
		seen[q.ID] = true
		q.QuestionDraft = copyDraft(q.QuestionDraft)
		saved = append(saved, q)
	}
	r.items[eventID] = saved
	return nil
}
