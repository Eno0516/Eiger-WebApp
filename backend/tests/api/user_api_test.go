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

// mockUserGetRepo は user endpoint テスト用 UserRepository モック。
type mockUserGetRepo struct {
	findByIDUser *entity.User
	findByIDErr  error
	findAllUsers []*entity.User
	findAllErr   error
	updateErr    error
}

func (m *mockUserGetRepo) FindByID(_ context.Context, _ string) (*entity.User, error) {
	return m.findByIDUser, m.findByIDErr
}
func (m *mockUserGetRepo) FindByLineUserID(_ context.Context, _ string) (*entity.User, error) {
	panic("not called in these tests")
}
func (m *mockUserGetRepo) FindAll(_ context.Context) ([]*entity.User, error) {
	return m.findAllUsers, m.findAllErr
}
func (m *mockUserGetRepo) Create(_ context.Context, u *entity.User) (*entity.User, error) {
	panic("not called in these tests")
}
func (m *mockUserGetRepo) Update(_ context.Context, u *entity.User) (*entity.User, error) {
	if m.updateErr != nil {
		return nil, m.updateErr
	}
	return u, nil
}
func (m *mockUserGetRepo) Delete(_ context.Context, _ string) error {
	panic("not called in these tests")
}

var _ domainrepo.UserRepository = (*mockUserGetRepo)(nil)

// =============================================================================
// GET /users/{id}
// =============================================================================

func TestGetUserByIDAPI(t *testing.T) {
	t.Run("正常系", func(t *testing.T) {
		t.Run("ユーザー情報が返る", func(t *testing.T) {
			// Arrange
			const userID = "11111111-1111-1111-1111-111111111111"
			user := &entity.User{ID: userID, IsRegistered: true}
			srv := newTestServer(t, apiTestConfig{
				userProfileRepo: &mockUserProfileRepoAPI{}, userRepo: &mockUserGetRepo{findByIDUser: user},
			})
			defer srv.Close()
			token := makeToken(t, userID, false)

			// Act
			resp := doRequest(t, http.MethodGet, srv.URL+"/api/v1/users/"+userID, token, nil)

			// Assert
			require.Equal(t, http.StatusOK, resp.StatusCode)
			var body gen.User
			decodeJSON(t, resp, &body)
			assert.Equal(t, userID, body.Id.String())
		})
	})

	t.Run("異常系", func(t *testing.T) {
		t.Run("JWT がない場合 401 が返る", func(t *testing.T) {
			// Arrange
			srv := newTestServer(t, apiTestConfig{userProfileRepo: &mockUserProfileRepoAPI{}, userRepo: &mockUserGetRepo{}})
			defer srv.Close()

			// Act
			resp := doRequest(t, http.MethodGet, srv.URL+"/api/v1/users/user-1", "", nil)

			// Assert
			assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)
		})

		t.Run("ユーザーが存在しない場合 404 が返る", func(t *testing.T) {
			// Arrange
			srv := newTestServer(t, apiTestConfig{
				userProfileRepo: &mockUserProfileRepoAPI{}, userRepo: &mockUserGetRepo{findByIDErr: apperrors.ErrNotFound},
			})
			defer srv.Close()
			token := makeToken(t, "caller", false)

			// Act
			resp := doRequest(t, http.MethodGet, srv.URL+"/api/v1/users/22222222-2222-2222-2222-222222222222", token, nil)

			// Assert
			assert.Equal(t, http.StatusNotFound, resp.StatusCode)
		})
	})
}

// =============================================================================
// GET /users
// =============================================================================

func TestListUsersAPI(t *testing.T) {
	t.Run("正常系", func(t *testing.T) {
		t.Run("ユーザー一覧が返る", func(t *testing.T) {
			// Arrange
			users := []*entity.User{
				{ID: "11111111-1111-1111-1111-111111111111", IsRegistered: true},
				{ID: "22222222-2222-2222-2222-222222222222", IsRegistered: false},
			}
			srv := newTestServer(t, apiTestConfig{
				userProfileRepo: &mockUserProfileRepoAPI{}, userRepo: &mockUserGetRepo{findAllUsers: users},
			})
			defer srv.Close()
			token := makeToken(t, "caller", false)

			// Act
			resp := doRequest(t, http.MethodGet, srv.URL+"/api/v1/users", token, nil)

			// Assert
			require.Equal(t, http.StatusOK, resp.StatusCode)
			var body []gen.User
			decodeJSON(t, resp, &body)
			require.Len(t, body, 2)
			assert.Equal(t, "11111111-1111-1111-1111-111111111111", body[0].Id.String())
			assert.Equal(t, "22222222-2222-2222-2222-222222222222", body[1].Id.String())
		})

		t.Run("ユーザーがいない場合空のリストが返る", func(t *testing.T) {
			// Arrange
			srv := newTestServer(t, apiTestConfig{
				userProfileRepo: &mockUserProfileRepoAPI{}, userRepo: &mockUserGetRepo{findAllUsers: []*entity.User{}},
			})
			defer srv.Close()
			token := makeToken(t, "caller", false)

			// Act
			resp := doRequest(t, http.MethodGet, srv.URL+"/api/v1/users", token, nil)

			// Assert
			require.Equal(t, http.StatusOK, resp.StatusCode)
			var body []gen.User
			decodeJSON(t, resp, &body)
			assert.Empty(t, body)
		})
	})

	t.Run("異常系", func(t *testing.T) {
		t.Run("JWT がない場合 401 が返る", func(t *testing.T) {
			// Arrange
			srv := newTestServer(t, apiTestConfig{userProfileRepo: &mockUserProfileRepoAPI{}, userRepo: &mockUserGetRepo{}})
			defer srv.Close()

			// Act
			resp := doRequest(t, http.MethodGet, srv.URL+"/api/v1/users", "", nil)

			// Assert
			assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)
		})
	})
}

