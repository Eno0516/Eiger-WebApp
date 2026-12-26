package entity

import (
	"strings"

	"github.com/enoro/eiger-webapp/miniapps/event/backend/internal/domain"
)

// QuestionKind は、質問の種類。
type QuestionKind string

const (
	KindText         QuestionKind = "text"          // 自由入力(1 行。一言コメントなど)
	KindSingleSelect QuestionKind = "single_select" // 単一選択(レンタルの有無など)
	KindMultiSelect  QuestionKind = "multi_select"  // 複数選択
)

func (k QuestionKind) isValid() bool {
	return k == KindText || k == KindSingleSelect || k == KindMultiSelect
}

// QuestionDraft は、管理者が設定する質問の中身。サークルの標準の質問も、イベントの質問も、同じ形で持つ。
type QuestionDraft struct {
	Label    string
	Kind     QuestionKind
	Options  []string // 選択式の質問だけ。1 つ以上
	Required bool
}

// Normalize は、規則を検証し、整えた QuestionDraft を返す。
func (d QuestionDraft) Normalize() (QuestionDraft, error) {
	d.Label = strings.TrimSpace(d.Label)
	if d.Label == "" {
		return QuestionDraft{}, domain.ErrQuestionLabelRequired
	}
	if !d.Kind.isValid() {
		return QuestionDraft{}, domain.ErrInvalidQuestionKind
	}
	if d.Kind == KindText {
		if len(d.Options) > 0 {
			return QuestionDraft{}, domain.ErrOptionsNotAllowed
		}
		d.Options = nil
		return d, nil
	}
	if len(d.Options) == 0 {
		return QuestionDraft{}, domain.ErrOptionsRequired
	}
	seen := make(map[string]bool, len(d.Options))
	options := make([]string, 0, len(d.Options))
	for _, o := range d.Options {
		o = strings.TrimSpace(o)
		if o == "" || seen[o] {
			return QuestionDraft{}, domain.ErrInvalidOption
		}
		seen[o] = true
		options = append(options, o)
	}
	d.Options = options
	return d, nil
}

// NormalizeDrafts は、質問の並びを、順序を保ったまま、すべて整える。1 つでも不正ならエラー。
func NormalizeDrafts(drafts []QuestionDraft) ([]QuestionDraft, error) {
	out := make([]QuestionDraft, 0, len(drafts))
	for _, d := range drafts {
		n, err := d.Normalize()
		if err != nil {
			return nil, err
		}
		out = append(out, n)
	}
	return out, nil
}

// Question は、イベントの質問。ID は、回答がどの質問への答えかを示すために使う。
type Question struct {
	ID string
	QuestionDraft
}
