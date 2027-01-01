//go:build api

package api_test

import (
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/enoro/eiger-webapp/backend/gen"
	"github.com/enoro/eiger-webapp/backend/internal/domain/entity"
	"github.com/enoro/eiger-webapp/backend/pkg/apperrors"
)

// =============================================================================
// テストケース
// =============================================================================

func TestLineAuthAPI(t *testing.T) {
	t.Run("正常系", func(t *testing.T) {
		t.Run("既存ユーザーの場合 200 + is_new_user=false が返る", func(t *testing.T) {
			// Arrange
			existingUser := &entity.User{ID: "user-1", LineUserID: "line-123", DisplayName: "テストユーザー"}
			srv := newTestServer(t, apiTestConfig{
				userRepo:     &mockLineAuthUserRepo{findByLineUserIDUser: existingUser},
				lineVerifier: &mockVerifier{lineUserID: "line-123"},
				jwtGenUC:     &mockJWTGen{token: "jwt-token"},
			})
			defer srv.Close()

			// Act
			resp := doRequest(t, http.MethodPost, srv.URL+"/api/v1/auth/line", "", gen.LineAuthJSONRequestBody{IdToken: "valid-token"})

			// Assert
			require.Equal(t, http.StatusOK, resp.StatusCode)
			var body gen.LoginResponse
			decodeJSON(t, resp, &body)
			assert.Equal(t, "jwt-token", body.Token)
			assert.False(t, body.IsNewUser)
		})

		t.Run("新規ユーザーの場合 200 + is_new_user=true が返る", func(t *testing.T) {
			// Arrange
			srv := newTestServer(t, apiTestConfig{
				userRepo:     &mockLineAuthUserRepo{findByLineUserIDErr: apperrors.ErrNotFound},
				lineVerifier: &mockVerifier{lineUserID: "line-456"},
				jwtGenUC:     &mockJWTGen{token: "new-jwt-token"},
			})
			defer srv.Close()

			// Act
			resp := doRequest(t, http.MethodPost, srv.URL+"/api/v1/auth/line", "", gen.LineAuthJSONRequestBody{IdToken: "valid-token"})

			// Assert
			require.Equal(t, http.StatusOK, resp.StatusCode)
			var body gen.LoginResponse
			decodeJSON(t, resp, &body)
			assert.Equal(t, "new-jwt-token", body.Token)
			assert.True(t, body.IsNewUser)
		})
	})

	t.Run("異常系", func(t *testing.T) {
		t.Run("無効な ID トークンの場合 401 が返る", func(t *testing.T) {
			// Arrange
			srv := newTestServer(t, apiTestConfig{
				userRepo:     &mockLineAuthUserRepo{},
				lineVerifier: &mockVerifier{err: apperrors.Unauthorized(apperrors.CodeInvalidIDToken, nil)},
				jwtGenUC:     &mockJWTGen{},
			})
			defer srv.Close()

			// Act
			resp := doRequest(t, http.MethodPost, srv.URL+"/api/v1/auth/line", "", gen.LineAuthJSONRequestBody{IdToken: "bad-token"})

			// Assert
			assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)
		})

		t.Run("リクエストボディが不正な場合 400 が返る", func(t *testing.T) {
			// Arrange
			srv := newTestServer(t, apiTestConfig{
				userRepo:     &mockLineAuthUserRepo{},
				lineVerifier: &mockVerifier{},
				jwtGenUC:     &mockJWTGen{},
			})
			defer srv.Close()

			// Act
			req, _ := http.NewRequest(http.MethodPost, srv.URL+"/api/v1/auth/line", strings.NewReader("{invalid json}"))
			req.Header.Set("Content-Type", "application/json")
			resp, err := http.DefaultClient.Do(req)
			require.NoError(t, err)
			defer resp.Body.Close()

			// Assert
			assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
		})
	})
}

func TestLogoutAPI(t *testing.T) {
	t.Run("正常系", func(t *testing.T) {
		t.Run("200 + logged out メッセージが返る", func(t *testing.T) {
			// Arrange
			srv := newTestServer(t, apiTestConfig{})
			defer srv.Close()
			token := makeToken(t, "user-1", false)

			// Act
			resp := doRequest(t, http.MethodPost, srv.URL+"/api/v1/auth/logout", token, nil)

			// Assert
			require.Equal(t, http.StatusOK, resp.StatusCode)
			var body gen.MessageResponse
			decodeJSON(t, resp, &body)
			assert.Equal(t, "logged out", body.Message)
		})
	})

	t.Run("異常系", func(t *testing.T) {
		t.Run("トークンなしの場合401が返る", func(t *testing.T) {
			// Arrange
			srv := newTestServer(t, apiTestConfig{})
			defer srv.Close()

			// Act
			resp := doRequest(t, http.MethodPost, srv.URL+"/api/v1/auth/logout", "", nil)
			defer resp.Body.Close()

			// Assert
			assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)
		})
	})
}

