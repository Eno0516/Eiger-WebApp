package httphandler_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/enoro/eiger-webapp/miniapps/event/backend/internal/domain/entity"
	httphandler "github.com/enoro/eiger-webapp/miniapps/event/backend/internal/handler/http"
	"github.com/enoro/eiger-webapp/miniapps/event/backend/internal/testutil"
	"github.com/enoro/eiger-webapp/miniapps/event/backend/internal/usecase/event"
	"github.com/enoro/eiger-webapp/miniapps/event/backend/internal/usecase/membership"
)

// headerIdentity は、本体の JWT ミドルウェアの代わりに、ヘッダーから「誰か」を取り出す fake。
type headerIdentity struct{}

func (headerIdentity) MemberID(r *http.Request) (string, bool) {
	id := r.Header.Get("X-Test-Member")
	return id, id != ""
}

type failingDirectory struct{}

func (failingDirectory) IsMember(context.Context, string, string) (bool, error) {
	return false, errors.New("db down: secret-detail")
}
func (failingDirectory) IsAdmin(context.Context, string, string) (bool, error) {
	return false, errors.New("db down: secret-detail")
}

func newHandler(e *testutil.Env, dir membership.Directory) http.Handler {
	return httphandler.New(httphandler.UseCases{
		Create:                 event.NewCreate(e.Events, e.DefaultQuestions, e.EventQuestions, dir, e.Clock, e.IDs),
		List:                   event.NewList(e.Events, dir),
		Get:                    event.NewGet(e.Events, e.EventQuestions, e.Participations, dir, e.Nicknames),
		SetDefaultQuestions:    event.NewSetDefaultQuestions(e.DefaultQuestions, dir),
		ListDefaultQuestions:   event.NewListDefaultQuestions(e.DefaultQuestions, dir),
		SetQuestions:           event.NewSetQuestions(e.Events, e.EventQuestions, e.Participations, dir, e.IDs),
		ListQuestions:          event.NewListQuestions(e.Events, e.EventQuestions, dir),
		Apply:                  event.NewApply(e.Events, e.EventQuestions, e.Participations, dir, e.Clock),
		UpdateAnswers:          event.NewUpdateAnswers(e.Events, e.EventQuestions, e.Participations, dir, e.Clock),
		Confirm:                event.NewConfirm(e.Events, dir, e.Clock),
		ListParticipants:       event.NewListParticipants(e.Events, e.Participations, dir, e.Nicknames),
		DecideParticipants:     event.NewDecideParticipants(e.Events, e.Participations, dir, e.Clock, e.Messenger),
		ScheduleAnnouncement:   event.NewScheduleAnnouncement(e.Events, e.Announcements, e.LineGroups, dir, e.Clock, e.IDs),
		RescheduleAnnouncement: event.NewRescheduleAnnouncement(e.Events, e.Announcements, dir, e.Clock),
		CancelAnnouncement:     event.NewCancelAnnouncement(e.Events, e.Announcements, dir, e.Clock),
		ListAnnouncements:      event.NewListAnnouncements(e.Events, e.Announcements, e.LineGroups, dir),
	}, headerIdentity{})
}

// call はリクエストを送り、ステータスと JSON(オブジェクト)を返す。member が空なら未認証。
func call(t *testing.T, h http.Handler, method, path, member, body string) (int, map[string]any) {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if member != "" {
		req.Header.Set("X-Test-Member", member)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	var out map[string]any
	if rec.Body.Len() > 0 {
		if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
			t.Fatalf("レスポンスが JSON ではない: %q", rec.Body.String())
		}
	}
	return rec.Code, out
}

func errorCode(body map[string]any) string {
	e, _ := body["error"].(map[string]any)
	code, _ := e["code"].(string)
	return code
}

const createBody = `{"title":"新歓BBQ","date":"2026-12-24","description":"みんなで焼肉","participantNotes":"13時に駅前集合","lineGroupUrl":"https://line.me/ti/g/abc"}`