// =============================================================================
// PATCH /users/{id}/display-name
// =============================================================================

func TestUpdateDisplayNameAPI(t *testing.T) {
	const userID = "11111111-1111-1111-1111-111111111111"

	t.Run("正常系", func(t *testing.T) {
		t.Run("200 + 更新後のユーザーが返る", func(t *testing.T) {
			// Arrange
			user := &entity.User{ID: userID, LineUserID: "line-1"}
			profiles := &mockUserProfileRepoAPI{stored: &entity.UserProfile{UserID: userID, DisplayName: "きゅうなまえ"}}
			srv := newTestServer(t, apiTestConfig{userProfileRepo: profiles, userRepo: &mockUserGetRepo{findByIDUser: user}})
			defer srv.Close()
			token := makeToken(t, userID, false)

			// Act
			resp := doRequest(t, http.MethodPatch, srv.URL+"/api/v1/users/"+userID+"/display-name", token,
				gen.UpdateDisplayNameJSONBody{DisplayName: "あたらしい"},
			)

			// Assert
			require.Equal(t, http.StatusOK, resp.StatusCode)
			var body gen.User
			decodeJSON(t, resp, &body)
			assert.Equal(t, "あたらしい", body.DisplayName)
		})
	})

	t.Run("異常系", func(t *testing.T) {
		t.Run("JWT がない場合 401 が返る", func(t *testing.T) {
			// Arrange
			srv := newTestServer(t, apiTestConfig{userProfileRepo: &mockUserProfileRepoAPI{}, userRepo: &mockUserGetRepo{}})
			defer srv.Close()

			// Act
			resp := doRequest(t, http.MethodPatch, srv.URL+"/api/v1/users/"+userID+"/display-name", "",
				gen.UpdateDisplayNameJSONBody{DisplayName: "あたらしい"},
			)

			// Assert
			assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)
		})

		t.Run("他ユーザーの ID を指定した場合 403 が返る", func(t *testing.T) {
			// Arrange
			srv := newTestServer(t, apiTestConfig{userProfileRepo: &mockUserProfileRepoAPI{}, userRepo: &mockUserGetRepo{}})
			defer srv.Close()
			token := makeToken(t, "22222222-2222-2222-2222-222222222222", false)

			// Act
			resp := doRequest(t, http.MethodPatch, srv.URL+"/api/v1/users/"+userID+"/display-name", token,
				gen.UpdateDisplayNameJSONBody{DisplayName: "あたらしい"},
			)

			// Assert
			assert.Equal(t, http.StatusForbidden, resp.StatusCode)
		})

		t.Run("ユーザーが存在しない場合 404 が返る", func(t *testing.T) {
			// Arrange
			srv := newTestServer(t, apiTestConfig{
				userProfileRepo: &mockUserProfileRepoAPI{}, userRepo: &mockUserGetRepo{findByIDErr: apperrors.ErrNotFound},
			})
			defer srv.Close()
			token := makeToken(t, userID, false)

			// Act
			resp := doRequest(t, http.MethodPatch, srv.URL+"/api/v1/users/"+userID+"/display-name", token,
				gen.UpdateDisplayNameJSONBody{DisplayName: "あたらしい"},
			)

			// Assert
			assert.Equal(t, http.StatusNotFound, resp.StatusCode)
		})

		t.Run("あだ名がひらがな以外・7 文字以上の場合 400 が返る", func(t *testing.T) {
			for _, name := range []string{"山田", "ななもじもじもじ"} {
				// Arrange
				user := &entity.User{ID: userID, LineUserID: "line-1"}
				srv := newTestServer(t, apiTestConfig{userProfileRepo: &mockUserProfileRepoAPI{}, userRepo: &mockUserGetRepo{findByIDUser: user}})
				token := makeToken(t, userID, false)

				// Act
				resp := doRequest(t, http.MethodPatch, srv.URL+"/api/v1/users/"+userID+"/display-name", token,
					gen.UpdateDisplayNameJSONBody{DisplayName: name},
				)
				srv.Close()

				// Assert
				assert.Equal(t, http.StatusBadRequest, resp.StatusCode, name)
			}
		})

		t.Run("バリデーションエラーの場合 400 が返る", func(t *testing.T) {
			// Arrange
			user := &entity.User{ID: userID, LineUserID: "line-1"}
			srv := newTestServer(t, apiTestConfig{userProfileRepo: &mockUserProfileRepoAPI{}, userRepo: &mockUserGetRepo{findByIDUser: user}})
			defer srv.Close()
			token := makeToken(t, userID, false)

			// Act
			resp := doRequest(t, http.MethodPatch, srv.URL+"/api/v1/users/"+userID+"/display-name", token,
				gen.UpdateDisplayNameJSONBody{DisplayName: "   "},
			)

			// Assert
			assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
		})
	})
}
