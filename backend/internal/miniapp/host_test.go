package miniapp

import (
	"context"
	"testing"

	"github.com/enoro/eiger-webapp/backend/internal/domain/entity"
	memrepo "github.com/enoro/eiger-webapp/backend/internal/repository/memory"
)

// host は、ミニアプリ(車の予約)が求める「メンバーの表示名・学年」を、本体のプロフィールから引いて渡す橋渡し。
// usecase ではなく、本体がミニアプリに実装して渡す部品(MemberNames など)なので、プロフィールの
// リポジトリ(memory 実装)を直接差し込んでテストする。
//
// TestHost_ミニアプリに渡す表示名: カレンダーに出す、予約した人の表示名(host.DisplayNames)。
func TestHost_ミニアプリに渡す表示名(t *testing.T) {
	ctx := context.Background()
	profiles := memrepo.NewUserProfileRepository()
	for id, name := range map[string]string{"u1": "たろう", "u2": "はなこ"} {
		if _, err := profiles.Create(ctx, &entity.UserProfile{UserID: id, DisplayName: name}); err != nil {
			t.Fatal(err)
		}
	}
	h := host{profiles: profiles}

	t.Run("プロフィールがある人は、表示名をユーザー ID ごとに返す", func(t *testing.T) {
		got, err := h.DisplayNames(ctx, []string{"u1", "u2"})
		if err != nil {
			t.Fatal(err)
		}
		if got["u1"] != "たろう" || got["u2"] != "はなこ" {
			t.Errorf("表示名が引けるはず: %v", got)
		}
	})

	t.Run("プロフィールが無い人は、エラーにせず結果に含めない", func(t *testing.T) {
		got, err := h.DisplayNames(ctx, []string{"u1", "nobody"})
		if err != nil {
			t.Fatal(err)
		}
		if _, ok := got["nobody"]; ok || got["u1"] != "たろう" {
			t.Errorf("u1 だけのはず: %v", got)
		}
	})

	t.Run("同じ人が複数あっても、1 回だけ引く", func(t *testing.T) {
		got, err := h.DisplayNames(ctx, []string{"u1", "u1", "u1"})
		if err != nil || len(got) != 1 {
			t.Errorf("1 件のはず: %v %v", got, err)
		}
	})
}

// TestHost_ミニアプリに渡す学年: 前後の予約の通知に載せる、予約した人の学年(host.Grades)。
func TestHost_ミニアプリに渡す学年(t *testing.T) {
	ctx := context.Background()
	profiles := memrepo.NewUserProfileRepository()
	if _, err := profiles.Create(ctx, &entity.UserProfile{UserID: "u1", DisplayName: "はなこ", Grade: entity.GradeB2}); err != nil {
		t.Fatal(err)
	}
	if _, err := profiles.Create(ctx, &entity.UserProfile{UserID: "u2", DisplayName: "たろう"}); err != nil {
		t.Fatal(err)
	}
	h := host{profiles: profiles}

	t.Run("プロフィールの学年を、ユーザー ID ごとに返す", func(t *testing.T) {
		got, err := h.Grades(ctx, []string{"u1"})
		if err != nil || got["u1"] != "B2" {
			t.Errorf("u1 は B2 のはず: %v %v", got, err)
		}
	})

	t.Run("プロフィールが無い人や学年が未設定の人は、エラーにせず結果に含めない", func(t *testing.T) {
		got, err := h.Grades(ctx, []string{"u2", "nobody"})
		if err != nil || len(got) != 0 {
			t.Errorf("空のはず: %v %v", got, err)
		}
	})
}