const questionsBody = `{"questions":[
 {"label":"一言コメント","kind":"text"},
 {"label":"レンタルの有無","kind":"single_select","options":["あり","なし"],"required":true}]}`

// seed は、管理者がイベントを作り、質問を設定した状態にして、イベントと質問の ID を返す。
func seed(t *testing.T, e *testutil.Env, h http.Handler) (eventID, commentID, rentalID string) {
	t.Helper()
	status, body := call(t, h, "POST", "/circles/circle-1/events", testutil.Admin, createBody)
	if status != 201 {
		t.Fatalf("イベントを作れない: %d %v", status, body)
	}
	eventID, _ = body["id"].(string)
	status, body = call(t, h, "PUT", "/events/"+eventID+"/questions", testutil.Admin, questionsBody)
	if status != 200 {
		t.Fatalf("質問を設定できない: %d %v", status, body)
	}
	qs, _ := body["questions"].([]any)
	commentID, _ = qs[0].(map[string]any)["id"].(string)
	rentalID, _ = qs[1].(map[string]any)["id"].(string)
	return
}

func TestAuth(t *testing.T) {
	e := testutil.NewEnv()
	status, body := call(t, newHandler(e, e.Members), "GET", "/circles/circle-1/events", "", "")
	if status != 401 || errorCode(body) != "UNAUTHORIZED" {
		t.Errorf("本人確認できないリクエストは 401 UNAUTHORIZED のはず: %d %v", status, body)
	}
}

func TestCreate(t *testing.T) {
	t.Run("管理者は作れ、201 とイベントの内容が返る", func(t *testing.T) {
		e := testutil.NewEnv()
		status, body := call(t, newHandler(e, e.Members), "POST", "/circles/circle-1/events", testutil.Admin, createBody)
		if status != 201 {
			t.Fatalf("201 のはず: %d %v", status, body)
		}
		if body["id"] != "id-1" || body["circleId"] != "circle-1" || body["title"] != "新歓BBQ" || body["date"] != "2026-12-24" ||
			body["participantNotes"] != "13時に駅前集合" || body["lineGroupUrl"] != "https://line.me/ti/g/abc" {
			t.Errorf("内容が想定と違う: %v", body)
		}
	})

	t.Run("LINE グループの URL は、無くても作れる(null で返る)", func(t *testing.T) {
		e := testutil.NewEnv()
		status, body := call(t, newHandler(e, e.Members), "POST", "/circles/circle-1/events", testutil.Admin, `{"title":"t","date":"2026-12-24"}`)
		if status != 201 || body["lineGroupUrl"] != nil {
			t.Errorf("201 で lineGroupUrl は null のはず: %d %v", status, body)
		}
	})

	cases := []struct {
		name, member, body string
		status             int
		code               string
	}{
		{"一般メンバーは 403", testutil.Member1, createBody, 403, "NOT_ADMIN"},
		{"タイトルが空だと 400", testutil.Admin, `{"title":" ","date":"2026-12-24"}`, 400, "TITLE_REQUIRED"},
		{"日付が無いと 400", testutil.Admin, `{"title":"t"}`, 400, "DATE_REQUIRED"},
		{"日付の形式が不正だと 400", testutil.Admin, `{"title":"t","date":"12/24"}`, 400, "INVALID_REQUEST"},
		{"LINE グループの URL が不正だと 400", testutil.Admin, `{"title":"t","date":"2026-12-24","lineGroupUrl":"http://x"}`, 400, "INVALID_LINE_GROUP_URL"},
		{"JSON が壊れていると 400", testutil.Admin, `{`, 400, "INVALID_REQUEST"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			e := testutil.NewEnv()
			status, body := call(t, newHandler(e, e.Members), "POST", "/circles/circle-1/events", c.member, c.body)
			if status != c.status || errorCode(body) != c.code {
				t.Errorf("%d %s のはず: %d %v", c.status, c.code, status, body)
			}
		})
	}
}

