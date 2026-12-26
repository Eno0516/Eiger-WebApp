package entity

import (
	"strings"
	"time"
	"unicode/utf8"

	"github.com/enoro/eiger-webapp/miniapps/event/backend/internal/domain"
)

// ParticipationStatus は、参加申込の状態。
type ParticipationStatus string

const (
	StatusApplied   ParticipationStatus = "applied"   // 申込中(管理者の判断待ち)
	StatusConfirmed ParticipationStatus = "confirmed" // 参加可
	StatusRejected  ParticipationStatus = "rejected"  // 見送り
)

// Participation は、1 人の、1 つのイベントへの参加申込。
type Participation struct {
	EventID string
	UserID  string
	Status  ParticipationStatus
	// Answers は、質問の ID → 回答の配列。答えていない質問は、キーを持たない。
	Answers   map[string][]string
	CreatedAt time.Time
	UpdatedAt time.Time
}

// MaxTextAnswerLength は、自由入力の回答の最大文字数。
const MaxTextAnswerLength = 500

// NormalizeAnswers は、回答を質問に照らして検証し、整えた回答を返す。
//   - 存在しない質問への回答は、ErrUnknownQuestion
//   - 前後の空白は取り除き、空の回答は「答えていない」とみなす。必須の質問が答えていなければ、ErrAnswerRequired
//   - 自由入力・単一選択は 1 件まで。自由入力は MaxTextAnswerLength 文字まで
//   - 選択式は、選択肢にあるものだけ。複数選択で同じ選択肢が重複していれば、ErrInvalidAnswer
func NormalizeAnswers(questions []Question, answers map[string][]string) (map[string][]string, error) {
	byID := make(map[string]Question, len(questions))
	for _, q := range questions {
		byID[q.ID] = q
	}
	for id := range answers {
		if _, ok := byID[id]; !ok {
			return nil, domain.ErrUnknownQuestion
		}
	}
	out := map[string][]string{}
	for _, q := range questions {
		var values []string
		for _, v := range answers[q.ID] {
			if v = strings.TrimSpace(v); v != "" {
				values = append(values, v)
			}
		}
		if len(values) == 0 {
			if q.Required {
				return nil, domain.ErrAnswerRequired
			}
			continue
		}
		if err := checkAnswer(q, values); err != nil {
			return nil, err
		}
		out[q.ID] = values
	}
	return out, nil
}

func checkAnswer(q Question, values []string) error {
	switch q.Kind {
	case KindText:
		if len(values) > 1 || utf8.RuneCountInString(values[0]) > MaxTextAnswerLength {
			return domain.ErrInvalidAnswer
		}
	case KindSingleSelect:
		if len(values) > 1 || !contains(q.Options, values[0]) {
			return domain.ErrInvalidAnswer
		}
	case KindMultiSelect:
		seen := map[string]bool{}
		for _, v := range values {
			if !contains(q.Options, v) || seen[v] {
				return domain.ErrInvalidAnswer
			}
			seen[v] = true
		}
	}
	return nil
}

func contains(list []string, v string) bool {
	for _, s := range list {
		if s == v {
			return true
		}
	}
	return false
}
