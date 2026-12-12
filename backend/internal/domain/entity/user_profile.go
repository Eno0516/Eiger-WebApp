package entity

import (
	"errors"
	"regexp"
	"strings"
	"time"
)

// Grade は学年の選択肢。
type Grade string

const (
	GradeB1 Grade = "B1"
	GradeB2 Grade = "B2"
	GradeB3 Grade = "B3"
	GradeB4 Grade = "B4"
	GradeM1 Grade = "M1"
	GradeM2 Grade = "M2"
	GradeD  Grade = "D"
	GradeOB Grade = "OB"
	GradeOG Grade = "OG"
)

// IsValid は選択肢のいずれかであれば true を返す。
func (g Grade) IsValid() bool {
	switch g {
	case GradeB1, GradeB2, GradeB3, GradeB4, GradeM1, GradeM2, GradeD, GradeOB, GradeOG:
		return true
	}
	return false
}

// UserProfile はアプリ内プロフィール。users テーブルと 1:1 対応。
// 初期登録（LIFFフォーム）完了時に作成される。
type UserProfile struct {
	UserID      string
	DisplayName string // 部内あだ名（ひらがな 6 文字以内。本名は不可）
	University  string // 広告ターゲティング用
	Faculty     string // 広告ターゲティング用
	Grade       Grade  // 学年（B1〜B4 / M1 / M2 / D / OB / OG）
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

var (
	ErrUserProfileDisplayNameRequired = errors.New("display name is required")
	ErrUserProfileDisplayNameInvalid  = errors.New("display name must be 1-6 hiragana characters")
	ErrUserProfileUserIDRequired      = errors.New("user id is required")
	ErrUserProfileUniversityRequired  = errors.New("university is required")
	ErrUserProfileFacultyRequired     = errors.New("faculty is required")
	ErrUserProfileGradeInvalid        = errors.New("grade is invalid")
)

// displayNamePattern は、ひらがな（ぁ〜ゖ）と長音（ー）だけの 1〜6 文字。
var displayNamePattern = regexp.MustCompile(`^[ぁ-ゖー]{1,6}$`)

// ValidateDisplayName はあだ名の規則（必須・ひらがなと長音のみ・6 文字以内）を検証する。
func ValidateDisplayName(name string) error {
	if strings.TrimSpace(name) == "" {
		return ErrUserProfileDisplayNameRequired
	}
	if !displayNamePattern.MatchString(name) {
		return ErrUserProfileDisplayNameInvalid
	}
	return nil
}

// Validate は初期登録で必須の 4 項目（あだ名・大学・学部・学年）が揃っているかを検証する。
func (p *UserProfile) Validate() error {
	if strings.TrimSpace(p.UserID) == "" {
		return ErrUserProfileUserIDRequired
	}
	if err := ValidateDisplayName(p.DisplayName); err != nil {
		return err
	}
	if strings.TrimSpace(p.University) == "" {
		return ErrUserProfileUniversityRequired
	}
	if strings.TrimSpace(p.Faculty) == "" {
		return ErrUserProfileFacultyRequired
	}
	if !p.Grade.IsValid() {
		return ErrUserProfileGradeInvalid
	}
	return nil
}
