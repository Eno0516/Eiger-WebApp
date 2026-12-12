package entity_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/enoro/eiger-webapp/backend/internal/domain/entity"
)

func TestUser_IsRegistrationComplete(t *testing.T) {
	t.Run("登録フラグが立っていて、プロフィールの必須項目が揃っていれば完了", func(t *testing.T) {
		u := &entity.User{ID: "user-1", IsRegistered: true}

		assert.True(t, u.IsRegistrationComplete(validProfile()))
	})

	t.Run("登録フラグが立っていなければ、プロフィールが揃っていても未完了", func(t *testing.T) {
		u := &entity.User{ID: "user-1", IsRegistered: false}

		assert.False(t, u.IsRegistrationComplete(validProfile()))
	})

	t.Run("プロフィールが無ければ、フラグが立っていても未完了", func(t *testing.T) {
		u := &entity.User{ID: "user-1", IsRegistered: true}

		assert.False(t, u.IsRegistrationComplete(nil))
	})

	t.Run("必須項目が欠けている（または規則に合わない）プロフィールは未完了", func(t *testing.T) {
		u := &entity.User{ID: "user-1", IsRegistered: true}
		missingFaculty := validProfile()
		missingFaculty.Faculty = ""
		kanjiName := validProfile()
		kanjiName.DisplayName = "山田"

		assert.False(t, u.IsRegistrationComplete(missingFaculty))
		assert.False(t, u.IsRegistrationComplete(kanjiName))
	})
}
