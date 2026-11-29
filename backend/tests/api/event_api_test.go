//go:build api

package api_test

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/google/uuid"
	openapi_types "github.com/oapi-codegen/runtime/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/enoro/eiger-webapp/backend/gen"
	"github.com/enoro/eiger-webapp/backend/internal/domain/entity"
	domainrepo "github.com/enoro/eiger-webapp/backend/internal/domain/repository"
	"github.com/enoro/eiger-webapp/backend/pkg/apperrors"
)

const (
	testEventID1  = "22222222-2222-2222-2222-222222222222"
	testCircleID2 = "55555555-5555-5555-5555-555555555555"
)

// =============================================================================
// モック定義
// =============================================================================

type mockEventRepoAPI struct {
	createErr  error
	findByIDFn func(ctx context.Context, id string) (*entity.Event, error)
	findAllFn  func(ctx context.Context, circleID string) ([]*entity.Event, error)
	updateErr  error
}

func (m *mockEventRepoAPI) Create(_ context.Context, ev *entity.Event) error {
	if m.createErr != nil {
		return m.createErr
	}
	if ev.ID == "" {
		ev.ID = uuid.NewString()
	}
	now := time.Now()
	ev.CreatedAt = now
	ev.UpdatedAt = now
	return nil
}
func (m *mockEventRepoAPI) FindByID(ctx context.Context, id string) (*entity.Event, error) {
	if m.findByIDFn != nil {
		return m.findByIDFn(ctx, id)
	}
	return nil, apperrors.ErrNotFound
}
func (m *mockEventRepoAPI) FindByCircle(ctx context.Context, circleID string) ([]*entity.Event, error) {
	if m.findAllFn != nil {
		return m.findAllFn(ctx, circleID)
	}
	return nil, nil
}
func (m *mockEventRepoAPI) Update(_ context.Context, _ *entity.Event) error { return m.updateErr }
func (m *mockEventRepoAPI) Delete(_ context.Context, _ string) error        { return nil }

var _ domainrepo.EventRepository = (*mockEventRepoAPI)(nil)

type mockEventParticipantRepoAPI struct {
	upsertErr              error
	findByEventFn          func(ctx context.Context, eventID string) ([]*entity.EventParticipant, error)
	findByEventAndUserFn   func(ctx context.Context, eventID, userID string) (*entity.EventParticipant, error)
	findConfirmedByEventFn func(ctx context.Context, eventID string) ([]*entity.EventParticipant, error)
}

func (m *mockEventParticipantRepoAPI) Upsert(_ context.Context, _ *entity.EventParticipant) error {
	return m.upsertErr
}
func (m *mockEventParticipantRepoAPI) BulkUpsert(_ context.Context, _ []*entity.EventParticipant) error {
	return nil
}
func (m *mockEventParticipantRepoAPI) FindByEvent(ctx context.Context, eventID string) ([]*entity.EventParticipant, error) {
	if m.findByEventFn != nil {
		return m.findByEventFn(ctx, eventID)
	}
	return nil, nil
}
func (m *mockEventParticipantRepoAPI) FindByEventAndUser(ctx context.Context, eventID, userID string) (*entity.EventParticipant, error) {
	if m.findByEventAndUserFn != nil {
		return m.findByEventAndUserFn(ctx, eventID, userID)
	}
	return nil, apperrors.ErrNotFound
}
func (m *mockEventParticipantRepoAPI) FindConfirmedByEvent(ctx context.Context, eventID string) ([]*entity.EventParticipant, error) {
	if m.findConfirmedByEventFn != nil {
		return m.findConfirmedByEventFn(ctx, eventID)
	}
	return nil, nil
}

var _ domainrepo.EventParticipantRepository = (*mockEventParticipantRepoAPI)(nil)

// eventByIDFn は eventRepo.FindByID 用の標準実装（CircleID = testCircleID1 の未確定イベント）を返す。
func eventByIDFn(_ context.Context, id string) (*entity.Event, error) {
	return &entity.Event{
		ID: id, CircleID: testCircleID1, Title: "イベントA",
		Date: time.Now().Add(24 * time.Hour),
	}, nil
}

