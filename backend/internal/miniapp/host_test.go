package miniapp

import (
	"context"
	"errors"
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

// TestHost_ミニアプリに渡す管理者判定: イベントの作成など、管理者だけができる操作に使う(host.IsAdmin)。
func TestHost_ミニアプリに渡す管理者判定(t *testing.T) {
	ctx := context.Background()
	members := memrepo.NewCircleMemberRepository()
	for _, m := range []entity.CircleMember{
		{CircleID: "c1", UserID: "admin", Role: entity.CircleRoleAdmin},
		{CircleID: "c1", UserID: "member", Role: entity.CircleRoleMember},
		{CircleID: "c1", UserID: "applicant", Role: entity.CircleRoleVisitor},
	} {
		m := m
		if err := members.Upsert(ctx, &m); err != nil {
			t.Fatal(err)
		}
	}
	h := host{members: members}

	for _, tc := range []struct {
		name, circle, user string
		want               bool
	}{
		{"サークルの管理者は管理者", "c1", "admin", true},
		{"一般メンバーは管理者ではない", "c1", "member", false},
		{"参加申請中の人は管理者ではない", "c1", "applicant", false},
		{"サークルに属さない人は、エラーにせず管理者ではない", "c1", "stranger", false},
		{"別のサークルの管理者は、このサークルの管理者ではない", "c2", "admin", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := h.IsAdmin(ctx, tc.circle, tc.user)
			if err != nil || got != tc.want {
				t.Errorf("%v のはず: %v %v", tc.want, got, err)
			}
		})
	}
}

// TestLineGroups_ミニアプリに渡すLINEグループの連携状況: 告知の予約ができるサークルかを判定するための橋渡し。
func TestLineGroups_ミニアプリに渡すLINEグループの連携状況(t *testing.T) {
	ctx := context.Background()
	repo := memrepo.NewCircleLineGroupRepository()
	if err := repo.Link(ctx, "circle-1", "C-group-1"); err != nil {
		t.Fatal(err)
	}
	g := lineGroups{repo: repo}

	t.Run("グループを連携済みのサークルは、連携済みと答える", func(t *testing.T) {
		ok, err := g.IsLinked(ctx, "circle-1")
		if err != nil || !ok {
			t.Errorf("連携済みのはず: %v, %v", ok, err)
		}
	})

	t.Run("グループを連携していないサークルは、エラーにせず未連携と答える", func(t *testing.T) {
		ok, err := g.IsLinked(ctx, "circle-2")
		if err != nil || ok {
			t.Errorf("未連携のはず: %v, %v", ok, err)
		}
	})
}

// TestGroupSender_サークルのLINEグループへの送信: 告知の予約を、サークルが連携したグループへ push で届ける橋渡し。
func TestGroupSender_サークルのLINEグループへの送信(t *testing.T) {
	ctx := context.Background()
	groups := memrepo.NewCircleLineGroupRepository()
	if err := groups.Link(ctx, "circle-1", "C-group-1"); err != nil {
		t.Fatal(err)
	}

	t.Run("連携したグループの ID を宛先に、文面をそのまま送る", func(t *testing.T) {
		p := &fakePusher{}
		err := groupSender{groups: groups, pusher: p}.SendToGroup(ctx, "circle-1", "告知です")
		if err != nil || len(p.to) != 1 || p.to[0] != "C-group-1" || p.text[0] != "告知です" {
			t.Errorf("err = %v, 宛先 = %v, 文面 = %v", err, p.to, p.text)
		}
	})

	t.Run("グループを連携していないサークルには、送らずエラーを返す(再試行・記録のため)", func(t *testing.T) {
		p := &fakePusher{}
		err := groupSender{groups: groups, pusher: p}.SendToGroup(ctx, "circle-2", "告知です")
		if err == nil || len(p.to) != 0 {
			t.Errorf("err = %v, 送信 = %v", err, p.to)
		}
	})

	t.Run("LINE への送信に失敗したら、エラーを返す", func(t *testing.T) {
		p := &fakePusher{err: errors.New("429")}
		if err := (groupSender{groups: groups, pusher: p}).SendToGroup(ctx, "circle-1", "告知です"); err == nil {
			t.Error("エラーになるはず")
		}
	})
}
