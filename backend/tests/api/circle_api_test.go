//go:build api

package api_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/enoro/eiger-webapp/backend/gen"
	"github.com/enoro/eiger-webapp/backend/internal/domain/entity"
	domainrepo "github.com/enoro/eiger-webapp/backend/internal/domain/repository"
	"github.com/enoro/eiger-webapp/backend/pkg/apperrors"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// =============================================================================
// テスト用UUID
// =============================================================================

const (
	testCircleID1 = "11111111-1111-1111-1111-111111111111"
	testUserID1   = "33333333-3333-3333-3333-333333333333"
)

// =============================================================================
// モック定義
// =============================================================================

type mockCircleRepoAPI struct {
	createErr  error
	findByIDFn func(ctx context.Context, id string) (*entity.Circle, error)
	findAllFn  func(ctx context.Context) ([]*entity.Circle, error)
	deleteErr  error
}

func (m *mockCircleRepoAPI) Create(_ context.Context, c *entity.Circle) error {
	if m.createErr != nil {
		return m.createErr
	}
	if c.ID == "" {
		c.ID = testCircleID1
	}
	return nil
}
func (m *mockCircleRepoAPI) FindByID(ctx context.Context, id string) (*entity.Circle, error) {
	if m.findByIDFn != nil {
		return m.findByIDFn(ctx, id)
	}
	return nil, apperrors.ErrNotFound
}
func (m *mockCircleRepoAPI) FindAll(ctx context.Context) ([]*entity.Circle, error) {
	if m.findAllFn != nil {
		return m.findAllFn(ctx)
	}
	return nil, nil
}
func (m *mockCircleRepoAPI) Update(_ context.Context, _ *entity.Circle) error { return nil }
func (m *mockCircleRepoAPI) Delete(_ context.Context, _ string) error         { return m.deleteErr }

var _ domainrepo.CircleRepository = (*mockCircleRepoAPI)(nil)

type mockCircleMemberRepoAPI struct {
	findByCircleAndUserFn func(ctx context.Context, circleID, userID string) (*entity.CircleMember, error)
	findByCircleFn        func(ctx context.Context, circleID string) ([]*entity.CircleMember, error)
	findByUserFn          func(ctx context.Context, userID string) ([]*entity.CircleMember, error)
	upsertErr             error
}

func (m *mockCircleMemberRepoAPI) Upsert(_ context.Context, _ *entity.CircleMember) error {
	return m.upsertErr
}
func (m *mockCircleMemberRepoAPI) FindByCircleAndUser(ctx context.Context, circleID, userID string) (*entity.CircleMember, error) {
	if m.findByCircleAndUserFn != nil {
		return m.findByCircleAndUserFn(ctx, circleID, userID)
	}
	return nil, apperrors.ErrNotFound
}
func (m *mockCircleMemberRepoAPI) FindByCircle(ctx context.Context, circleID string) ([]*entity.CircleMember, error) {
	if m.findByCircleFn != nil {
		return m.findByCircleFn(ctx, circleID)
	}
	return nil, nil
}
func (m *mockCircleMemberRepoAPI) FindByUser(ctx context.Context, userID string) ([]*entity.CircleMember, error) {
	if m.findByUserFn != nil {
		return m.findByUserFn(ctx, userID)
	}
	return nil, nil
}
func (m *mockCircleMemberRepoAPI) FindAdminsByCircle(_ context.Context, _ string) ([]*entity.CircleMember, error) {
	return nil, nil
}
func (m *mockCircleMemberRepoAPI) Delete(_ context.Context, _, _ string) error { return nil }

var _ domainrepo.CircleMemberRepository = (*mockCircleMemberRepoAPI)(nil)

// adminCircleRepo は event_api_test.go の /admin/circles/{id}/events 系テスト用の最小 circle repo。
func adminCircleRepo() *mockCircleRepoAPI {
	return &mockCircleRepoAPI{
		findAllFn: func(_ context.Context) ([]*entity.Circle, error) {
			return []*entity.Circle{{ID: testCircleID1, Name: "テストサークル"}}, nil
		},
		findByIDFn: func(_ context.Context, id string) (*entity.Circle, error) {
			return &entity.Circle{ID: id, Name: "テストサークル"}, nil
		},
	}
}

