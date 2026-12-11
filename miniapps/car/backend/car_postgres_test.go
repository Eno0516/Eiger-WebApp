package car_test

import (
	"context"
	"testing"
	"time"

	car "github.com/enoro/eiger-webapp/miniapps/car/backend"
	"github.com/enoro/eiger-webapp/miniapps/car/backend/internal/testutil/pgtest"
)

// 本体が実際にやる手順(マイグレーション → DB を渡して NewHandler)で、予約から返却までの流れを通す。
// CAR_TEST_DATABASE_URL が未設定の場合は、スキップされる。
func TestNewHandler_PostgreSQLで予約から返却まで通る(t *testing.T) {
	ctx := context.Background()
	pool := pgtest.NewEmpty(t)
	if err := car.Migrate(ctx, pool); err != nil {
		t.Fatalf("マイグレーションできるはず: %v", err)
	}
	// 車を登録する経路は #12。ここでは、サークルが車を持っている状態を SQL で作る。
	if _, err := pool.Exec(ctx, `INSERT INTO car_cars (id, circle_id, name, plate_number, available) VALUES ('car-1', 'circle-1', 'サークルカー', '品川 300 あ 12-34', true)`); err != nil {
		t.Fatal(err)
	}

	h := host{members: map[string]bool{"circle-1/member-1": true, "circle-1/member-2": true}}
	handler := car.NewHandler(car.Deps{Members: h, Identity: h, DB: pool})
	start := time.Now().Add(time.Hour).UTC().Truncate(time.Second)
	end := start.Add(2 * time.Hour)
	body := `{"start":"` + start.Format(time.RFC3339) + `","end":"` + end.Format(time.RFC3339) + `"}`

	status, created := send(t, handler, "POST", "/cars/car-1/reservations", "member-1", body)
	if status != 201 {
		t.Fatalf("予約できるはず: %d %v", status, created)
	}
	id, _ := created["id"].(string)

	// 同じ時間帯は、別のメンバーでも予約できない。
	if status, got := send(t, handler, "POST", "/cars/car-1/reservations", "member-2", body); status != 409 {
		t.Errorf("重複は 409 のはず: %d %v", status, got)
	}

	// 別の NewHandler(=サーバーの再起動を模す)からも、予約が見える。
	restarted := car.NewHandler(car.Deps{Members: h, Identity: h, DB: pool})
	status, mine := send(t, restarted, "GET", "/circles/circle-1/reservations/mine", "member-1", "")
	if list, _ := mine["reservations"].([]any); status != 200 || len(list) != 1 {
		t.Fatalf("再起動後も予約が残っているはず: %d %v", status, mine)
	}

	// カレンダーに出る → キャンセルすると出なくなる。
	calendar := "/circles/circle-1/reservations?from=" + start.Add(-time.Hour).Format(time.RFC3339) + "&to=" + end.Add(time.Hour).Format(time.RFC3339)
	if _, got := send(t, handler, "GET", calendar, "member-2", ""); len(got["reservations"].([]any)) != 1 {
		t.Errorf("カレンダーに 1 件出るはず: %v", got)
	}
	if status, got := send(t, handler, "POST", "/reservations/"+id+"/cancel", "member-1", ""); status != 200 {
		t.Fatalf("キャンセルできるはず: %d %v", status, got)
	}
	if _, got := send(t, handler, "GET", calendar, "member-2", ""); len(got["reservations"].([]any)) != 0 {
		t.Errorf("キャンセル後はカレンダーに出ないはず: %v", got)
	}

	// キャンセルで空いた時間帯は、別のメンバーが予約でき、開始 → 位置の申告 → 駐車場所つきで返却できる。
	status, second := send(t, handler, "POST", "/cars/car-1/reservations", "member-2", body)
	if status != 201 {
		t.Fatalf("空いた時間帯は予約できるはず: %d %v", status, second)
	}
	id2, _ := second["id"].(string)
	if status, got := send(t, handler, "POST", "/reservations/"+id2+"/start", "member-2", ""); status != 200 {
		t.Fatalf("開始できるはず: %d %v", status, got)
	}
	if status, got := send(t, handler, "POST", "/reservations/"+id2+"/location", "member-2", `{"link":"https://maps.app.goo.gl/AbCdEf123","note":"途中"}`); status != 201 {
		t.Fatalf("位置を申告できるはず: %d %v", status, got)
	}
	if status, got := send(t, handler, "POST", "/reservations/"+id2+"/return", "member-2",
		`{"distanceKm":30,"note":"給油済み","parkingLink":"https://maps.app.goo.gl/Parking9","parkingNote":"駅前"}`); status != 200 {
		t.Fatalf("返却できるはず: %d %v", status, got)
	}
	status, loc := send(t, restarted, "GET", "/cars/car-1/location", "member-1", "")
	if status != 200 || loc["link"] != "https://maps.app.goo.gl/Parking9" || loc["note"] != "駅前" {
		t.Errorf("最新の位置は返却時の駐車場所のはず: %d %v", status, loc)
	}
}
