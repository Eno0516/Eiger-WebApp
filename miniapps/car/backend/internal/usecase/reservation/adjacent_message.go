package reservation

import (
	"fmt"
	"strings"
	"time"
)

var jst = time.FixedZone("JST", 9*60*60)

// adjacentText は、前後に予約があることを知らせる文面。
// 先に借りる人には「次の予約者」、後に借りる人には「直前の予約者」を伝える。
func adjacentText(carName, name, grade string, otherIsNext bool, start, end time.Time) string {
	who := strings.TrimSpace(name + " " + grade)
	when := fmt.Sprintf("%s 〜 %s", start.In(jst).Format("1/2 15:04"), end.In(jst).Format("1/2 15:04"))
	if otherIsNext {
		return fmt.Sprintf("【%s】次に借りる人が3時間以内に存在します。\n返却時間と場所にご注意のうえ超過しそうな場合には次の予約者に連絡を取って下さい。\n次回予約者 : %s\n次回の予約 : %s", carName, who, when)
	}
	return fmt.Sprintf("【%s】直前に借りる人が3時間以内に存在します。\n前の予約者の返却が遅れる場合があります。必要に応じて前の予約者に連絡を取って下さい。\n直前の予約者 : %s\n直前の予約 : %s", carName, who, when)
}