// =============================================================================
// GET /circles  （JWT 必須）
// =============================================================================

func TestGetCirclesAPI(t *testing.T) {
	t.Run("正常系", func(t *testing.T) {
		t.Run("サークル一覧が返る", func(t *testing.T) {
			// Arrange
			circleRepo := &mockCircleRepoAPI{
				findAllFn: func(_ context.Context) ([]*entity.Circle, error) {
					return []*entity.Circle{{ID: testCircleID1, Name: "サークルA"}}, nil
				},
			}
			memberRepo := &mockCircleMemberRepoAPI{}
			srv := newTestServer(t, apiTestConfig{circleRepo: circleRepo, circleMemberRepo: memberRepo})
			defer srv.Close()
			token := makeToken(t, "user-1", true)

			// Act
			resp := doRequest(t, http.MethodGet, srv.URL+"/api/v1/circles", token, nil)

			// Assert
			require.Equal(t, http.StatusOK, resp.StatusCode)
			var body []gen.Circle
			decodeJSON(t, resp, &body)
			require.Len(t, body, 1)
			assert.Equal(t, "サークルA", body[0].Name)
		})

		t.Run("どのサークルにも所属していない一般ユーザーにも、全サークルが返る（管理用の情報は含まない）", func(t *testing.T) {
			// Arrange
			circleRepo := &mockCircleRepoAPI{
				findAllFn: func(_ context.Context) ([]*entity.Circle, error) {
					return []*entity.Circle{{ID: testCircleID1, Name: "サークルA", ApplicationFormURL: "https://liff.line.me/x", SpreadsheetID: "sheet-1"}}, nil
				},
			}
			srv := newTestServer(t, apiTestConfig{circleRepo: circleRepo, circleMemberRepo: &mockCircleMemberRepoAPI{}})
			defer srv.Close()
			token := makeToken(t, "user-1", false) // system_admin ではない

			// Act
			resp := doRequest(t, http.MethodGet, srv.URL+"/api/v1/circles", token, nil)

			// Assert
			require.Equal(t, http.StatusOK, resp.StatusCode)
			var body []gen.Circle
			decodeJSON(t, resp, &body)
			require.Len(t, body, 1)
			assert.Empty(t, body[0].SpreadsheetId)
			assert.Empty(t, body[0].ApplicationFormUrl)
		})
	})

	t.Run("異常系", func(t *testing.T) {
		t.Run("JWT がない場合 401 が返る", func(t *testing.T) {
			// Arrange
			srv := newTestServer(t, apiTestConfig{
				circleRepo:       &mockCircleRepoAPI{},
				circleMemberRepo: &mockCircleMemberRepoAPI{},
			})
			defer srv.Close()

			// Act
			resp := doRequest(t, http.MethodGet, srv.URL+"/api/v1/circles", "", nil)

			// Assert
			assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)
		})
	})
}

// =============================================================================
// GET /me/circles  （JWT 必須）
// =============================================================================

func TestGetMyCirclesAPI(t *testing.T) {
	t.Run("正常系", func(t *testing.T) {
		t.Run("自分が関わっているサークルが、立場つきで返る", func(t *testing.T) {
			// Arrange
			memberRepo := &mockCircleMemberRepoAPI{
				findByUserFn: func(_ context.Context, userID string) ([]*entity.CircleMember, error) {
					require.Equal(t, testUserID1, userID)
					return []*entity.CircleMember{
						{CircleID: testCircleID1, UserID: testUserID1, Role: entity.CircleRoleVisitor},
					}, nil
				},
			}
			srv := newTestServer(t, apiTestConfig{circleRepo: &mockCircleRepoAPI{}, circleMemberRepo: memberRepo})
			defer srv.Close()
			token := makeToken(t, testUserID1, false)

			// Act
			resp := doRequest(t, http.MethodGet, srv.URL+"/api/v1/me/circles", token, nil)

			// Assert
			require.Equal(t, http.StatusOK, resp.StatusCode)
			var body []gen.MyCircleMembership
			decodeJSON(t, resp, &body)
			require.Len(t, body, 1)
			assert.Equal(t, testCircleID1, body[0].CircleId.String())
			assert.Equal(t, "visitor", body[0].Role)
		})

		t.Run("どのサークルにも関わっていないときは空の配列が返る", func(t *testing.T) {
			// Arrange
			memberRepo := &mockCircleMemberRepoAPI{
				findByUserFn: func(_ context.Context, _ string) ([]*entity.CircleMember, error) { return nil, nil },
			}
			srv := newTestServer(t, apiTestConfig{circleRepo: &mockCircleRepoAPI{}, circleMemberRepo: memberRepo})
			defer srv.Close()
			token := makeToken(t, testUserID1, false)

			// Act
			resp := doRequest(t, http.MethodGet, srv.URL+"/api/v1/me/circles", token, nil)

			// Assert
			require.Equal(t, http.StatusOK, resp.StatusCode)
			var body []gen.MyCircleMembership
			decodeJSON(t, resp, &body)
			assert.Empty(t, body)
		})
	})

	t.Run("異常系", func(t *testing.T) {
		t.Run("JWT がない場合 401 が返る", func(t *testing.T) {
			// Arrange
			srv := newTestServer(t, apiTestConfig{circleRepo: &mockCircleRepoAPI{}, circleMemberRepo: &mockCircleMemberRepoAPI{}})
			defer srv.Close()

			// Act
			resp := doRequest(t, http.MethodGet, srv.URL+"/api/v1/me/circles", "", nil)

			// Assert
			assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)
		})
	})
}

