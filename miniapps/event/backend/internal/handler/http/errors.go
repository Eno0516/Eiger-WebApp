package httphandler

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"github.com/enoro/eiger-webapp/miniapps/event/backend/internal/domain"
)

// errorTable は、domain のエラーを HTTP のステータスとエラーコードに対応づける。
var errorTable = []struct {
	err    error
	status int
	code   string
}{
	{domain.ErrNotFound, http.StatusNotFound, "NOT_FOUND"},
	{domain.ErrNotMember, http.StatusForbidden, "NOT_MEMBER"},
	{domain.ErrNotAdmin, http.StatusForbidden, "NOT_ADMIN"},
	{domain.ErrTitleRequired, http.StatusBadRequest, "TITLE_REQUIRED"},
	{domain.ErrDateRequired, http.StatusBadRequest, "DATE_REQUIRED"},
	{domain.ErrInvalidLineGroupURL, http.StatusBadRequest, "INVALID_LINE_GROUP_URL"},
	{domain.ErrQuestionLabelRequired, http.StatusBadRequest, "QUESTION_LABEL_REQUIRED"},
	{domain.ErrInvalidQuestionKind, http.StatusBadRequest, "INVALID_QUESTION_KIND"},
	{domain.ErrOptionsRequired, http.StatusBadRequest, "OPTIONS_REQUIRED"},
	{domain.ErrInvalidOption, http.StatusBadRequest, "INVALID_OPTION"},
	{domain.ErrOptionsNotAllowed, http.StatusBadRequest, "OPTIONS_NOT_ALLOWED"},
	{domain.ErrUnknownQuestion, http.StatusBadRequest, "UNKNOWN_QUESTION"},
	{domain.ErrAnswerRequired, http.StatusBadRequest, "ANSWER_REQUIRED"},
	{domain.ErrInvalidAnswer, http.StatusBadRequest, "INVALID_ANSWER"},
	{domain.ErrInvalidStatus, http.StatusBadRequest, "INVALID_STATUS"},
	{domain.ErrNoTargets, http.StatusBadRequest, "NO_TARGETS"},
	{domain.ErrEventConfirmed, http.StatusConflict, "EVENT_CONFIRMED"},
	{domain.ErrPastSchedule, http.StatusBadRequest, "PAST_SCHEDULE"},
	{domain.ErrGroupNotLinked, http.StatusConflict, "GROUP_NOT_LINKED"},
	{domain.ErrNotScheduled, http.StatusConflict, "NOT_SCHEDULED"},
	{domain.ErrQuestionsLocked, http.StatusConflict, "QUESTIONS_LOCKED"},
	{domain.ErrQuestionsChanged, http.StatusConflict, "QUESTIONS_CHANGED"},
	{domain.ErrAlreadyApplied, http.StatusConflict, "ALREADY_APPLIED"},
	{domain.ErrNotApplied, http.StatusConflict, "NOT_APPLIED"},
	{domain.ErrApplicationClosed, http.StatusConflict, "APPLICATION_CLOSED"},
}

type errorBody struct {
	Error errorDetail `json:"error"`
}

type errorDetail struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

func writeErrorCode(w http.ResponseWriter, status int, code, message string) {
	writeJSON(w, status, errorBody{Error: errorDetail{Code: code, Message: message}})
}

// writeError は、domain のエラーを対応する HTTP レスポンスにする。
// 未知のエラーは 500 とし、内部の詳細はレスポンスに出さずログにだけ残す。
func writeError(w http.ResponseWriter, r *http.Request, err error) {
	for _, e := range errorTable {
		if errors.Is(err, e.err) {
			writeErrorCode(w, e.status, e.code, e.err.Error())
			return
		}
	}
	slog.ErrorContext(r.Context(), "イベント: 想定外のエラー", "error", err, "method", r.Method, "path", r.URL.Path)
	writeErrorCode(w, http.StatusInternalServerError, "INTERNAL", "サーバーでエラーが発生しました")
}