// futureDate は翌日の日時を返す。
func futureDate() time.Time {
	return time.Now().Add(24 * time.Hour)
}

// =============================================================================
// GET /circles/{circleId}/events  （JWT 必須）
// =============================================================================

func TestListEventsAPI(t *testing.T) {
	t.Run("正常系", func(t *testing.T) {
		t.Run("イベント一覧が返る", func(t *testing.T) {
			// Arrange
			eventRepo := &mockEventRepoAPI{
				findAllFn: func(_ context.Context, _ string) ([]*entity.Event, error) {
					return []*entity.Event{
						{ID: testEventID1, CircleID: testCircleID1, Title: "イベントA", Date: futureDate()},
					}, nil
				},
			}
			srv := newTestServer(t, apiTestConfig{
				circleMemberRepo:     &mockCircleMemberRepoAPI{},
				eventRepo:            eventRepo,
				eventParticipantRepo: &mockEventParticipantRepoAPI{},
			})
			defer srv.Close()
			token := makeToken(t, testUserID1, false)

			// Act
			resp := doRequest(t, http.MethodGet, srv.URL+"/api/v1/circles/"+testCircleID1+"/events", token, nil)

			// Assert
			require.Equal(t, http.StatusOK, resp.StatusCode)
			var body []gen.Event
			decodeJSON(t, resp, &body)
			require.Len(t, body, 1)
			assert.Equal(t, "イベントA", body[0].Title)
		})
	})

	t.Run("異常系", func(t *testing.T) {
		t.Run("JWT がない場合 401 が返る", func(t *testing.T) {
			// Arrange
			srv := newTestServer(t, apiTestConfig{
				circleMemberRepo:     &mockCircleMemberRepoAPI{},
				eventRepo:            &mockEventRepoAPI{},
				eventParticipantRepo: &mockEventParticipantRepoAPI{},
			})
			defer srv.Close()

			// Act
			resp := doRequest(t, http.MethodGet, srv.URL+"/api/v1/circles/"+testCircleID1+"/events", "", nil)

			// Assert
			assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)
		})
	})
}

// =============================================================================
// POST /circles/{circleId}/events  （JWT + system_admin or circle_admin 必須）
// =============================================================================

func TestCreateEventAPI(t *testing.T) {
	t.Run("正常系", func(t *testing.T) {
		t.Run("201 + 作成されたイベントが返る", func(t *testing.T) {
			// Arrange
			srv := newTestServer(t, apiTestConfig{
				circleMemberRepo:     &mockCircleMemberRepoAPI{},
				eventRepo:            &mockEventRepoAPI{},
				eventParticipantRepo: &mockEventParticipantRepoAPI{},
			})
			defer srv.Close()
			token := makeToken(t, "admin-user", true)

			// Act
			resp := doRequest(t, http.MethodPost, srv.URL+"/api/v1/circles/"+testCircleID1+"/events", token,
				gen.CreateEventJSONBody{Title: "新イベント", Date: futureDate()},
			)

			// Assert
			require.Equal(t, http.StatusCreated, resp.StatusCode)
			var body gen.Event
			decodeJSON(t, resp, &body)
			assert.Equal(t, "新イベント", body.Title)
		})
	})

	t.Run("異常系", func(t *testing.T) {
		t.Run("JWT がない場合 401 が返る", func(t *testing.T) {
			// Arrange
			srv := newTestServer(t, apiTestConfig{
				circleMemberRepo:     &mockCircleMemberRepoAPI{},
				eventRepo:            &mockEventRepoAPI{},
				eventParticipantRepo: &mockEventParticipantRepoAPI{},
			})
			defer srv.Close()

			// Act
			resp := doRequest(t, http.MethodPost, srv.URL+"/api/v1/circles/"+testCircleID1+"/events", "",
				gen.CreateEventJSONBody{Title: "新イベント", Date: futureDate()},
			)

			// Assert
			assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)
		})

		t.Run("タイトルが空の場合 400 が返る", func(t *testing.T) {
			// Arrange
			srv := newTestServer(t, apiTestConfig{
				circleMemberRepo:     &mockCircleMemberRepoAPI{},
				eventRepo:            &mockEventRepoAPI{},
				eventParticipantRepo: &mockEventParticipantRepoAPI{},
			})
			defer srv.Close()
			token := makeToken(t, "admin-user", true)

			// Act
			resp := doRequest(t, http.MethodPost, srv.URL+"/api/v1/circles/"+testCircleID1+"/events", token,
				gen.CreateEventJSONBody{Title: "", Date: futureDate()},
			)

			// Assert
			assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
		})

		t.Run("他サークルの circle_admin の場合 403 が返る", func(t *testing.T) {
			// Arrange
			memberRepo := &mockCircleMemberRepoAPI{
				findByCircleAndUserFn: func(_ context.Context, circleID, _ string) (*entity.CircleMember, error) {
					if circleID == testCircleID1 {
						return nil, apperrors.ErrNotFound
					}
					return &entity.CircleMember{CircleID: circleID, UserID: testUserID1, Role: entity.CircleRoleAdmin}, nil
				},
			}
			srv := newTestServer(t, apiTestConfig{
				circleMemberRepo:     memberRepo,
				eventRepo:            &mockEventRepoAPI{},
				eventParticipantRepo: &mockEventParticipantRepoAPI{},
			})
			defer srv.Close()
			token := makeToken(t, testUserID1, false)

			// Act
			resp := doRequest(t, http.MethodPost, srv.URL+"/api/v1/circles/"+testCircleID1+"/events", token,
				gen.CreateEventJSONBody{Title: "新イベント", Date: futureDate()},
			)

			// Assert
			assert.Equal(t, http.StatusForbidden, resp.StatusCode)
		})
	})
}

