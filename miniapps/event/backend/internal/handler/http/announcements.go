package httphandler

import (
	"net/http"
	"time"

	"github.com/enoro/eiger-webapp/miniapps/event/backend/internal/domain/entity"
	"github.com/enoro/eiger-webapp/miniapps/event/backend/internal/usecase/event"
)

type announcementJSON struct {
	ID          string  `json:"id"`
	EventID     string  `json:"eventId"`
	ScheduledAt string  `json:"scheduledAt"`
	Status      string  `json:"status"`
	SentAt      *string `json:"sentAt"`
}

func toAnnouncementJSON(a entity.Announcement) announcementJSON {
	j := announcementJSON{ID: a.ID, EventID: a.EventID, ScheduledAt: a.ScheduledAt.UTC().Format(time.RFC3339), Status: string(a.Status)}
	if a.SentAt != nil {
		s := a.SentAt.UTC().Format(time.RFC3339)
		j.SentAt = &s
	}
	return j
}

// decodeScheduledAt は、{"scheduledAt": RFC3339} を読む。読めなければ 400 を書いて false を返す。
func decodeScheduledAt(w http.ResponseWriter, r *http.Request) (time.Time, bool) {
	var req struct {
		ScheduledAt string `json:"scheduledAt"`
	}
	if !decode(w, r, &req) {
		return time.Time{}, false
	}
	at, err := time.Parse(time.RFC3339, req.ScheduledAt)
	if err != nil {
		writeErrorCode(w, http.StatusBadRequest, "INVALID_REQUEST", "送信日時は RFC 3339(例: 2026-12-24T09:00:00+09:00)の形式で指定してください")
		return time.Time{}, false
	}
	return at, true
}

func (h *handler) listAnnouncements(w http.ResponseWriter, r *http.Request, memberID string) {
	l, err := h.uc.ListAnnouncements.Execute(r.Context(), event.ListAnnouncementsInput{EventID: r.PathValue("eventID"), MemberID: memberID})
	if err != nil {
		writeError(w, r, err)
		return
	}
	items := make([]announcementJSON, 0, len(l.Items))
	for _, a := range l.Items {
		items = append(items, toAnnouncementJSON(a))
	}
	writeJSON(w, http.StatusOK, map[string]any{"groupLinked": l.GroupLinked, "announcements": items})
}

func (h *handler) scheduleAnnouncement(w http.ResponseWriter, r *http.Request, memberID string) {
	at, ok := decodeScheduledAt(w, r)
	if !ok {
		return
	}
	a, err := h.uc.ScheduleAnnouncement.Execute(r.Context(), event.ScheduleAnnouncementInput{EventID: r.PathValue("eventID"), MemberID: memberID, ScheduledAt: at})
	if err != nil {
		writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, toAnnouncementJSON(a))
}

func (h *handler) rescheduleAnnouncement(w http.ResponseWriter, r *http.Request, memberID string) {
	at, ok := decodeScheduledAt(w, r)
	if !ok {
		return
	}
	if err := h.uc.RescheduleAnnouncement.Execute(r.Context(), event.RescheduleAnnouncementInput{AnnouncementID: r.PathValue("announcementID"), MemberID: memberID, ScheduledAt: at}); err != nil {
		writeError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *handler) cancelAnnouncement(w http.ResponseWriter, r *http.Request, memberID string) {
	if err := h.uc.CancelAnnouncement.Execute(r.Context(), event.CancelAnnouncementInput{AnnouncementID: r.PathValue("announcementID"), MemberID: memberID}); err != nil {
		writeError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