// =============================================================================
// POST /circles  （JWT + system_admin 必須）
// =============================================================================

func TestCreateCircleAPI(t *testing.T) {
	t.Run("正常系", func(t *testing.T) {
		t.Run("201 + 作成されたサークルが返る", func(t *testing.T) {
			// Arrange
			srv := newTestServer(t, apiTestConfig{
				circleRepo:       &mockCircleRepoAPI{},
				circleMemberRepo: &mockCircleMemberRepoAPI{},
			})
			defer srv.Close()
			token := makeToken(t, "admin-user", true)

			// Act
			resp := doRequest(t, http.MethodPost, srv.URL+"/api/v1/circles", token,
				gen.CreateCircleJSONRequestBody{Name: "新サークル"},
			)

			// Assert
			require.Equal(t, http.StatusCreated, resp.StatusCode)
			var body gen.Circle
			decodeJSON(t, resp, &body)
			assert.Equal(t, "新サークル", body.Name)
		})
	})

	t.Run("異常系", func(t *testing.T) {
		t.Run("JWT がない場合 401 が返る", func(t *testing.T) {
			// Arrange
			srv := newTestServer(t, apiTestConfig{
				circleRepo:       &mockCircleRepoAPI{},
				circleMemberRepo: &mockCircleMemberRepoAPI{},
			})
			defer srv.Close()

			// Act
			resp := doRequest(t, http.MethodPost, srv.URL+"/api/v1/circles", "",
				gen.CreateCircleJSONRequestBody{Name: "新サークル"},
			)

			// Assert
			assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)
		})

		t.Run("system_admin でない場合 403 が返る", func(t *testing.T) {
			// Arrange
			srv := newTestServer(t, apiTestConfig{
				circleRepo:       &mockCircleRepoAPI{},
				circleMemberRepo: &mockCircleMemberRepoAPI{},
			})
			defer srv.Close()
			token := makeToken(t, "regular-user", false)

			// Act
			resp := doRequest(t, http.MethodPost, srv.URL+"/api/v1/circles", token,
				gen.CreateCircleJSONRequestBody{Name: "新サークル"},
			)

			// Assert
			assert.Equal(t, http.StatusForbidden, resp.StatusCode)
		})
	})
}

// =============================================================================
// DELETE /circles/{id}  （JWT + system_admin 必須）
// =============================================================================