// =============================================================================
// POST /events/{id}/apply  （JWT 必須）
// =============================================================================

func TestApplyEventAPI(t *testing.T) {
	t.Run("正常系", func(t *testing.T) {
		t.Run("204 が返る", func(t *testing.T) {
			// Arrange
			srv := newTestServer(t, apiTestConfig{
				circleMemberRepo:     &mockCircleMemberRepoAPI{},
				eventRepo:            &mockEventRepoAPI{findByIDFn: eventByIDFn},
				eventParticipantRepo: &mockEventParticipantRepoAPI{},
			})
			defer srv.Close()
			token := makeToken(t, testUserID1, false)

			// Act
			resp := doRequest(t, http.MethodPost, srv.URL+"/api/v1/events/"+testEventID1+"/apply", token, nil)

			// Assert
			assert.Equal(t, http.StatusNoContent, resp.StatusCode)
		})
	})

	t.Run("異常系", func(t *testing.T) {
		t.Run("JWT がない場合 401 が返る", func(t *testing.T) {
			// Arrange
			srv := newTestServer(t, apiTestConfig{
				circleMemberRepo:     &mockCircleMemberRepoAPI{},
				eventRepo:            &mockEventRepoAPI{},
				eventParticipantRepo: &mockEventParticipantRepoAPI{},
			})
			defer srv.Close()

			// Act
			resp := doRequest(t, http.MethodPost, srv.URL+"/api/v1/events/"+testEventID1+"/apply", "", nil)

			// Assert
			assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)
		})

		t.Run("イベントが存在しない場合 404 が返る", func(t *testing.T) {
			// Arrange
			srv := newTestServer(t, apiTestConfig{
				circleMemberRepo:     &mockCircleMemberRepoAPI{},
				eventRepo:            &mockEventRepoAPI{},
				eventParticipantRepo: &mockEventParticipantRepoAPI{},
			})
			defer srv.Close()
			token := makeToken(t, testUserID1, false)

			// Act
			resp := doRequest(t, http.MethodPost, srv.URL+"/api/v1/events/"+testEventID1+"/apply", token, nil)

			// Assert
			assert.Equal(t, http.StatusNotFound, resp.StatusCode)
		})
	})
}

// =============================================================================
// POST /events/{id}/confirm  （JWT + system_admin or circle_admin 必須）
// =============================================================================

