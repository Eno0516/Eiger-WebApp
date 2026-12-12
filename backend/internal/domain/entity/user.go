package entity

import (
	"errors"
	"strings"
	"time"
)

type User struct {
	ID            string
	LineUserID    string // LINE Login の sub クレーム（必須）
	DisplayName   string // 表示名（ニックネーム）。users には保存されず、取得時に user_profiles から載せる
	IsSystemAdmin bool   // サークル作成権限を持つスーパー管理者
	IsRegistered  bool   // 初期登録（LIFFフォーム）完了フラグ
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

var (
	ErrUserLineUserIDRequired = errors.New("line user id is required")
)

func (u *User) Validate() error {
	if strings.TrimSpace(u.LineUserID) == "" {
		return ErrUserLineUserIDRequired
	}
	return nil
}

// IsRegistrationComplete は、初期登録が完了しているかを返す。
// users.is_registered が true で、かつプロフィールの必須項目（あだ名・大学・学部・学年）が
// 規則どおり揃っているときだけ true。項目の追加・規則の変更で欠落したユーザーは、再び未完了になる。
func (u *User) IsRegistrationComplete(profile *UserProfile) bool {
	return u.IsRegistered && profile != nil && profile.Validate() == nil
}
