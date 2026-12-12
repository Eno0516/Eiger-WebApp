package line_test

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/rs/zerolog"
	"github.com/stretchr/testify/assert"

	"github.com/enoro/eiger-webapp/backend/internal/infrastructure/line"
	circleuc "github.com/enoro/eiger-webapp/backend/internal/usecase/circle"
	"github.com/enoro/eiger-webapp/backend/pkg/linemsg"
)

type pushCall struct {
	to   string
	msgs []linemsg.Message
}

type fakePusher struct {
	calls  []pushCall
	failTo string
}

func (f *fakePusher) Push(_ context.Context, to string, msgs ...linemsg.Message) error {
	f.calls = append(f.calls, pushCall{to, msgs})
	if to == f.failTo {
		return errors.New("push failed")
	}
	return nil
}

func TestNotifier(t *testing.T) {
	t.Run("申請の通知は、admin 全員に承認ボタンつきで送る", func(t *testing.T) {
		// Arrange
		p := &fakePusher{}
		n := line.NewNotifier(p, zerolog.Nop())

		// Act
		n.NotifyApplication(context.Background(), circleuc.ApplicationNotice{
			CircleID: "c1", CircleName: "テニス部", ApplicantUserID: "u1", ApplicantName: "たろう",
			AdminLineUserIDs: []string{"U-a", "U-b"},
		})

		// Assert
		assert.Len(t, p.calls, 2)
		assert.Equal(t, "U-a", p.calls[0].to)
		assert.Equal(t, "U-b", p.calls[1].to)
		assert.Equal(t, "template", p.calls[0].msgs[0]["type"])
	})

	t.Run("申請者の大学・学部・学年があれば、本文に載せる", func(t *testing.T) {
		// Arrange
		p := &fakePusher{}
		n := line.NewNotifier(p, zerolog.Nop())

		// Act
		n.NotifyApplication(context.Background(), circleuc.ApplicationNotice{
			CircleID: "c1", CircleName: "テニス部", ApplicantUserID: "u1", ApplicantName: "たろう",
			University: "東京大学", Faculty: "工学部", Grade: "B2", AdminLineUserIDs: []string{"U-a"},
		})

		// Assert
		assert.Contains(t, fmt.Sprint(p.calls[0].msgs[0]), "東京大学 工学部 B2")
	})

	t.Run("1 人への送信に失敗しても、残りの admin には送る", func(t *testing.T) {
		// Arrange
		p := &fakePusher{failTo: "U-a"}
		n := line.NewNotifier(p, zerolog.Nop())

		// Act
		n.NotifyApplication(context.Background(), circleuc.ApplicationNotice{
			CircleID: "c1", CircleName: "テニス部", ApplicantUserID: "u1", ApplicantName: "たろう",
			AdminLineUserIDs: []string{"U-a", "U-b"},
		})

		// Assert
		assert.Len(t, p.calls, 2)
	})

	t.Run("承認の通知は、申請者にサークル名つきのテキストで送る", func(t *testing.T) {
		// Arrange
		p := &fakePusher{}
		n := line.NewNotifier(p, zerolog.Nop())

		// Act
		n.NotifyApproved(context.Background(), circleuc.ApprovalNotice{CircleName: "テニス部", ApplicantLineUserID: "U-x"})

		// Assert
		assert.Len(t, p.calls, 1)
		assert.Equal(t, "U-x", p.calls[0].to)
		assert.Contains(t, p.calls[0].msgs[0]["text"], "テニス部")
	})
}
