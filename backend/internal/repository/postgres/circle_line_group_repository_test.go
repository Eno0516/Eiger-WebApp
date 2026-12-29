package postgres_test

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/enoro/eiger-webapp/backend/internal/domain/entity"
	"github.com/enoro/eiger-webapp/backend/internal/repository/postgres"
	"github.com/enoro/eiger-webapp/backend/pkg/apperrors"
)

// newDBWithCircles は、使い捨ての DB に、circles と circle_line_groups の表を作って返す。
// TEST_DATABASE_URL(DB を作れる権限の接続先)が未設定ならスキップ。
func newDBWithCircles(t *testing.T) *pgxpool.Pool {
	t.Helper()
	adminURL := os.Getenv("TEST_DATABASE_URL")
	if adminURL == "" {
		t.Skip("TEST_DATABASE_URL が未設定のためスキップ")
	}
	ctx := context.Background()
	admin, err := pgxpool.New(ctx, adminURL)
	require.NoError(t, err)
	t.Cleanup(admin.Close)

	name := fmt.Sprintf("eiger_linegroup_test_%d", time.Now().UnixNano())
	_, err = admin.Exec(ctx, "CREATE DATABASE "+name)
	require.NoError(t, err)
	t.Cleanup(func() { _, _ = admin.Exec(ctx, "DROP DATABASE "+name+" WITH (FORCE)") })

	u, err := url.Parse(adminURL)
	require.NoError(t, err)
	u.Path = "/" + name
	pool, err := pgxpool.New(ctx, u.String())
	require.NoError(t, err)
	t.Cleanup(pool.Close)

	// 本体のマイグレーションのうち、この表に必要なものだけを、番号順に適用する
	for _, f := range []string{"000002_create_circles", "000008_add_circles_application_form_url", "000010_create_circle_line_groups"} {
		sql, err := os.ReadFile("../../infrastructure/database/migrations/" + f + ".up.sql")
		require.NoError(t, err)
		_, err = pool.Exec(ctx, string(sql))
		require.NoError(t, err, f)
	}
	return pool
}

func TestCircleLineGroupRepository(t *testing.T) {
	ctx := context.Background()
	db := newDBWithCircles(t)
	circles := postgres.NewCircleRepository(db)
	newCircle := func(name string) string {
		c := &entity.Circle{Name: name}
		require.NoError(t, circles.Create(ctx, c))
		return c.ID
	}
	repo := postgres.NewCircleLineGroupRepository(db)

	t.Run("紐づけたグループを、サークルからも、グループからも引ける", func(t *testing.T) {
		c := newCircle("テニス部")
		require.NoError(t, repo.Link(ctx, c, "G-a"))
		g, err := repo.FindGroupID(ctx, c)
		require.NoError(t, err)
		assert.Equal(t, "G-a", g)
		got, err := repo.FindCircleIDByGroup(ctx, "G-a")
		require.NoError(t, err)
		assert.Equal(t, c, got)
	})

	t.Run("紐づいていなければ、見つからない", func(t *testing.T) {
		c := newCircle("囲碁部")
		_, err := repo.FindGroupID(ctx, c)
		assert.ErrorIs(t, err, apperrors.ErrNotFound)
		_, err = repo.FindCircleIDByGroup(ctx, "G-none")
		assert.ErrorIs(t, err, apperrors.ErrNotFound)
	})

	t.Run("サークルのグループは、別のグループに置き換えられる", func(t *testing.T) {
		c := newCircle("軽音部")
		require.NoError(t, repo.Link(ctx, c, "G-b1"))
		require.NoError(t, repo.Link(ctx, c, "G-b2"))
		g, _ := repo.FindGroupID(ctx, c)
		assert.Equal(t, "G-b2", g)
	})

	t.Run("別のサークルに紐づいているグループには、紐づけられない(409)。元の紐づけは変わらない", func(t *testing.T) {
		c1, c2 := newCircle("山岳部"), newCircle("茶道部")
		require.NoError(t, repo.Link(ctx, c1, "G-c"))
		err := repo.Link(ctx, c2, "G-c")
		assert.Equal(t, http.StatusConflict, apperrors.HTTPStatusCode(err))
		got, _ := repo.FindCircleIDByGroup(ctx, "G-c")
		assert.Equal(t, c1, got)
	})
}