func TestDeleteCircleAPI(t *testing.T) {
	t.Run("正常系", func(t *testing.T) {
		t.Run("204 が返る", func(t *testing.T) {
			// Arrange
			circleRepo := &mockCircleRepoAPI{
				findByIDFn: func(_ context.Context, id string) (*entity.Circle, error) {
					return &entity.Circle{ID: id, Name: "サークルA"}, nil
				},
			}
			srv := newTestServer(t, apiTestConfig{
				circleRepo:       circleRepo,
				circleMemberRepo: &mockCircleMemberRepoAPI{},
			})
			defer srv.Close()
			token := makeToken(t, "admin-user", true)

			// Act
			resp := doRequest(t, http.MethodDelete, srv.URL+"/api/v1/circles/"+testCircleID1, token, nil)

			// Assert
			assert.Equal(t, http.StatusNoContent, resp.StatusCode)
		})
	})

	t.Run("異常系", func(t *testing.T) {
		t.Run("system_admin でない場合 403 が返る", func(t *testing.T) {
			// Arrange
			srv := newTestServer(t, apiTestConfig{
				circleRepo:       &mockCircleRepoAPI{},
				circleMemberRepo: &mockCircleMemberRepoAPI{},
			})
			defer srv.Close()
			token := makeToken(t, "regular-user", false)

			// Act
			resp := doRequest(t, http.MethodDelete, srv.URL+"/api/v1/circles/"+testCircleID1, token, nil)

			// Assert
			assert.Equal(t, http.StatusForbidden, resp.StatusCode)
		})
	})
}

// =============================================================================
// POST /circles/{id}/apply  （JWT 必須）
// =============================================================================

func TestApplyCircleAPI(t *testing.T) {
	t.Run("正常系", func(t *testing.T) {
		t.Run("204 が返る", func(t *testing.T) {
			// Arrange
			circleRepo := &mockCircleRepoAPI{
				findByIDFn: func(_ context.Context, id string) (*entity.Circle, error) {
					return &entity.Circle{ID: id, Name: "サークルA"}, nil
				},
			}
			memberRepo := &mockCircleMemberRepoAPI{}
			srv := newTestServer(t, apiTestConfig{
				circleRepo: circleRepo, circleMemberRepo: memberRepo,
				userRepo:        &mockUserGetRepo{findByIDUser: &entity.User{ID: "user-1", IsRegistered: true}},
				userProfileRepo: &mockUserProfileRepoAPI{},
			})
			defer srv.Close()
			token := makeToken(t, "user-1", false)

			// Act
			resp := doRequest(t, http.MethodPost, srv.URL+"/api/v1/circles/"+testCircleID1+"/apply", token, nil)

			// Assert
			assert.Equal(t, http.StatusNoContent, resp.StatusCode)
		})
	})

	t.Run("異常系", func(t *testing.T) {
		t.Run("初期登録を終えていない場合 403 が返る", func(t *testing.T) {
			// Arrange
			srv := newTestServer(t, apiTestConfig{
				circleRepo: &mockCircleRepoAPI{
					findByIDFn: func(_ context.Context, id string) (*entity.Circle, error) {
						return &entity.Circle{ID: id, Name: "サークルA"}, nil
					},
				},
				circleMemberRepo: &mockCircleMemberRepoAPI{},
				userRepo:         &mockUserGetRepo{findByIDUser: &entity.User{ID: "user-1", IsRegistered: false}},
				userProfileRepo:  &mockUserProfileRepoAPI{},
			})
			defer srv.Close()
			token := makeToken(t, "user-1", false)

			// Act
			resp := doRequest(t, http.MethodPost, srv.URL+"/api/v1/circles/"+testCircleID1+"/apply", token, nil)

			// Assert
			assert.Equal(t, http.StatusForbidden, resp.StatusCode)
		})

		t.Run("JWT がない場合 401 が返る", func(t *testing.T) {
			// Arrange
			srv := newTestServer(t, apiTestConfig{
				circleRepo:       &mockCircleRepoAPI{},
				circleMemberRepo: &mockCircleMemberRepoAPI{},
			})
			defer srv.Close()

			// Act
			resp := doRequest(t, http.MethodPost, srv.URL+"/api/v1/circles/"+testCircleID1+"/apply", "", nil)

			// Assert
			assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)
		})
	})
}

// =============================================================================
// GET /circles/{id}/members  （JWT + circle_admin 必須）
// =============================================================================

