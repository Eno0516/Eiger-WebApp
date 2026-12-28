package lineauth_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/enoro/eiger-webapp/backend/pkg/lineauth"
)

func TestMockVerifier_Verify(t *testing.T) {
	v := lineauth.NewMockVerifier()

	t.Run("dev:<名前> のトークンは、名前ごとに別の LINE ユーザー ID として通る", func(t *testing.T) {
		a, err := v.Verify(context.Background(), "dev:alice")
		require.NoError(t, err)
		b, err := v.Verify(context.Background(), "dev:bob")
		require.NoError(t, err)

		assert.Equal(t, "dev-alice", a)
		assert.NotEqual(t, a, b)
	})

	t.Run("dev: で始まらないトークンは拒否する", func(t *testing.T) {
		_, err := v.Verify(context.Background(), "real-line-id-token")
		require.Error(t, err)
	})

	t.Run("名前が空のトークンは拒否する", func(t *testing.T) {
		_, err := v.Verify(context.Background(), "dev:")
		require.Error(t, err)
	})
}