func TestConfirmEventAPI(t *testing.T) {
	t.Run("正常系", func(t *testing.T) {
		t.Run("204 が返る", func(t *testing.T) {
			// Arrange
			srv := newTestServer(t, apiTestConfig{
				circleMemberRepo:     &mockCircleMemberRepoAPI{},
				eventRepo:            &mockEventRepoAPI{findByIDFn: eventByIDFn},
				eventParticipantRepo: &mockEventParticipantRepoAPI{},
			})
			defer srv.Close()
			token := makeToken(t, "admin-user", true)

			// Act
			resp := doRequest(t, http.MethodPost, srv.URL+"/api/v1/events/"+testEventID1+"/confirm", token, nil)

			// Assert
			assert.Equal(t, http.StatusNoContent, resp.StatusCode)
		})
	})

	t.Run("異常系", func(t *testing.T) {
		t.Run("JWT がない場合 401 が返る", func(t *testing.T) {
			// Arrange
			srv := newTestServer(t, apiTestConfig{
				circleMemberRepo:     &mockCircleMemberRepoAPI{},
				eventRepo:            &mockEventRepoAPI{findByIDFn: eventByIDFn},
				eventParticipantRepo: &mockEventParticipantRepoAPI{},
			})
			defer srv.Close()

			// Act
			resp := doRequest(t, http.MethodPost, srv.URL+"/api/v1/events/"+testEventID1+"/confirm", "", nil)

			// Assert
			assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)
		})

		t.Run("確定済みの場合 409 が返る", func(t *testing.T) {
			// Arrange
			confirmedAt := time.Now()
			eventRepo := &mockEventRepoAPI{
				findByIDFn: func(_ context.Context, id string) (*entity.Event, error) {
					return &entity.Event{
						ID: id, CircleID: testCircleID1, Title: "イベントA",
						Date:        futureDate(),
						ConfirmedAt: &confirmedAt,
					}, nil
				},
			}
			srv := newTestServer(t, apiTestConfig{
				circleMemberRepo:     &mockCircleMemberRepoAPI{},
				eventRepo:            eventRepo,
				eventParticipantRepo: &mockEventParticipantRepoAPI{},
			})
			defer srv.Close()
			token := makeToken(t, "admin-user", true)

			// Act
			resp := doRequest(t, http.MethodPost, srv.URL+"/api/v1/events/"+testEventID1+"/confirm", token, nil)

			// Assert
			assert.Equal(t, http.StatusConflict, resp.StatusCode)
		})

		t.Run("他サークルの circle_admin の場合 403 が返る", func(t *testing.T) {
			// Arrange
			memberRepo := &mockCircleMemberRepoAPI{
				findByCircleAndUserFn: func(_ context.Context, _, _ string) (*entity.CircleMember, error) {
					return nil, apperrors.ErrNotFound
				},
			}
			srv := newTestServer(t, apiTestConfig{
				circleMemberRepo:     memberRepo,
				eventRepo:            &mockEventRepoAPI{findByIDFn: eventByIDFn},
				eventParticipantRepo: &mockEventParticipantRepoAPI{},
			})
			defer srv.Close()
			token := makeToken(t, testUserID1, false)

			// Act
			resp := doRequest(t, http.MethodPost, srv.URL+"/api/v1/events/"+testEventID1+"/confirm", token, nil)

			// Assert
			assert.Equal(t, http.StatusForbidden, resp.StatusCode)
		})
	})
}

// =============================================================================
// GET /events/{id}/participants  （JWT + system_admin or circle_admin 必須）
// =============================================================================