func TestList(t *testing.T) {
	t.Run("メンバーは一覧を見られ、参加者限定の項目は含まれない", func(t *testing.T) {
		e := testutil.NewEnv()
		h := newHandler(e, e.Members)
		seed(t, e, h)
		status, body := call(t, h, "GET", "/circles/circle-1/events", testutil.Member1, "")
		list, _ := body["events"].([]any)
		if status != 200 || len(list) != 1 {
			t.Fatalf("200 で 1 件のはず: %d %v", status, body)
		}
		first, _ := list[0].(map[string]any)
		if first["title"] != "新歓BBQ" || first["date"] != "2026-12-24" {
			t.Errorf("内容が想定と違う: %v", first)
		}
		for _, secret := range []string{"participantNotes", "lineGroupUrl"} {
			if _, ok := first[secret]; ok {
				t.Errorf("%s は一覧に含めてはいけない", secret)
			}
		}
	})

	t.Run("サークルのメンバーでない人は 403", func(t *testing.T) {
		e := testutil.NewEnv()
		status, body := call(t, newHandler(e, e.Members), "GET", "/circles/circle-1/events", testutil.Outsider, "")
		if status != 403 || errorCode(body) != "NOT_MEMBER" {
			t.Errorf("403 NOT_MEMBER のはず: %d %v", status, body)
		}
	})
}

func TestQuestions(t *testing.T) {
	t.Run("標準の質問は、管理者が設定・取得でき、一般メンバーは 403", func(t *testing.T) {
		e := testutil.NewEnv()
		h := newHandler(e, e.Members)
		if status, body := call(t, h, "PUT", "/circles/circle-1/default-questions", testutil.Admin, questionsBody); status != 200 {
			t.Fatalf("200 のはず: %d %v", status, body)
		}
		status, body := call(t, h, "GET", "/circles/circle-1/default-questions", testutil.Admin, "")
		qs, _ := body["questions"].([]any)
		if status != 200 || len(qs) != 2 {
			t.Errorf("2 件のはず: %d %v", status, body)
		}
		status, body = call(t, h, "GET", "/circles/circle-1/default-questions", testutil.Member1, "")
		if status != 403 || errorCode(body) != "NOT_ADMIN" {
			t.Errorf("403 NOT_ADMIN のはず: %d %v", status, body)
		}
	})

	t.Run("標準の質問を設定してから作ったイベントには、その質問が付く", func(t *testing.T) {
		e := testutil.NewEnv()
		h := newHandler(e, e.Members)
		call(t, h, "PUT", "/circles/circle-1/default-questions", testutil.Admin, questionsBody)
		_, created := call(t, h, "POST", "/circles/circle-1/events", testutil.Admin, createBody)
		status, body := call(t, h, "GET", "/events/"+created["id"].(string)+"/questions", testutil.Member1, "")
		qs, _ := body["questions"].([]any)
		if status != 200 || len(qs) != 2 {
			t.Errorf("2 件のはず: %d %v", status, body)
		}
	})

	t.Run("選択式で選択肢がないと 400", func(t *testing.T) {
		e := testutil.NewEnv()
		status, body := call(t, newHandler(e, e.Members), "PUT", "/circles/circle-1/default-questions", testutil.Admin,
			`{"questions":[{"label":"x","kind":"single_select"}]}`)
		if status != 400 || errorCode(body) != "OPTIONS_REQUIRED" {
			t.Errorf("400 OPTIONS_REQUIRED のはず: %d %v", status, body)
		}
	})

	t.Run("申込が入った後に質問を変えようとすると 409", func(t *testing.T) {
		e := testutil.NewEnv()
		h := newHandler(e, e.Members)
		id, _, rental := seed(t, e, h)
		call(t, h, "POST", "/events/"+id+"/application", testutil.Member1, `{"answers":{"`+rental+`":["あり"]}}`)
		status, body := call(t, h, "PUT", "/events/"+id+"/questions", testutil.Admin, `{"questions":[]}`)
		if status != 409 || errorCode(body) != "QUESTIONS_LOCKED" {
			t.Errorf("409 QUESTIONS_LOCKED のはず: %d %v", status, body)
		}
	})
}

