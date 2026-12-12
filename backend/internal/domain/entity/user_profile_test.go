package entity_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/enoro/eiger-webapp/backend/internal/domain/entity"
)

func TestValidateDisplayName(t *testing.T) {
	t.Run("ひらがな 1〜6 文字は受け付ける", func(t *testing.T) {
		for _, name := range []string{"た", "たろう", "はなこさん", "ろくもじです"} {
			assert.NoError(t, entity.ValidateDisplayName(name), name)
		}
	})

	t.Run("長音（ー）は使える", func(t *testing.T) {
		assert.NoError(t, entity.ValidateDisplayName("たろー"))
	})

	t.Run("空・空白だけだと受け付けない", func(t *testing.T) {
		for _, name := range []string{"", "  ", "　"} {
			assert.ErrorIs(t, entity.ValidateDisplayName(name), entity.ErrUserProfileDisplayNameRequired, "%q", name)
		}
	})

	t.Run("7 文字以上は受け付けない", func(t *testing.T) {
		assert.ErrorIs(t, entity.ValidateDisplayName("ななもじもじもじ"), entity.ErrUserProfileDisplayNameInvalid)
	})

	t.Run("ひらがな以外（漢字・カタカナ・英数字・記号・空白）は受け付けない", func(t *testing.T) {
		for _, name := range []string{"山田", "タロウ", "taro", "たろ1", "たろ・", "た ろ", "たろう!"} {
			assert.ErrorIs(t, entity.ValidateDisplayName(name), entity.ErrUserProfileDisplayNameInvalid, name)
		}
	})
}

func TestGrade_IsValid(t *testing.T) {
	t.Run("B1〜B4・M1・M2・D・OB・OG は有効", func(t *testing.T) {
		for _, g := range []entity.Grade{"B1", "B2", "B3", "B4", "M1", "M2", "D", "OB", "OG"} {
			assert.True(t, g.IsValid(), string(g))
		}
	})

	t.Run("それ以外は無効", func(t *testing.T) {
		for _, g := range []entity.Grade{"", "B5", "b1", "M", "1", "D1"} {
			assert.False(t, g.IsValid(), string(g))
		}
	})
}

func validProfile() *entity.UserProfile {
	return &entity.UserProfile{
		UserID:      "user-1",
		DisplayName: "たろう",
		University:  "大阪大学",
		Faculty:     "工学部",
		Grade:       "B2",
	}
}

func TestUserProfile_Validate(t *testing.T) {
	t.Run("4 項目が揃っていれば通る", func(t *testing.T) {
		require.NoError(t, validProfile().Validate())
	})

	t.Run("ユーザー ID が空だと通らない", func(t *testing.T) {
		p := validProfile()
		p.UserID = ""
		assert.ErrorIs(t, p.Validate(), entity.ErrUserProfileUserIDRequired)
	})

	t.Run("あだ名が規則に合わないと通らない", func(t *testing.T) {
		p := validProfile()
		p.DisplayName = "山田太郎"
		assert.ErrorIs(t, p.Validate(), entity.ErrUserProfileDisplayNameInvalid)
	})

	t.Run("大学が空・空白だけだと通らない", func(t *testing.T) {
		p := validProfile()
		p.University = "  "
		assert.ErrorIs(t, p.Validate(), entity.ErrUserProfileUniversityRequired)
	})

	t.Run("学部が空・空白だけだと通らない", func(t *testing.T) {
		p := validProfile()
		p.Faculty = ""
		assert.ErrorIs(t, p.Validate(), entity.ErrUserProfileFacultyRequired)
	})

	t.Run("学年が選択肢にないと通らない", func(t *testing.T) {
		p := validProfile()
		p.Grade = "B5"
		assert.ErrorIs(t, p.Validate(), entity.ErrUserProfileGradeInvalid)
	})
}
