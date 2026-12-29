package httphandler

import (
	"time"

	"github.com/enoro/eiger-webapp/miniapps/event/backend/internal/domain/entity"
	"github.com/enoro/eiger-webapp/miniapps/event/backend/internal/usecase/event"
)

const dateLayout = "2006-01-02"

// ---- リクエスト ----

type questionDraftRequest struct {
	Label    string   `json:"label"`
	Kind     string   `json:"kind"`
	Options  []string `json:"options"`
	Required bool     `json:"required"`
}

func toDrafts(in []questionDraftRequest) []entity.QuestionDraft {
	out := make([]entity.QuestionDraft, 0, len(in))
	for _, q := range in {
		out = append(out, entity.QuestionDraft{Label: q.Label, Kind: entity.QuestionKind(q.Kind), Options: q.Options, Required: q.Required})
	}
	return out
}

// ---- レスポンス ----

type questionJSON struct {
	ID       string   `json:"id,omitempty"`
	Label    string   `json:"label"`
	Kind     string   `json:"kind"`
	Options  []string `json:"options"`
	Required bool     `json:"required"`
}

func toDraftJSON(d entity.QuestionDraft) questionJSON {
	opts := d.Options
	if opts == nil {
		opts = []string{}
	}
	return questionJSON{Label: d.Label, Kind: string(d.Kind), Options: opts, Required: d.Required}
}

func toDraftsJSON(ds []entity.QuestionDraft) []questionJSON {
	out := make([]questionJSON, 0, len(ds))
	for _, d := range ds {
		out = append(out, toDraftJSON(d))
	}
	return out
}

func toQuestionsJSON(qs []entity.Question) []questionJSON {
	out := make([]questionJSON, 0, len(qs))
	for _, q := range qs {
		j := toDraftJSON(q.QuestionDraft)
		j.ID = q.ID
		out = append(out, j)
	}
	return out
}

// eventJSON は、管理者が作成した直後に返す、イベントの全項目。
type eventJSON struct {
	ID               string  `json:"id"`
	CircleID         string  `json:"circleId"`
	Title            string  `json:"title"`
	Date             string  `json:"date"`
	Description      string  `json:"description"`
	ParticipantNotes string  `json:"participantNotes"`
	LineGroupURL     *string `json:"lineGroupUrl"`
}

func toEventJSON(e entity.Event) eventJSON {
	return eventJSON{
		ID: e.ID, CircleID: e.CircleID, Title: e.Title, Date: e.Date.Format(dateLayout),
		Description: e.Description, ParticipantNotes: e.ParticipantNotes, LineGroupURL: e.LineGroupURL,
	}
}

// summaryJSON は、一覧の 1 件。参加者限定の項目は、型として持たない。
type summaryJSON struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	Date        string `json:"date"`
	Description string `json:"description"`
}

func toSummariesJSON(list []event.Summary) []summaryJSON {
	out := make([]summaryJSON, 0, len(list))
	for _, s := range list {
		out = append(out, summaryJSON{ID: s.ID, Title: s.Title, Date: s.Date.Format(dateLayout), Description: s.Description})
	}
	return out
}

type participantJSON struct {
	Notes        string   `json:"notes"`
	LineGroupURL *string  `json:"lineGroupUrl"`
	Participants []string `json:"participants"`
}

// viewJSON は、イベントページ。participant は、参加可の人にだけ入る(それ以外は null)。
type viewJSON struct {
	ID          string              `json:"id"`
	Title       string              `json:"title"`
	Date        string              `json:"date"`
	Description string              `json:"description"`
	State       string              `json:"state"`
	Confirmed   bool                `json:"confirmed"`
	Questions   []questionJSON      `json:"questions"`
	MyAnswers   map[string][]string `json:"myAnswers"`
	Participant *participantJSON    `json:"participant"`
}

func toViewJSON(v event.View) viewJSON {
	j := viewJSON{
		ID: v.ID, Title: v.Title, Date: v.Date.Format(dateLayout), Description: v.Description,
		State: string(v.State), Confirmed: v.Confirmed, Questions: toQuestionsJSON(v.Questions), MyAnswers: v.MyAnswers,
	}
	if j.MyAnswers == nil {
		j.MyAnswers = map[string][]string{}
	}
	if v.Participant != nil {
		names := v.Participant.Participants
		if names == nil {
			names = []string{}
		}
		j.Participant = &participantJSON{Notes: v.Participant.Notes, LineGroupURL: v.Participant.LineGroupURL, Participants: names}
	}
	return j
}

func parseDate(s string) (time.Time, error) {
	if s == "" {
		return time.Time{}, nil // 未入力は、usecase が DATE_REQUIRED で返す
	}
	return time.Parse(dateLayout, s)
}

type participantSummaryJSON struct {
	UserID    string              `json:"userId"`
	Nickname  string              `json:"nickname"`
	Status    string              `json:"status"`
	Answers   map[string][]string `json:"answers"`
	AppliedAt string              `json:"appliedAt"`
}

func toParticipantsJSON(list []event.ParticipantSummary) []participantSummaryJSON {
	out := make([]participantSummaryJSON, 0, len(list))
	for _, p := range list {
		answers := p.Answers
		if answers == nil {
			answers = map[string][]string{}
		}
		out = append(out, participantSummaryJSON{
			UserID: p.UserID, Nickname: p.Nickname, Status: string(p.Status), Answers: answers, AppliedAt: p.AppliedAt.UTC().Format(time.RFC3339),
		})
	}
	return out
}