func TestApply(t *testing.T) {
	t.Run("メンバーは申し込める(201)。2 回目は 409", func(t *testing.T) {
		e := testutil.NewEnv()
		h := newHandler(e, e.Members)
		id, _, rental := seed(t, e, h)
		body := `{"answers":{"` + rental + `":["あり"]}}`
		if status, b := call(t, h, "POST", "/events/"+id+"/application", testutil.Member1, body); status != 201 {
			t.Fatalf("201 のはず: %d %v", status, b)
		}
		status, b := call(t, h, "POST", "/events/"+id+"/application", testutil.Member1, body)
		if status != 409 || errorCode(b) != "ALREADY_APPLIED" {
			t.Errorf("409 ALREADY_APPLIED のはず: %d %v", status, b)
		}
	})

	t.Run("必須の質問に答えていないと 400", func(t *testing.T) {
		e := testutil.NewEnv()
		h := newHandler(e, e.Members)
		id, _, _ := seed(t, e, h)
		status, b := call(t, h, "POST", "/events/"+id+"/application", testutil.Member1, `{"answers":{}}`)
		if status != 400 || errorCode(b) != "ANSWER_REQUIRED" {
			t.Errorf("400 ANSWER_REQUIRED のはず: %d %v", status, b)
		}
	})

	t.Run("メンバーでない人は 403、存在しないイベントは 404", func(t *testing.T) {
		e := testutil.NewEnv()
		h := newHandler(e, e.Members)
		id, _, _ := seed(t, e, h)
		if status, b := call(t, h, "POST", "/events/"+id+"/application", testutil.Outsider, `{}`); status != 403 || errorCode(b) != "NOT_MEMBER" {
			t.Errorf("403 NOT_MEMBER のはず: %d %v", status, b)
		}
		if status, b := call(t, h, "POST", "/events/none/application", testutil.Member1, `{}`); status != 404 || errorCode(b) != "NOT_FOUND" {
			t.Errorf("404 NOT_FOUND のはず: %d %v", status, b)
		}
	})

	t.Run("回答を変更できる(204)。申し込んでいない人は 409", func(t *testing.T) {
		e := testutil.NewEnv()
		h := newHandler(e, e.Members)
		id, _, rental := seed(t, e, h)
		call(t, h, "POST", "/events/"+id+"/application", testutil.Member1, `{"answers":{"`+rental+`":["あり"]}}`)
		if status, b := call(t, h, "PUT", "/events/"+id+"/application", testutil.Member1, `{"answers":{"`+rental+`":["なし"]}}`); status != 204 {
			t.Fatalf("204 のはず: %d %v", status, b)
		}
		_, view := call(t, h, "GET", "/events/"+id, testutil.Member1, "")
		if view["myAnswers"].(map[string]any)[rental].([]any)[0] != "なし" {
			t.Errorf("変更後の回答のはず: %v", view["myAnswers"])
		}
		status, b := call(t, h, "PUT", "/events/"+id+"/application", testutil.Admin, `{"answers":{"`+rental+`":["なし"]}}`)
		if status != 409 || errorCode(b) != "NOT_APPLIED" {
			t.Errorf("409 NOT_APPLIED のはず: %d %v", status, b)
		}
	})
}