func TestRegisterAPI(t *testing.T) {
	t.Run("正常系", func(t *testing.T) {
		t.Run("201 + display_name が返る", func(t *testing.T) {
			// Arrange
			user := &entity.User{ID: "user-1", LineUserID: "line-1", IsRegistered: false}
			srv := newTestServer(t, apiTestConfig{
				userRepo:        &mockFullUserRepo{findByIDUser: user, updateUser: user},
				userProfileRepo: &mockUserProfileRepoAPI{},
			})
			defer srv.Close()
			token := makeToken(t, "user-1", false)

			// Act
			resp := doRequest(t, http.MethodPost, srv.URL+"/api/v1/auth/signup", token, gen.SignupJSONRequestBody{
				DisplayName: "たろう",
				University:  "○○大学",
				Faculty:     "工学部",
				Grade:       gen.B2,
			})

			// Assert
			require.Equal(t, http.StatusCreated, resp.StatusCode)
			var body gen.RegisterResponse
			decodeJSON(t, resp, &body)
			assert.Equal(t, "たろう", body.DisplayName)
		})
	})

	t.Run("異常系", func(t *testing.T) {
		t.Run("JWT がない場合 401 が返る", func(t *testing.T) {
			// Arrange
			srv := newTestServer(t, apiTestConfig{
				userRepo:        &mockFullUserRepo{},
				userProfileRepo: &mockUserProfileRepoAPI{},
			})
			defer srv.Close()

			// Act
			resp := doRequest(t, http.MethodPost, srv.URL+"/api/v1/auth/signup", "", gen.SignupJSONRequestBody{DisplayName: "テスト"})

			// Assert
			assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)
		})

		t.Run("あだ名がひらがな 6 文字以内でない場合 400 が返る", func(t *testing.T) {
			// Arrange
			user := &entity.User{ID: "user-3", LineUserID: "line-3"}
			srv := newTestServer(t, apiTestConfig{
				userRepo:        &mockFullUserRepo{findByIDUser: user, updateUser: user},
				userProfileRepo: &mockUserProfileRepoAPI{},
			})
			defer srv.Close()
			token := makeToken(t, "user-3", false)

			// Act
			resp := doRequest(t, http.MethodPost, srv.URL+"/api/v1/auth/signup", token, gen.SignupJSONRequestBody{
				DisplayName: "山田太郎", University: "○○大学", Faculty: "工学部", Grade: gen.B2,
			})

			// Assert
			assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
		})

		t.Run("学年が選択肢にない場合 400 が返る", func(t *testing.T) {
			// Arrange
			user := &entity.User{ID: "user-4", LineUserID: "line-4"}
			srv := newTestServer(t, apiTestConfig{
				userRepo:        &mockFullUserRepo{findByIDUser: user, updateUser: user},
				userProfileRepo: &mockUserProfileRepoAPI{},
			})
			defer srv.Close()
			token := makeToken(t, "user-4", false)

			// Act
			resp := doRequest(t, http.MethodPost, srv.URL+"/api/v1/auth/signup", token, gen.SignupJSONRequestBody{
				DisplayName: "たろう", University: "○○大学", Faculty: "工学部", Grade: "B5",
			})

			// Assert
			assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
		})

		t.Run("登録済みで必須項目も揃っている場合 409 が返る", func(t *testing.T) {
			// Arrange
			registeredUser := &entity.User{ID: "user-2", LineUserID: "line-2", IsRegistered: true}
			complete := &entity.UserProfile{UserID: "user-2", DisplayName: "はなこ", University: "○○大学", Faculty: "文学部", Grade: entity.GradeB1}
			srv := newTestServer(t, apiTestConfig{
				userRepo:        &mockFullUserRepo{findByIDUser: registeredUser},
				userProfileRepo: &mockUserProfileRepoAPI{stored: complete},
			})
			defer srv.Close()
			token := makeToken(t, "user-2", false)

			// Act
			resp := doRequest(t, http.MethodPost, srv.URL+"/api/v1/auth/signup", token, gen.SignupJSONRequestBody{
				DisplayName: "はなこ", University: "○○大学", Faculty: "文学部", Grade: gen.B1,
			})

			// Assert
			assert.Equal(t, http.StatusConflict, resp.StatusCode)
		})
	})
}