func TestListEventParticipantsAPI(t *testing.T) {
	t.Run("正常系", func(t *testing.T) {
		t.Run("参加者一覧が返る", func(t *testing.T) {
			// Arrange
			participantRepo := &mockEventParticipantRepoAPI{
				findByEventFn: func(_ context.Context, _ string) ([]*entity.EventParticipant, error) {
					return []*entity.EventParticipant{
						{EventID: testEventID1, UserID: testUserID1, Status: entity.ParticipantStatusApplied},
					}, nil
				},
			}
			srv := newTestServer(t, apiTestConfig{
				circleMemberRepo:     &mockCircleMemberRepoAPI{},
				eventRepo:            &mockEventRepoAPI{findByIDFn: eventByIDFn},
				eventParticipantRepo: participantRepo,
			})
			defer srv.Close()
			token := makeToken(t, "admin-user", true)

			// Act
			resp := doRequest(t, http.MethodGet, srv.URL+"/api/v1/events/"+testEventID1+"/participants", token, nil)

			// Assert
			require.Equal(t, http.StatusOK, resp.StatusCode)
			var body []gen.EventParticipant
			decodeJSON(t, resp, &body)
			assert.Len(t, body, 1)
		})
	})

	t.Run("異常系", func(t *testing.T) {
		t.Run("JWT がない場合 401 が返る", func(t *testing.T) {
			// Arrange
			srv := newTestServer(t, apiTestConfig{
				circleMemberRepo:     &mockCircleMemberRepoAPI{},
				eventRepo:            &mockEventRepoAPI{findByIDFn: eventByIDFn},
				eventParticipantRepo: &mockEventParticipantRepoAPI{},
			})
			defer srv.Close()

			// Act
			resp := doRequest(t, http.MethodGet, srv.URL+"/api/v1/events/"+testEventID1+"/participants", "", nil)

			// Assert
			assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)
		})

		t.Run("イベントが存在しない場合 404 が返る", func(t *testing.T) {
			// Arrange
			srv := newTestServer(t, apiTestConfig{
				circleMemberRepo:     &mockCircleMemberRepoAPI{},
				eventRepo:            &mockEventRepoAPI{},
				eventParticipantRepo: &mockEventParticipantRepoAPI{},
			})
			defer srv.Close()
			token := makeToken(t, "admin-user", true)

			// Act
			resp := doRequest(t, http.MethodGet, srv.URL+"/api/v1/events/"+testEventID1+"/participants", token, nil)

			// Assert
			assert.Equal(t, http.StatusNotFound, resp.StatusCode)
		})
	})
}

// =============================================================================
// PUT /events/{id}/participants  （JWT + system_admin or circle_admin 必須）
// =============================================================================

func TestBulkUpdateParticipantsAPI(t *testing.T) {
	t.Run("正常系", func(t *testing.T) {
		t.Run("204 が返る", func(t *testing.T) {
			// Arrange
			srv := newTestServer(t, apiTestConfig{
				circleMemberRepo:     &mockCircleMemberRepoAPI{},
				eventRepo:            &mockEventRepoAPI{findByIDFn: eventByIDFn},
				eventParticipantRepo: &mockEventParticipantRepoAPI{},
			})
			defer srv.Close()
			token := makeToken(t, "admin-user", true)

			// Act
			resp := doRequest(t, http.MethodPut, srv.URL+"/api/v1/events/"+testEventID1+"/participants", token,
				gen.BulkUpdateParticipantsJSONBody{
					Participants: []struct {
						Status gen.BulkUpdateParticipantsJSONBodyParticipantsStatus `json:"status"`
						UserId openapi_types.UUID                                   `json:"user_id"`
					}{
						{UserId: uuid.MustParse(testUserID1), Status: gen.BulkUpdateParticipantsJSONBodyParticipantsStatusConfirmed},
					},
				},
			)

			// Assert
			assert.Equal(t, http.StatusNoContent, resp.StatusCode)
		})
	})

	t.Run("異常系", func(t *testing.T) {
		t.Run("JWT がない場合 401 が返る", func(t *testing.T) {
			// Arrange
			srv := newTestServer(t, apiTestConfig{
				circleMemberRepo:     &mockCircleMemberRepoAPI{},
				eventRepo:            &mockEventRepoAPI{findByIDFn: eventByIDFn},
				eventParticipantRepo: &mockEventParticipantRepoAPI{},
			})
			defer srv.Close()

			// Act
			resp := doRequest(t, http.MethodPut, srv.URL+"/api/v1/events/"+testEventID1+"/participants", "", nil)

			// Assert
			assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)
		})
	})
}