func TestGet_見る人の状態で内容が変わる(t *testing.T) {
	e := testutil.NewEnv()
	e.Members.AddMember(testutil.CircleID, "member-2")
	e.Nicknames["member-2"] = "つぎのひと"
	h := newHandler(e, e.Members)
	id, _, rental := seed(t, e, h)
	apply := `{"answers":{"` + rental + `":["あり"]}}`

	t.Run("未申込: 告知と質問が見え、参加者限定の内容は null", func(t *testing.T) {
		status, v := call(t, h, "GET", "/events/"+id, testutil.Member1, "")
		qs, _ := v["questions"].([]any)
		if status != 200 || v["state"] != "not_applied" || v["description"] != "みんなで焼肉" || len(qs) != 2 || v["participant"] != nil {
			t.Errorf("未申込の見え方のはず: %d %v", status, v)
		}
		if _, leaked := v["participantNotes"]; leaked {
			t.Error("参加者限定の案内を、トップレベルに出してはいけない")
		}
	})

	call(t, h, "POST", "/events/"+id+"/application", testutil.Member1, apply)
	call(t, h, "POST", "/events/"+id+"/application", "member-2", apply)

	t.Run("申込中: 自分の回答が見え、参加者限定の内容は null", func(t *testing.T) {
		_, v := call(t, h, "GET", "/events/"+id, testutil.Member1, "")
		if v["state"] != "applied" || v["participant"] != nil || v["myAnswers"].(map[string]any)[rental] == nil {
			t.Errorf("申込中の見え方のはず: %v", v)
		}
	})

	// 管理者が member-2 を参加可にした状態を作る(状態の変更そのものは、別の機能)。
	p, _ := e.Participations.Find(context.Background(), id, "member-2")
	_ = e.Participations.Delete(context.Background(), id, "member-2")
	p.Status = entity.StatusConfirmed
	_ = e.Participations.Create(context.Background(), p)

	t.Run("参加可: 参加者限定の案内・URL・参加可の人のあだ名が見える", func(t *testing.T) {
		status, v := call(t, h, "GET", "/events/"+id, "member-2", "")
		part, _ := v["participant"].(map[string]any)
		names, _ := part["participants"].([]any)
		if status != 200 || v["state"] != "confirmed" || part["notes"] != "13時に駅前集合" ||
			part["lineGroupUrl"] != "https://line.me/ti/g/abc" || len(names) != 1 || names[0] != "つぎのひと" {
			t.Errorf("参加可の見え方のはず: %d %v", status, v)
		}
	})

	t.Run("同じイベントでも、申込中の人には参加者限定の内容を返さない", func(t *testing.T) {
		_, v := call(t, h, "GET", "/events/"+id, testutil.Member1, "")
		if v["participant"] != nil {
			t.Errorf("null のはず: %v", v["participant"])
		}
	})

	t.Run("メンバーでない人は 403", func(t *testing.T) {
		status, v := call(t, h, "GET", "/events/"+id, testutil.Outsider, "")
		if status != 403 || errorCode(v) != "NOT_MEMBER" {
			t.Errorf("403 NOT_MEMBER のはず: %d %v", status, v)
		}
	})
}

func TestInternalError_内部の詳細をレスポンスに出さない(t *testing.T) {
	e := testutil.NewEnv()
	req := httptest.NewRequest("GET", "/circles/circle-1/events", nil)
	req.Header.Set("X-Test-Member", testutil.Member1)
	rec := httptest.NewRecorder()
	newHandler(e, failingDirectory{}).ServeHTTP(rec, req)
	if rec.Code != 500 || strings.Contains(rec.Body.String(), "secret-detail") || !strings.Contains(rec.Body.String(), "INTERNAL") {
		t.Errorf("500 INTERNAL で、詳細を含まないはず: %d %s", rec.Code, rec.Body.String())
	}
}