func TestGetCircleMembersAPI(t *testing.T) {
	t.Run("正常系", func(t *testing.T) {
		t.Run("メンバー一覧が返る", func(t *testing.T) {
			// Arrange
			memberRepo := &mockCircleMemberRepoAPI{
				findByCircleAndUserFn: func(_ context.Context, _, _ string) (*entity.CircleMember, error) {
					return &entity.CircleMember{Role: entity.CircleRoleAdmin}, nil
				},
				findByCircleFn: func(_ context.Context, _ string) ([]*entity.CircleMember, error) {
					return []*entity.CircleMember{
						{CircleID: testCircleID1, UserID: testUserID1, Role: entity.CircleRoleMember},
					}, nil
				},
			}
			srv := newTestServer(t, apiTestConfig{
				circleRepo:       &mockCircleRepoAPI{},
				circleMemberRepo: memberRepo,
			})
			defer srv.Close()
			token := makeToken(t, "admin-user", false)

			// Act
			resp := doRequest(t, http.MethodGet, srv.URL+"/api/v1/circles/"+testCircleID1+"/members", token, nil)

			// Assert
			require.Equal(t, http.StatusOK, resp.StatusCode)
			var body []gen.CircleMember
			decodeJSON(t, resp, &body)
			require.Len(t, body, 1)
			assert.Equal(t, gen.CircleMemberRole("member"), body[0].Role)
		})
	})

	t.Run("異常系", func(t *testing.T) {
		t.Run("JWT がない場合 401 が返る", func(t *testing.T) {
			// Arrange
			srv := newTestServer(t, apiTestConfig{
				circleRepo:       &mockCircleRepoAPI{},
				circleMemberRepo: &mockCircleMemberRepoAPI{},
			})
			defer srv.Close()

			// Act
			resp := doRequest(t, http.MethodGet, srv.URL+"/api/v1/circles/"+testCircleID1+"/members", "", nil)

			// Assert
			assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)
		})

		t.Run("circle_admin でない場合 403 が返る", func(t *testing.T) {
			// Arrange
			memberRepo := &mockCircleMemberRepoAPI{
				findByCircleAndUserFn: func(_ context.Context, _, _ string) (*entity.CircleMember, error) {
					return nil, apperrors.ErrNotFound
				},
			}
			srv := newTestServer(t, apiTestConfig{
				circleRepo:       &mockCircleRepoAPI{},
				circleMemberRepo: memberRepo,
			})
			defer srv.Close()
			token := makeToken(t, "regular-user", false)

			// Act
			resp := doRequest(t, http.MethodGet, srv.URL+"/api/v1/circles/"+testCircleID1+"/members", token, nil)

			// Assert
			assert.Equal(t, http.StatusForbidden, resp.StatusCode)
		})
	})
}

// =============================================================================
// PATCH /circles/{id}/members/{userId}/role  （JWT + circle_admin 必須）
// =============================================================================

func TestUpdateCircleMemberRoleAPI(t *testing.T) {
	t.Run("正常系", func(t *testing.T) {
		t.Run("200 + role updated が返る", func(t *testing.T) {
			// Arrange
			memberRepo := &mockCircleMemberRepoAPI{
				findByCircleAndUserFn: func(_ context.Context, _, _ string) (*entity.CircleMember, error) {
					return &entity.CircleMember{Role: entity.CircleRoleAdmin}, nil
				},
			}
			srv := newTestServer(t, apiTestConfig{
				circleRepo:       &mockCircleRepoAPI{},
				circleMemberRepo: memberRepo,
			})
			defer srv.Close()
			token := makeToken(t, "admin-user", false)

			// Act
			resp := doRequest(t, http.MethodPatch, srv.URL+"/api/v1/circles/"+testCircleID1+"/members/"+testUserID1+"/role", token,
				gen.UpdateCircleMemberRoleJSONRequestBody{Role: gen.UpdateCircleMemberRoleJSONBodyRoleMember},
			)

			// Assert
			require.Equal(t, http.StatusOK, resp.StatusCode)
		})
	})

	t.Run("異常系", func(t *testing.T) {
		t.Run("JWT がない場合 401 が返る", func(t *testing.T) {
			// Arrange
			srv := newTestServer(t, apiTestConfig{
				circleRepo:       &mockCircleRepoAPI{},
				circleMemberRepo: &mockCircleMemberRepoAPI{},
			})
			defer srv.Close()

			// Act
			resp := doRequest(t, http.MethodPatch, srv.URL+"/api/v1/circles/"+testCircleID1+"/members/"+testUserID1+"/role", "",
				gen.UpdateCircleMemberRoleJSONRequestBody{Role: gen.UpdateCircleMemberRoleJSONBodyRoleMember},
			)

			// Assert
			assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)
		})
	})
}
