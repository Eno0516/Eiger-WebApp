package entity_test

import (
	"errors"
	"testing"
	"time"

	"github.com/enoro/eiger-webapp/miniapps/event/backend/internal/domain"
	"github.com/enoro/eiger-webapp/miniapps/event/backend/internal/domain/entity"
)

func strp(s string) *string { return &s }

func TestContent_Normalize(t *testing.T) {
	valid := func() entity.Content {
		return entity.Content{Title: "新歓BBQ", Date: time.Date(2026, 12, 24, 0, 0, 0, 0, time.UTC)}
	}

	t.Run("タイトルと日付があれば作れる", func(t *testing.T) {
		if _, err := valid().Normalize(); err != nil {
			t.Fatalf("作れるはず: %v", err)
		}
	})

	t.Run("タイトルの前後の空白は取り除かれる", func(t *testing.T) {
		c := valid()
		c.Title = "  新歓BBQ \n"
		got, _ := c.Normalize()
		if got.Title != "新歓BBQ" {
			t.Errorf("空白が残っている: %q", got.Title)
		}
	})

	t.Run("タイトルが空(空白だけを含む)だと作れない", func(t *testing.T) {
		for _, title := range []string{"", "  ", "\n\t"} {
			c := valid()
			c.Title = title
			if _, err := c.Normalize(); !errors.Is(err, domain.ErrTitleRequired) {
				t.Errorf("%q は ErrTitleRequired のはず: %v", title, err)
			}
		}
	})

	t.Run("日付が無いと作れない", func(t *testing.T) {
		c := valid()
		c.Date = time.Time{}
		if _, err := c.Normalize(); !errors.Is(err, domain.ErrDateRequired) {
			t.Errorf("ErrDateRequired のはず: %v", err)
		}
	})

	t.Run("日付は、時刻とタイムゾーンを捨てて「その日」だけを残す", func(t *testing.T) {
		jst := time.FixedZone("JST", 9*60*60)
		c := valid()
		c.Date = time.Date(2026, 12, 24, 23, 30, 0, 0, jst)
		got, _ := c.Normalize()
		if want := time.Date(2026, 12, 24, 0, 0, 0, 0, time.UTC); !got.Date.Equal(want) {
			t.Errorf("12/24 のままのはず: %v", got.Date)
		}
	})

	t.Run("LINE グループの URL は、設定しなくてよい", func(t *testing.T) {
		for _, u := range []*string{nil, strp(""), strp("   ")} {
			c := valid()
			c.LineGroupURL = u
			got, err := c.Normalize()
			if err != nil || got.LineGroupURL != nil {
				t.Errorf("未設定(nil)になるはず: %v %v", got.LineGroupURL, err)
			}
		}
	})

	t.Run("LINE グループの URL は、https の URL だけ設定できる", func(t *testing.T) {
		c := valid()
		c.LineGroupURL = strp(" https://line.me/ti/g/abc ")
		got, err := c.Normalize()
		if err != nil || got.LineGroupURL == nil || *got.LineGroupURL != "https://line.me/ti/g/abc" {
			t.Errorf("前後の空白を取って設定されるはず: %v %v", got.LineGroupURL, err)
		}
		for _, bad := range []string{"http://line.me/ti/g/abc", "javascript:alert(1)", "line.me/ti/g/abc", "https://"} {
			c := valid()
			c.LineGroupURL = strp(bad)
			if _, err := c.Normalize(); !errors.Is(err, domain.ErrInvalidLineGroupURL) {
				t.Errorf("%q は ErrInvalidLineGroupURL のはず: %v", bad, err)
			}
		}
	})
}
