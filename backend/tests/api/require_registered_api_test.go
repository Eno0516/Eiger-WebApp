//go:build api

package api_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/enoro/eiger-webapp/backend/gen"
	"github.com/enoro/eiger-webapp/backend/internal/domain/entity"
	"github.com/enoro/eiger-webapp/backend/internal/repository/memory"
)

// 登録が完了していないユーザーは、登録に必要な API 以外を呼べない（JWT があっても 403）。
func TestRequireRegisteredAPI(t *testing.T) {
	// 初期登録の前のユーザーと、登録・メンバーの memory リポジトリを持つサーバーを用意する。
	setup := func(t *testing.T) (baseURL, token, userID string) {
		t.Helper()
		users := memory.NewUserRepository()
		u, err := users.Create(context.Background(), &entity.User{LineUserID: "line-new"})
		require.NoError(t, err)
		srv := newTestServer(t, apiTestConfig{
			userRepo:            users,
			userProfileRepo:     memory.NewUserProfileRepository(),
			circleRepo:          memory.NewCircleRepository(),
			circleMemberRepo:    memory.NewCircleMemberRepository(),
			enforceRegistration: true,
		})
		t.Cleanup(srv.Close)
		return srv.URL + "/api/v1", makeToken(t, u.ID, false), u.ID
	}

	t.Run("異常系", func(t *testing.T) {
		t.Run("未登録のユーザーが登録以外の API を呼ぶと 403 が返る", func(t *testing.T) {
			baseURL, token, userID := setup(t)
			cases := []struct{ method, path string }{
				{http.MethodGet, "/circles"},
				{http.MethodGet, "/me/circles"},
				{http.MethodPost, "/circles/c1/apply"},
				{http.MethodGet, "/users"},
				{http.MethodPatch, "/users/" + userID + "/display-name"},
				{http.MethodGet, "/events/e1/my-status"},
			}
			for _, tc := range cases {
				// Act
				resp := doRequest(t, tc.method, baseURL+tc.path, token, nil)

				// Assert
				assert.Equal(t, http.StatusForbidden, resp.StatusCode, tc.method+" "+tc.path)
			}
		})
	})

	t.Run("正常系", func(t *testing.T) {
		t.Run("未登録のユーザーでも、登録確認・登録・ログアウトは呼べる", func(t *testing.T) {
			baseURL, token, userID := setup(t)

			getResp := doRequest(t, http.MethodGet, baseURL+"/users/"+userID, token, nil)
			var me gen.User
			decodeJSON(t, getResp, &me)
			assert.Equal(t, http.StatusOK, getResp.StatusCode)
			assert.False(t, me.IsRegistered, "未登録なので is_registered は false")

			signupResp := doRequest(t, http.MethodPost, baseURL+"/auth/signup", token, gen.SignupJSONRequestBody{
				DisplayName: "たろう", University: "大阪大学", Faculty: "工学部", Grade: gen.B2,
			})
			assert.Equal(t, http.StatusCreated, signupResp.StatusCode)

			logoutResp := doRequest(t, http.MethodPost, baseURL+"/auth/logout", token, nil)
			assert.Equal(t, http.StatusOK, logoutResp.StatusCode)
		})

		t.Run("登録を完了すると、他の API も呼べるようになる", func(t *testing.T) {
			baseURL, token, userID := setup(t)
			require.Equal(t, http.StatusForbidden, doRequest(t, http.MethodGet, baseURL+"/me/circles", token, nil).StatusCode)

			doRequest(t, http.MethodPost, baseURL+"/auth/signup", token, gen.SignupJSONRequestBody{
				DisplayName: "たろう", University: "大阪大学", Faculty: "工学部", Grade: gen.B2,
			})

			assert.Equal(t, http.StatusOK, doRequest(t, http.MethodGet, baseURL+"/me/circles", token, nil).StatusCode)
			getResp := doRequest(t, http.MethodGet, baseURL+"/users/"+userID, token, nil)
			var me gen.User
			decodeJSON(t, getResp, &me)
			assert.True(t, me.IsRegistered)
		})
	})
}
