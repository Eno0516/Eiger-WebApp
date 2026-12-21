package event_test

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"github.com/enoro/eiger-webapp/miniapps/event/backend/internal/domain"
	"github.com/enoro/eiger-webapp/miniapps/event/backend/internal/domain/entity"
	"github.com/enoro/eiger-webapp/miniapps/event/backend/internal/domain/repository"
	"github.com/enoro/eiger-webapp/miniapps/event/backend/internal/testutil"
	"github.com/enoro/eiger-webapp/miniapps/event/backend/internal/usecase/event"
)

// participationEnv は、質問が 2 つ(一言コメント=任意 / レンタルの有無=必須)のイベントを 1 つ用意する。
type participationEnv struct {
	*testutil.Env
	EventID string
	Comment string // 一言コメントの質問 ID
	Rental  string // レンタルの有無の質問 ID
}

func newParticipationEnv(t *testing.T) *participationEnv {
	t.Helper()
	ctx := context.Background()
	e := testutil.NewEnv()
	e.Members.AddMember(testutil.CircleID, "member-2")
	e.Nicknames["member-2"] = "つぎのひと"
	created, err := newCreate(e).Execute(ctx, validInput(testutil.Admin))
	if err != nil {
		t.Fatal(err)
	}
	qs, err := event.NewSetQuestions(e.Events, e.EventQuestions, e.Participations, e.Members, e.IDs).
		Execute(ctx, event.SetQuestionsInput{EventID: created.ID, MemberID: testutil.Admin, Questions: standardQuestions()})
	if err != nil {
		t.Fatal(err)
	}
	return &participationEnv{Env: e, EventID: created.ID, Comment: qs[0].ID, Rental: qs[1].ID}
}

func (p *participationEnv) apply() *event.ApplyUseCase {
	return event.NewApply(p.Events, p.EventQuestions, p.Participations, p.Members, p.Clock)
}

func (p *participationEnv) get() *event.GetUseCase {
	return event.NewGet(p.Events, p.EventQuestions, p.Participations, p.Members, p.Nicknames)
}

func (p *participationEnv) answers(rental string) map[string][]string {
	return map[string][]string{p.Rental: {rental}}
}

// setStatus は、管理者が状態を決めた後の状態を作る(状態の変更そのものは、別の機能で作る)。
func (p *participationEnv) setStatus(t *testing.T, userID string, status entity.ParticipationStatus) {
	t.Helper()
	pt, err := p.Participations.Find(context.Background(), p.EventID, userID)
	if err != nil {
		t.Fatal(err)
	}
	_ = p.Participations.Delete(context.Background(), p.EventID, userID)
	pt.Status = status
	if err := p.Participations.Create(context.Background(), pt); err != nil {
		t.Fatal(err)
	}
}