func TestParticipants(t *testing.T) {
	setup := func(t *testing.T) (http.Handler, string) {
		e := testutil.NewEnv()
		e.Members.AddMember(testutil.CircleID, "member-2")
		e.Nicknames["member-2"] = "つぎのひと"
		h := newHandler(e, e.Members)
		id, _, rental := seed(t, e, h)
		apply := `{"answers":{"` + rental + `":["あり"]}}`
		call(t, h, "POST", "/events/"+id+"/application", testutil.Member1, apply)
		call(t, h, "POST", "/events/"+id+"/application", "member-2", apply)
		return h, id
	}

	t.Run("管理者は、申込者を、あだ名・状態・回答つきで見られる", func(t *testing.T) {
		h, id := setup(t)
		status, b := call(t, h, "GET", "/events/"+id+"/participants", testutil.Admin, "")
		list, _ := b["participants"].([]any)
		if status != 200 || len(list) != 2 {
			t.Fatalf("2 人のはず: %d %v", status, b)
		}
		first, _ := list[0].(map[string]any)
		if first["userId"] != testutil.Member1 || first["nickname"] != "めんばー" || first["status"] != "applied" || first["appliedAt"] == nil {
			t.Errorf("1 人目の内容: %v", first)
		}
		if answers, _ := first["answers"].(map[string]any); len(answers) != 1 {
			t.Errorf("回答が付くはず: %v", first["answers"])
		}
	})

	t.Run("管理者以外は、申込者を見られず(403)、決められない(403)", func(t *testing.T) {
		h, id := setup(t)
		status, b := call(t, h, "GET", "/events/"+id+"/participants", testutil.Member1, "")
		if status != 403 || errorCode(b) != "NOT_ADMIN" {
			t.Errorf("403 NOT_ADMIN のはず: %d %v", status, b)
		}
		status, b = call(t, h, "PUT", "/events/"+id+"/participants/status", testutil.Member1, `{"userIds":["member-1"],"status":"confirmed"}`)
		if status != 403 || errorCode(b) != "NOT_ADMIN" {
			t.Errorf("403 NOT_ADMIN のはず: %d %v", status, b)
		}
	})

	t.Run("管理者は、複数人を一度に参加可にでき(204)、本人のページに反映される", func(t *testing.T) {
		h, id := setup(t)
		status, b := call(t, h, "PUT", "/events/"+id+"/participants/status", testutil.Admin, `{"userIds":["member-1","member-2"],"status":"confirmed"}`)
		if status != 204 {
			t.Fatalf("204 のはず: %d %v", status, b)
		}
		_, v := call(t, h, "GET", "/events/"+id, testutil.Member1, "")
		if v["state"] != "confirmed" || v["participant"] == nil {
			t.Errorf("参加可になるはず: %v", v)
		}
	})

	t.Run("申し込んでいない人が混ざると 404 で、誰も変わらない", func(t *testing.T) {
		h, id := setup(t)
		status, b := call(t, h, "PUT", "/events/"+id+"/participants/status", testutil.Admin, `{"userIds":["member-1","nobody"],"status":"confirmed"}`)
		if status != 404 || errorCode(b) != "NOT_FOUND" {
			t.Errorf("404 NOT_FOUND のはず: %d %v", status, b)
		}
		_, v := call(t, h, "GET", "/events/"+id, testutil.Member1, "")
		if v["state"] != "applied" {
			t.Errorf("member-1 は変わらないはず: %v", v["state"])
		}
	})

	t.Run("状態が不正なら 400、対象が空でも 400", func(t *testing.T) {
		h, id := setup(t)
		status, b := call(t, h, "PUT", "/events/"+id+"/participants/status", testutil.Admin, `{"userIds":["member-1"],"status":"applied"}`)
		if status != 400 || errorCode(b) != "INVALID_STATUS" {
			t.Errorf("400 INVALID_STATUS のはず: %d %v", status, b)
		}
		status, b = call(t, h, "PUT", "/events/"+id+"/participants/status", testutil.Admin, `{"userIds":[],"status":"confirmed"}`)
		if status != 400 || errorCode(b) != "NO_TARGETS" {
			t.Errorf("400 NO_TARGETS のはず: %d %v", status, b)
		}
	})
}