// =============================================================================
// PATCH /events/{id}/participants/{userId}  （JWT + system_admin or circle_admin 必須）
// =============================================================================

func TestUpdateParticipantStatusAPI(t *testing.T) {
	t.Run("正常系", func(t *testing.T) {
		t.Run("204 が返る", func(t *testing.T) {
			// Arrange
			srv := newTestServer(t, apiTestConfig{
				circleMemberRepo:     &mockCircleMemberRepoAPI{},
				eventRepo:            &mockEventRepoAPI{findByIDFn: eventByIDFn},
				eventParticipantRepo: &mockEventParticipantRepoAPI{},
			})
			defer srv.Close()
			token := makeToken(t, "admin-user", true)

			// Act
			resp := doRequest(t, http.MethodPatch, srv.URL+"/api/v1/events/"+testEventID1+"/participants/"+testUserID1, token,
				gen.UpdateParticipantStatusJSONBody{Status: gen.UpdateParticipantStatusJSONBodyStatusConfirmed},
			)

			// Assert
			assert.Equal(t, http.StatusNoContent, resp.StatusCode)
		})
	})

	t.Run("異常系", func(t *testing.T) {
		t.Run("JWT がない場合 401 が返る", func(t *testing.T) {
			// Arrange
			srv := newTestServer(t, apiTestConfig{
				circleMemberRepo:     &mockCircleMemberRepoAPI{},
				eventRepo:            &mockEventRepoAPI{findByIDFn: eventByIDFn},
				eventParticipantRepo: &mockEventParticipantRepoAPI{},
			})
			defer srv.Close()

			// Act
			resp := doRequest(t, http.MethodPatch, srv.URL+"/api/v1/events/"+testEventID1+"/participants/"+testUserID1, "", nil)

			// Assert
			assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)
		})
	})
}

// =============================================================================
// GET /events/{id}/my-status  （JWT 必須）
// =============================================================================

func TestGetMyEventParticipationAPI(t *testing.T) {
	t.Run("正常系", func(t *testing.T) {
		t.Run("未参加の場合 none が返る", func(t *testing.T) {
			// Arrange
			srv := newTestServer(t, apiTestConfig{
				circleMemberRepo:     &mockCircleMemberRepoAPI{},
				eventRepo:            &mockEventRepoAPI{findByIDFn: eventByIDFn},
				eventParticipantRepo: &mockEventParticipantRepoAPI{},
			})
			defer srv.Close()
			token := makeToken(t, testUserID1, false)

			// Act
			resp := doRequest(t, http.MethodGet, srv.URL+"/api/v1/events/"+testEventID1+"/my-status", token, nil)

			// Assert
			require.Equal(t, http.StatusOK, resp.StatusCode)
			var body gen.MyEventParticipation
			decodeJSON(t, resp, &body)
			assert.Equal(t, gen.MyEventParticipationStatusNone, body.Status)
		})

		t.Run("参加済みの場合そのステータスが返る", func(t *testing.T) {
			// Arrange
			participantRepo := &mockEventParticipantRepoAPI{
				findByEventAndUserFn: func(_ context.Context, eventID, userID string) (*entity.EventParticipant, error) {
					return &entity.EventParticipant{EventID: eventID, UserID: userID, Status: entity.ParticipantStatusApplied}, nil
				},
			}
			srv := newTestServer(t, apiTestConfig{
				circleMemberRepo:     &mockCircleMemberRepoAPI{},
				eventRepo:            &mockEventRepoAPI{findByIDFn: eventByIDFn},
				eventParticipantRepo: participantRepo,
			})
			defer srv.Close()
			token := makeToken(t, testUserID1, false)

			// Act
			resp := doRequest(t, http.MethodGet, srv.URL+"/api/v1/events/"+testEventID1+"/my-status", token, nil)

			// Assert
			require.Equal(t, http.StatusOK, resp.StatusCode)
			var body gen.MyEventParticipation
			decodeJSON(t, resp, &body)
			assert.Equal(t, gen.MyEventParticipationStatusApplied, body.Status)
		})
	})

	t.Run("異常系", func(t *testing.T) {
		t.Run("JWT がない場合 401 が返る", func(t *testing.T) {
			// Arrange
			srv := newTestServer(t, apiTestConfig{
				circleMemberRepo:     &mockCircleMemberRepoAPI{},
				eventRepo:            &mockEventRepoAPI{findByIDFn: eventByIDFn},
				eventParticipantRepo: &mockEventParticipantRepoAPI{},
			})
			defer srv.Close()

			// Act
			resp := doRequest(t, http.MethodGet, srv.URL+"/api/v1/events/"+testEventID1+"/my-status", "", nil)

			// Assert
			assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)
		})

		t.Run("イベントが存在しない場合 404 が返る", func(t *testing.T) {
			// Arrange
			srv := newTestServer(t, apiTestConfig{
				circleMemberRepo:     &mockCircleMemberRepoAPI{},
				eventRepo:            &mockEventRepoAPI{},
				eventParticipantRepo: &mockEventParticipantRepoAPI{},
			})
			defer srv.Close()
			token := makeToken(t, testUserID1, false)

			// Act
			resp := doRequest(t, http.MethodGet, srv.URL+"/api/v1/events/"+testEventID1+"/my-status", token, nil)

			// Assert
			assert.Equal(t, http.StatusNotFound, resp.StatusCode)
		})
	})
}