func TestApply(t *testing.T) {
	ctx := context.Background()

	t.Run("正常系", func(t *testing.T) {
		t.Run("メンバーは、回答つきで参加を申し込める(申込中になる)", func(t *testing.T) {
			p := newParticipationEnv(t)
			in := event.ApplyInput{EventID: p.EventID, MemberID: testutil.Member1, Answers: map[string][]string{p.Rental: {"あり"}, p.Comment: {" よろしく "}}}
			if err := p.apply().Execute(ctx, in); err != nil {
				t.Fatal(err)
			}
			got, _ := p.Participations.Find(ctx, p.EventID, testutil.Member1)
			if got.Status != entity.StatusApplied || !got.CreatedAt.Equal(p.Clock.T) ||
				!reflect.DeepEqual(got.Answers, map[string][]string{p.Rental: {"あり"}, p.Comment: {"よろしく"}}) {
				t.Errorf("申込中・整えた回答のはず: %+v", got)
			}
		})
		t.Run("管理者も、メンバーとして申し込める", func(t *testing.T) {
			p := newParticipationEnv(t)
			if err := p.apply().Execute(ctx, event.ApplyInput{EventID: p.EventID, MemberID: testutil.Admin, Answers: p.answers("なし")}); err != nil {
				t.Error(err)
			}
		})
		t.Run("申込が入ると、質問は変更できなくなる", func(t *testing.T) {
			p := newParticipationEnv(t)
			_ = p.apply().Execute(ctx, event.ApplyInput{EventID: p.EventID, MemberID: testutil.Member1, Answers: p.answers("あり")})
			_, err := event.NewSetQuestions(p.Events, p.EventQuestions, p.Participations, p.Members, p.IDs).
				Execute(ctx, event.SetQuestionsInput{EventID: p.EventID, MemberID: testutil.Admin, Questions: nil})
			if !errors.Is(err, domain.ErrQuestionsLocked) {
				t.Errorf("ErrQuestionsLocked を期待: %v", err)
			}
		})
	})

	t.Run("異常系", func(t *testing.T) {
		t.Run("同じイベントに 2 回は申し込めない", func(t *testing.T) {
			p := newParticipationEnv(t)
			in := event.ApplyInput{EventID: p.EventID, MemberID: testutil.Member1, Answers: p.answers("あり")}
			_ = p.apply().Execute(ctx, in)
			if err := p.apply().Execute(ctx, in); !errors.Is(err, domain.ErrAlreadyApplied) {
				t.Errorf("ErrAlreadyApplied を期待: %v", err)
			}
		})
		t.Run("必須の質問に答えていないと、申し込めず、何も残らない", func(t *testing.T) {
			p := newParticipationEnv(t)
			err := p.apply().Execute(ctx, event.ApplyInput{EventID: p.EventID, MemberID: testutil.Member1, Answers: map[string][]string{p.Comment: {"あ"}}})
			if !errors.Is(err, domain.ErrAnswerRequired) {
				t.Errorf("ErrAnswerRequired を期待: %v", err)
			}
			if has, _ := p.Participations.HasApplications(ctx, p.EventID); has {
				t.Error("申込は残らないはず")
			}
		})
		t.Run("選択肢にない回答では、申し込めない", func(t *testing.T) {
			p := newParticipationEnv(t)
			err := p.apply().Execute(ctx, event.ApplyInput{EventID: p.EventID, MemberID: testutil.Member1, Answers: p.answers("たぶん")})
			if !errors.Is(err, domain.ErrInvalidAnswer) {
				t.Errorf("ErrInvalidAnswer を期待: %v", err)
			}
		})
		t.Run("サークルのメンバーでない人は、申し込めない", func(t *testing.T) {
			p := newParticipationEnv(t)
			err := p.apply().Execute(ctx, event.ApplyInput{EventID: p.EventID, MemberID: testutil.Outsider, Answers: p.answers("あり")})
			if !errors.Is(err, domain.ErrNotMember) {
				t.Errorf("ErrNotMember を期待: %v", err)
			}
		})
		t.Run("存在しないイベントには、申し込めない", func(t *testing.T) {
			p := newParticipationEnv(t)
			err := p.apply().Execute(ctx, event.ApplyInput{EventID: "none", MemberID: testutil.Member1})
			if !errors.Is(err, domain.ErrNotFound) {
				t.Errorf("ErrNotFound を期待: %v", err)
			}
		})
	})
}

// replacingQuestions は、最初に質問を読まれた直後に、管理者が質問を置き換えた状況を作る。
type replacingQuestions struct {
	repository.EventQuestionRepository
	replaceWith []entity.Question
	done        bool
}

func (r *replacingQuestions) ListByEvent(ctx context.Context, eventID string) ([]entity.Question, error) {
	got, err := r.EventQuestionRepository.ListByEvent(ctx, eventID)
	if !r.done {
		r.done = true
		_ = r.EventQuestionRepository.Replace(ctx, eventID, r.replaceWith)
	}
	return got, err
}

func TestApply_検証してから保存するまでの間に質問が置き換わった場合(t *testing.T) {
	ctx := context.Background()
	p := newParticipationEnv(t)
	questions := &replacingQuestions{
		EventQuestionRepository: p.EventQuestions,
		replaceWith:             []entity.Question{{ID: "new-q", QuestionDraft: entity.QuestionDraft{Label: "新しい質問", Kind: entity.KindText}}},
	}
	uc := event.NewApply(p.Events, questions, p.Participations, p.Members, p.Clock)

	err := uc.Execute(ctx, event.ApplyInput{EventID: p.EventID, MemberID: testutil.Member1, Answers: p.answers("あり")})
	if !errors.Is(err, domain.ErrQuestionsChanged) {
		t.Errorf("ErrQuestionsChanged を期待: %v", err)
	}
	t.Run("古い質問への回答は残らず、やり直して申し込める", func(t *testing.T) {
		if has, _ := p.Participations.HasApplications(ctx, p.EventID); has {
			t.Error("申込は取り消されているはず")
		}
		retry := event.NewApply(p.Events, p.EventQuestions, p.Participations, p.Members, p.Clock)
		if err := retry.Execute(ctx, event.ApplyInput{EventID: p.EventID, MemberID: testutil.Member1}); err != nil {
			t.Errorf("新しい質問で申し込めるはず: %v", err)
		}
	})
}

