// Package httphandler は、イベントミニアプリの HTTP ハンドラ。
// usecase を呼んで結果を JSON にするだけで、ルールは持たない。
// ルーティングは標準ライブラリの http.ServeMux(Go 1.22 のパターン)で行い、パスは本体から見て相対。
package httphandler

import (
	"encoding/json"
	"net/http"

	"github.com/enoro/eiger-webapp/miniapps/event/backend/internal/domain/entity"
	"github.com/enoro/eiger-webapp/miniapps/event/backend/internal/usecase/event"
)

const maxBodyBytes = 1 << 20

// Identity は、リクエストから「誰が操作しているか」を取り出す。取り出せなければ ok=false(未認証)。
type Identity interface {
	MemberID(r *http.Request) (memberID string, ok bool)
}

type UseCases struct {
	Create                 *event.CreateUseCase
	List                   *event.ListUseCase
	Get                    *event.GetUseCase
	SetDefaultQuestions    *event.SetDefaultQuestionsUseCase
	ListDefaultQuestions   *event.ListDefaultQuestionsUseCase
	SetQuestions           *event.SetQuestionsUseCase
	ListQuestions          *event.ListQuestionsUseCase
	Apply                  *event.ApplyUseCase
	UpdateAnswers          *event.UpdateAnswersUseCase
	Confirm                *event.ConfirmUseCase
	ListParticipants       *event.ListParticipantsUseCase
	DecideParticipants     *event.DecideParticipantsUseCase
	ScheduleAnnouncement   *event.ScheduleAnnouncementUseCase
	RescheduleAnnouncement *event.RescheduleAnnouncementUseCase
	CancelAnnouncement     *event.CancelAnnouncementUseCase
	ListAnnouncements      *event.ListAnnouncementsUseCase
}

type handler struct {
	uc UseCases
	id Identity
}

// New は、全ルートを持つ http.Handler を返す。すべてのルートで本人確認が必要。
func New(uc UseCases, id Identity) http.Handler {
	h := &handler{uc: uc, id: id}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /circles/{circleID}/events", h.authed(h.list))
	mux.HandleFunc("POST /circles/{circleID}/events", h.authed(h.create))
	mux.HandleFunc("GET /circles/{circleID}/default-questions", h.authed(h.listDefaultQuestions))
	mux.HandleFunc("PUT /circles/{circleID}/default-questions", h.authed(h.setDefaultQuestions))
	mux.HandleFunc("GET /events/{eventID}", h.authed(h.get))
	mux.HandleFunc("GET /events/{eventID}/questions", h.authed(h.listQuestions))
	mux.HandleFunc("PUT /events/{eventID}/questions", h.authed(h.setQuestions))
	mux.HandleFunc("POST /events/{eventID}/application", h.authed(h.apply))
	mux.HandleFunc("PUT /events/{eventID}/application", h.authed(h.updateAnswers))
	mux.HandleFunc("POST /events/{eventID}/confirmation", h.authed(h.confirm))
	mux.HandleFunc("GET /events/{eventID}/participants", h.authed(h.listParticipants))
	mux.HandleFunc("PUT /events/{eventID}/participants/status", h.authed(h.decideParticipants))
	mux.HandleFunc("GET /events/{eventID}/announcements", h.authed(h.listAnnouncements))
	mux.HandleFunc("POST /events/{eventID}/announcements", h.authed(h.scheduleAnnouncement))
	mux.HandleFunc("PUT /announcements/{announcementID}", h.authed(h.rescheduleAnnouncement))
	mux.HandleFunc("POST /announcements/{announcementID}/cancellation", h.authed(h.cancelAnnouncement))
	return mux
}

// authed は、本人確認できたリクエストだけを next に渡す。
func (h *handler) authed(next func(w http.ResponseWriter, r *http.Request, memberID string)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		memberID, ok := h.id.MemberID(r)
		if !ok {
			writeErrorCode(w, http.StatusUnauthorized, "UNAUTHORIZED", "ログインが必要です")
			return
		}
		next(w, r, memberID)
	}
}

func decode(w http.ResponseWriter, r *http.Request, v any) bool {
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBodyBytes)).Decode(v); err != nil {
		writeErrorCode(w, http.StatusBadRequest, "INVALID_REQUEST", "リクエストの形式が不正です")
		return false
	}
	return true
}

func (h *handler) list(w http.ResponseWriter, r *http.Request, memberID string) {
	list, err := h.uc.List.Execute(r.Context(), event.ListInput{CircleID: r.PathValue("circleID"), MemberID: memberID})
	if err != nil {
		writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"events": toSummariesJSON(list)})
}