func TestConfirm(t *testing.T) {
	t.Run("管理者は確定でき(204)、イベントページに確定済みと出る", func(t *testing.T) {
		e := testutil.NewEnv()
		h := newHandler(e, e.Members)
		id, _, _ := seed(t, e, h)
		_, v := call(t, h, "GET", "/events/"+id, testutil.Member1, "")
		if v["confirmed"] != false {
			t.Errorf("確定前は false: %v", v["confirmed"])
		}
		if status, b := call(t, h, "POST", "/events/"+id+"/confirmation", testutil.Admin, ""); status != 204 {
			t.Fatalf("204 のはず: %d %v", status, b)
		}
		_, v = call(t, h, "GET", "/events/"+id, testutil.Member1, "")
		if v["confirmed"] != true {
			t.Errorf("確定後は true: %v", v["confirmed"])
		}
	})

	t.Run("管理者以外は 403、二重に確定すると 409", func(t *testing.T) {
		e := testutil.NewEnv()
		h := newHandler(e, e.Members)
		id, _, _ := seed(t, e, h)
		status, b := call(t, h, "POST", "/events/"+id+"/confirmation", testutil.Member1, "")
		if status != 403 || errorCode(b) != "NOT_ADMIN" {
			t.Errorf("403 NOT_ADMIN のはず: %d %v", status, b)
		}
		call(t, h, "POST", "/events/"+id+"/confirmation", testutil.Admin, "")
		status, b = call(t, h, "POST", "/events/"+id+"/confirmation", testutil.Admin, "")
		if status != 409 || errorCode(b) != "EVENT_CONFIRMED" {
			t.Errorf("409 EVENT_CONFIRMED のはず: %d %v", status, b)
		}
	})

	t.Run("確定後の申込は 409", func(t *testing.T) {
		e := testutil.NewEnv()
		h := newHandler(e, e.Members)
		id, _, rental := seed(t, e, h)
		call(t, h, "POST", "/events/"+id+"/confirmation", testutil.Admin, "")
		status, b := call(t, h, "POST", "/events/"+id+"/application", testutil.Member1, `{"answers":{"`+rental+`":["あり"]}}`)
		if status != 409 || errorCode(b) != "EVENT_CONFIRMED" {
			t.Errorf("409 EVENT_CONFIRMED のはず: %d %v", status, b)
		}
	})
}