func TestUpdateAnswers(t *testing.T) {
	ctx := context.Background()
	update := func(p *participationEnv) *event.UpdateAnswersUseCase {
		return event.NewUpdateAnswers(p.Events, p.EventQuestions, p.Participations, p.Members, p.Clock)
	}
	applied := func(t *testing.T) *participationEnv {
		t.Helper()
		p := newParticipationEnv(t)
		if err := p.apply().Execute(ctx, event.ApplyInput{EventID: p.EventID, MemberID: testutil.Member1, Answers: p.answers("あり")}); err != nil {
			t.Fatal(err)
		}
		return p
	}

	t.Run("正常系", func(t *testing.T) {
		t.Run("申込中の人は、自分の回答を変えられる(状態は変わらない)", func(t *testing.T) {
			p := applied(t)
			if err := update(p).Execute(ctx, event.UpdateAnswersInput{EventID: p.EventID, MemberID: testutil.Member1, Answers: p.answers("なし")}); err != nil {
				t.Fatal(err)
			}
			got, _ := p.Participations.Find(ctx, p.EventID, testutil.Member1)
			if got.Status != entity.StatusApplied || got.Answers[p.Rental][0] != "なし" {
				t.Errorf("回答だけ変わるはず: %+v", got)
			}
		})
		t.Run("参加可の人も、自分の回答を変えられる(参加可のまま)", func(t *testing.T) {
			p := applied(t)
			p.setStatus(t, testutil.Member1, entity.StatusConfirmed)
			if err := update(p).Execute(ctx, event.UpdateAnswersInput{EventID: p.EventID, MemberID: testutil.Member1, Answers: p.answers("なし")}); err != nil {
				t.Fatal(err)
			}
			got, _ := p.Participations.Find(ctx, p.EventID, testutil.Member1)
			if got.Status != entity.StatusConfirmed {
				t.Errorf("参加可のままのはず: %+v", got)
			}
		})
	})

	t.Run("異常系", func(t *testing.T) {
		t.Run("見送りの人は、回答を変えられない", func(t *testing.T) {
			p := applied(t)
			p.setStatus(t, testutil.Member1, entity.StatusRejected)
			err := update(p).Execute(ctx, event.UpdateAnswersInput{EventID: p.EventID, MemberID: testutil.Member1, Answers: p.answers("なし")})
			if !errors.Is(err, domain.ErrApplicationClosed) {
				t.Errorf("ErrApplicationClosed を期待: %v", err)
			}
		})
		t.Run("申し込んでいない人は、回答を変えられない", func(t *testing.T) {
			p := applied(t)
			err := update(p).Execute(ctx, event.UpdateAnswersInput{EventID: p.EventID, MemberID: "member-2", Answers: p.answers("なし")})
			if !errors.Is(err, domain.ErrNotApplied) {
				t.Errorf("ErrNotApplied を期待: %v", err)
			}
		})
		t.Run("必須の質問を空にはできず、前の回答が残る", func(t *testing.T) {
			p := applied(t)
			err := update(p).Execute(ctx, event.UpdateAnswersInput{EventID: p.EventID, MemberID: testutil.Member1, Answers: nil})
			if !errors.Is(err, domain.ErrAnswerRequired) {
				t.Errorf("ErrAnswerRequired を期待: %v", err)
			}
			got, _ := p.Participations.Find(ctx, p.EventID, testutil.Member1)
			if got.Answers[p.Rental][0] != "あり" {
				t.Errorf("前の回答のままのはず: %+v", got)
			}
		})
		t.Run("サークルのメンバーでない人は、変えられない", func(t *testing.T) {
			p := applied(t)
			err := update(p).Execute(ctx, event.UpdateAnswersInput{EventID: p.EventID, MemberID: testutil.Outsider, Answers: p.answers("なし")})
			if !errors.Is(err, domain.ErrNotMember) {
				t.Errorf("ErrNotMember を期待: %v", err)
			}
		})
	})
}