func (h *handler) create(w http.ResponseWriter, r *http.Request, memberID string) {
	var req struct {
		Title            string  `json:"title"`
		Date             string  `json:"date"`
		Description      string  `json:"description"`
		ParticipantNotes string  `json:"participantNotes"`
		LineGroupURL     *string `json:"lineGroupUrl"`
	}
	if !decode(w, r, &req) {
		return
	}
	date, err := parseDate(req.Date)
	if err != nil {
		writeErrorCode(w, http.StatusBadRequest, "INVALID_REQUEST", "日付は YYYY-MM-DD の形式で指定してください")
		return
	}
	e, err := h.uc.Create.Execute(r.Context(), event.CreateInput{
		CircleID: r.PathValue("circleID"), MemberID: memberID,
		Content: entity.Content{
			Title: req.Title, Date: date, Description: req.Description,
			ParticipantNotes: req.ParticipantNotes, LineGroupURL: req.LineGroupURL,
		},
	})
	if err != nil {
		writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, toEventJSON(e))
}

func (h *handler) get(w http.ResponseWriter, r *http.Request, memberID string) {
	v, err := h.uc.Get.Execute(r.Context(), event.GetInput{EventID: r.PathValue("eventID"), MemberID: memberID})
	if err != nil {
		writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, toViewJSON(v))
}

func (h *handler) listDefaultQuestions(w http.ResponseWriter, r *http.Request, memberID string) {
	qs, err := h.uc.ListDefaultQuestions.Execute(r.Context(), event.ListDefaultQuestionsInput{CircleID: r.PathValue("circleID"), MemberID: memberID})
	if err != nil {
		writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"questions": toDraftsJSON(qs)})
}

func (h *handler) setDefaultQuestions(w http.ResponseWriter, r *http.Request, memberID string) {
	var req struct {
		Questions []questionDraftRequest `json:"questions"`
	}
	if !decode(w, r, &req) {
		return
	}
	qs, err := h.uc.SetDefaultQuestions.Execute(r.Context(), event.SetDefaultQuestionsInput{
		CircleID: r.PathValue("circleID"), MemberID: memberID, Questions: toDrafts(req.Questions),
	})
	if err != nil {
		writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"questions": toDraftsJSON(qs)})
}

func (h *handler) listQuestions(w http.ResponseWriter, r *http.Request, memberID string) {
	qs, err := h.uc.ListQuestions.Execute(r.Context(), event.ListQuestionsInput{EventID: r.PathValue("eventID"), MemberID: memberID})
	if err != nil {
		writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"questions": toQuestionsJSON(qs)})
}

func (h *handler) setQuestions(w http.ResponseWriter, r *http.Request, memberID string) {
	var req struct {
		Questions []questionDraftRequest `json:"questions"`
	}
	if !decode(w, r, &req) {
		return
	}
	qs, err := h.uc.SetQuestions.Execute(r.Context(), event.SetQuestionsInput{
		EventID: r.PathValue("eventID"), MemberID: memberID, Questions: toDrafts(req.Questions),
	})
	if err != nil {
		writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"questions": toQuestionsJSON(qs)})
}

type answersRequest struct {
	Answers map[string][]string `json:"answers"`
}

func (h *handler) apply(w http.ResponseWriter, r *http.Request, memberID string) {
	var req answersRequest
	if !decode(w, r, &req) {
		return
	}
	err := h.uc.Apply.Execute(r.Context(), event.ApplyInput{EventID: r.PathValue("eventID"), MemberID: memberID, Answers: req.Answers})
	if err != nil {
		writeError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusCreated)
}

func (h *handler) updateAnswers(w http.ResponseWriter, r *http.Request, memberID string) {
	var req answersRequest
	if !decode(w, r, &req) {
		return
	}
	err := h.uc.UpdateAnswers.Execute(r.Context(), event.UpdateAnswersInput{EventID: r.PathValue("eventID"), MemberID: memberID, Answers: req.Answers})
	if err != nil {
		writeError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *handler) listParticipants(w http.ResponseWriter, r *http.Request, memberID string) {
	list, err := h.uc.ListParticipants.Execute(r.Context(), event.ListParticipantsInput{EventID: r.PathValue("eventID"), MemberID: memberID})
	if err != nil {
		writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"participants": toParticipantsJSON(list)})
}

func (h *handler) decideParticipants(w http.ResponseWriter, r *http.Request, memberID string) {
	var req struct {
		UserIDs []string `json:"userIds"`
		Status  string   `json:"status"`
	}
	if !decode(w, r, &req) {
		return
	}
	err := h.uc.DecideParticipants.Execute(r.Context(), event.DecideParticipantsInput{
		EventID: r.PathValue("eventID"), MemberID: memberID, UserIDs: req.UserIDs, Status: entity.ParticipationStatus(req.Status),
	})
	if err != nil {
		writeError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *handler) confirm(w http.ResponseWriter, r *http.Request, memberID string) {
	if err := h.uc.Confirm.Execute(r.Context(), event.ConfirmInput{EventID: r.PathValue("eventID"), MemberID: memberID}); err != nil {
		writeError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