func TestAnnouncements(t *testing.T) {
	const at = `{"scheduledAt":"2026-12-24T09:00:00+09:00"}`

	t.Run("管理者は予約を登録でき(201)、一覧に送信待ちで出る。連携状況も返る", func(t *testing.T) {
		e := testutil.NewEnv()
		h := newHandler(e, e.Members)
		id, _, _ := seed(t, e, h)
		status, b := call(t, h, "POST", "/events/"+id+"/announcements", testutil.Admin, at)
		if status != 201 || b["status"] != "scheduled" || b["scheduledAt"] != "2026-12-24T00:00:00Z" {
			t.Fatalf("201 scheduled のはず: %d %v", status, b)
		}
		status, l := call(t, h, "GET", "/events/"+id+"/announcements", testutil.Admin, "")
		items, _ := l["announcements"].([]any)
		if status != 200 || len(items) != 1 || l["groupLinked"] != true {
			t.Errorf("一覧が想定と違う: %d %v", status, l)
		}
	})

	t.Run("管理者以外は、登録も一覧も 403", func(t *testing.T) {
		e := testutil.NewEnv()
		h := newHandler(e, e.Members)
		id, _, _ := seed(t, e, h)
		s1, b1 := call(t, h, "POST", "/events/"+id+"/announcements", testutil.Member1, at)
		s2, b2 := call(t, h, "GET", "/events/"+id+"/announcements", testutil.Member1, "")
		if s1 != 403 || errorCode(b1) != "NOT_ADMIN" || s2 != 403 || errorCode(b2) != "NOT_ADMIN" {
			t.Errorf("403 のはず: %d %v / %d %v", s1, b1, s2, b2)
		}
	})

	t.Run("過去の日時は 400 PAST_SCHEDULE、日時の形式が不正なら 400 INVALID_REQUEST", func(t *testing.T) {
		e := testutil.NewEnv()
		h := newHandler(e, e.Members)
		id, _, _ := seed(t, e, h)
		s1, b1 := call(t, h, "POST", "/events/"+id+"/announcements", testutil.Admin, `{"scheduledAt":"2026-11-01T09:00:00+09:00"}`)
		s2, b2 := call(t, h, "POST", "/events/"+id+"/announcements", testutil.Admin, `{"scheduledAt":"あした"}`)
		if s1 != 400 || errorCode(b1) != "PAST_SCHEDULE" || s2 != 400 || errorCode(b2) != "INVALID_REQUEST" {
			t.Errorf("400 のはず: %d %v / %d %v", s1, b1, s2, b2)
		}
	})

	t.Run("LINE グループが未連携なら 409 GROUP_NOT_LINKED", func(t *testing.T) {
		e := testutil.NewEnv()
		h := newHandler(e, e.Members)
		id, _, _ := seed(t, e, h)
		e.LineGroups[testutil.CircleID] = false
		status, b := call(t, h, "POST", "/events/"+id+"/announcements", testutil.Admin, at)
		if status != 409 || errorCode(b) != "GROUP_NOT_LINKED" {
			t.Errorf("409 GROUP_NOT_LINKED のはず: %d %v", status, b)
		}
	})

	t.Run("日時を変えられ(204)、取り消せる(204)。取り消し後の変更・取り消しは 409 NOT_SCHEDULED", func(t *testing.T) {
		e := testutil.NewEnv()
		h := newHandler(e, e.Members)
		id, _, _ := seed(t, e, h)
		_, created := call(t, h, "POST", "/events/"+id+"/announcements", testutil.Admin, at)
		aid, _ := created["id"].(string)
		if s, b := call(t, h, "PUT", "/announcements/"+aid, testutil.Admin, `{"scheduledAt":"2026-12-25T09:00:00+09:00"}`); s != 204 {
			t.Fatalf("変更は 204 のはず: %d %v", s, b)
		}
		if s, b := call(t, h, "POST", "/announcements/"+aid+"/cancellation", testutil.Admin, ""); s != 204 {
			t.Fatalf("取り消しは 204 のはず: %d %v", s, b)
		}
		s1, b1 := call(t, h, "PUT", "/announcements/"+aid, testutil.Admin, at)
		s2, b2 := call(t, h, "POST", "/announcements/"+aid+"/cancellation", testutil.Admin, "")
		if s1 != 409 || errorCode(b1) != "NOT_SCHEDULED" || s2 != 409 || errorCode(b2) != "NOT_SCHEDULED" {
			t.Errorf("409 のはず: %d %v / %d %v", s1, b1, s2, b2)
		}
	})

	t.Run("管理者以外は、変更も取り消しもできない(403)", func(t *testing.T) {
		e := testutil.NewEnv()
		h := newHandler(e, e.Members)
		id, _, _ := seed(t, e, h)
		_, created := call(t, h, "POST", "/events/"+id+"/announcements", testutil.Admin, at)
		aid, _ := created["id"].(string)
		s1, _ := call(t, h, "PUT", "/announcements/"+aid, testutil.Member1, at)
		s2, _ := call(t, h, "POST", "/announcements/"+aid+"/cancellation", testutil.Member1, "")
		if s1 != 403 || s2 != 403 {
			t.Errorf("403 のはず: %d / %d", s1, s2)
		}
	})
}