func TestGet(t *testing.T) {
	ctx := context.Background()
	view := func(p *participationEnv, who string) (event.View, error) {
		return p.get().Execute(ctx, event.GetInput{EventID: p.EventID, MemberID: who})
	}
	// member-1 が申込中、member-2 が参加可、admin が参加可、という状態を作る(申し込んだ順は member-2 → admin)。
	setup := func(t *testing.T) *participationEnv {
		t.Helper()
		p := newParticipationEnv(t)
		for _, who := range []string{"member-2", testutil.Admin, testutil.Member1} {
			if err := p.apply().Execute(ctx, event.ApplyInput{EventID: p.EventID, MemberID: who, Answers: p.answers("あり")}); err != nil {
				t.Fatal(err)
			}
			p.Clock.T = p.Clock.T.Add(1) // 申し込んだ順を分ける
		}
		p.setStatus(t, "member-2", entity.StatusConfirmed)
		p.setStatus(t, testutil.Admin, entity.StatusConfirmed)
		return p
	}

	t.Run("未申込の人には、告知と質問が見え、参加者限定の内容は見えない", func(t *testing.T) {
		p := newParticipationEnv(t)
		v, err := view(p, testutil.Member1)
		if err != nil {
			t.Fatal(err)
		}
		if v.State != event.StateNotApplied || v.Title != "新歓BBQ" || v.Description != "みんなで焼肉" ||
			len(v.Questions) != 2 || v.MyAnswers != nil || v.Participant != nil {
			t.Errorf("告知と質問だけのはず: %+v", v)
		}
	})

	t.Run("申込中の人には、自分の回答が見え、参加者限定の内容は見えない", func(t *testing.T) {
		p := setup(t)
		v, err := view(p, testutil.Member1)
		if err != nil {
			t.Fatal(err)
		}
		if v.State != event.StateApplied || len(v.Questions) != 2 || v.MyAnswers[p.Rental][0] != "あり" || v.Participant != nil {
			t.Errorf("申込中の見え方のはず: %+v", v)
		}
	})

	t.Run("参加可の人には、参加者限定の案内・LINE グループの URL・参加可の人のあだ名が見える", func(t *testing.T) {
		p := setup(t)
		url := "https://line.me/ti/g/abc"
		ev, _ := p.Events.FindByID(ctx, p.EventID)
		ev.LineGroupURL = &url
		_ = p.Events.Save(ctx, ev)

		v, err := view(p, "member-2")
		if err != nil {
			t.Fatal(err)
		}
		if v.State != event.StateConfirmed || v.Participant == nil {
			t.Fatalf("参加可の見え方のはず: %+v", v)
		}
		if v.Participant.Notes != "13時に駅前集合" || v.Participant.LineGroupURL == nil || *v.Participant.LineGroupURL != url {
			t.Errorf("案内と URL が見えるはず: %+v", v.Participant)
		}
		// 参加可の人だけ(申込中の member-1 は入らない)。本名ではなく、あだ名。
		if !reflect.DeepEqual(v.Participant.Participants, []string{"つぎのひと", "かんり"}) {
			t.Errorf("参加可の 2 人のあだ名のはず: %+v", v.Participant.Participants)
		}
	})

	t.Run("あだ名が分からない人は、「名前未設定」と表示される", func(t *testing.T) {
		p := setup(t)
		delete(p.Nicknames, "member-2")
		v, _ := view(p, testutil.Admin)
		if !reflect.DeepEqual(v.Participant.Participants, []string{"名前未設定", "かんり"}) {
			t.Errorf("got %+v", v.Participant.Participants)
		}
	})

	t.Run("見送りの人には、結果だけが見え、質問・回答・参加者限定の内容は見えない", func(t *testing.T) {
		p := setup(t)
		p.setStatus(t, testutil.Member1, entity.StatusRejected)
		v, err := view(p, testutil.Member1)
		if err != nil {
			t.Fatal(err)
		}
		if v.State != event.StateRejected || v.Title == "" || v.Questions != nil || v.MyAnswers != nil || v.Participant != nil {
			t.Errorf("結果だけのはず: %+v", v)
		}
	})

	t.Run("他の人の回答は、見えない", func(t *testing.T) {
		p := setup(t)
		v, _ := view(p, "member-2")
		if !reflect.DeepEqual(v.MyAnswers, map[string][]string{p.Rental: {"あり"}}) {
			t.Errorf("自分の回答だけのはず: %+v", v.MyAnswers)
		}
	})

	t.Run("サークルのメンバーでない人は、見られない", func(t *testing.T) {
		p := newParticipationEnv(t)
		if _, err := view(p, testutil.Outsider); !errors.Is(err, domain.ErrNotMember) {
			t.Errorf("ErrNotMember を期待: %v", err)
		}
	})

	t.Run("存在しないイベントは、見つからない", func(t *testing.T) {
		p := newParticipationEnv(t)
		if _, err := p.get().Execute(ctx, event.GetInput{EventID: "none", MemberID: testutil.Member1}); !errors.Is(err, domain.ErrNotFound) {
			t.Errorf("ErrNotFound を期待: %v", err)
		}
	})
}