// =============================================================================
// GET /events/{id}/confirmed-members  （JWT 必須）
// =============================================================================

func TestListConfirmedMembersAPI(t *testing.T) {
	t.Run("正常系", func(t *testing.T) {
		t.Run("確定メンバー一覧が返る", func(t *testing.T) {
			// Arrange
			participantRepo := &mockEventParticipantRepoAPI{
				findConfirmedByEventFn: func(_ context.Context, _ string) ([]*entity.EventParticipant, error) {
					return []*entity.EventParticipant{
						{EventID: testEventID1, UserID: testUserID1, Status: entity.ParticipantStatusConfirmed},
					}, nil
				},
			}
			srv := newTestServer(t, apiTestConfig{
				circleMemberRepo:     &mockCircleMemberRepoAPI{},
				eventRepo:            &mockEventRepoAPI{findByIDFn: eventByIDFn},
				eventParticipantRepo: participantRepo,
			})
			defer srv.Close()
			token := makeToken(t, testUserID1, false)

			// Act
			resp := doRequest(t, http.MethodGet, srv.URL+"/api/v1/events/"+testEventID1+"/confirmed-members", token, nil)

			// Assert
			require.Equal(t, http.StatusOK, resp.StatusCode)
			var body []gen.ConfirmedMember
			decodeJSON(t, resp, &body)
			require.Len(t, body, 1)
			assert.Equal(t, testUserID1, body[0].UserId.String())
		})
	})

	t.Run("異常系", func(t *testing.T) {
		t.Run("JWT がない場合 401 が返る", func(t *testing.T) {
			// Arrange
			srv := newTestServer(t, apiTestConfig{
				circleMemberRepo:     &mockCircleMemberRepoAPI{},
				eventRepo:            &mockEventRepoAPI{findByIDFn: eventByIDFn},
				eventParticipantRepo: &mockEventParticipantRepoAPI{},
			})
			defer srv.Close()

			// Act
			resp := doRequest(t, http.MethodGet, srv.URL+"/api/v1/events/"+testEventID1+"/confirmed-members", "", nil)

			// Assert
			assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)
		})

		t.Run("イベントが存在しない場合 404 が返る", func(t *testing.T) {
			// Arrange
			srv := newTestServer(t, apiTestConfig{
				circleMemberRepo:     &mockCircleMemberRepoAPI{},
				eventRepo:            &mockEventRepoAPI{},
				eventParticipantRepo: &mockEventParticipantRepoAPI{},
			})
			defer srv.Close()
			token := makeToken(t, testUserID1, false)

			// Act
			resp := doRequest(t, http.MethodGet, srv.URL+"/api/v1/events/"+testEventID1+"/confirmed-members", token, nil)

			// Assert
			assert.Equal(t, http.StatusNotFound, resp.StatusCode)
		})
	})
}
