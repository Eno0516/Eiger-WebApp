package circle

import "context"

// ApplicationNotice は、「参加申請が来た」ことを admin に伝える内容。
type ApplicationNotice struct {
	CircleID         string
	CircleName       string
	ApplicantUserID  string
	ApplicantName    string
	University       string // 申請者のプロフィール（未登録なら空）
	Faculty          string
	Grade            string   // B1〜B4 / M1 / M2 / D / OB / OG（未登録なら空）
	AdminLineUserIDs []string // 通知の宛先（LINE のユーザー ID）
}

// ApprovalNotice は、「参加が承認された」ことを申請者に伝える内容。
type ApprovalNotice struct {
	CircleName          string
	ApplicantLineUserID string // 通知の宛先（LINE のユーザー ID）
}

// MemberNotifier は、サークルへの参加まわりの通知（実装は LINE の Messaging API など）。
//
// 通知は付随的なもので、失敗しても申請や承認そのものは成功させる。
// そのためエラーは返さず、失敗の扱い（ログなど）は実装が持つ。
type MemberNotifier interface {
	NotifyApplication(ctx context.Context, notice ApplicationNotice)
	NotifyApproved(ctx context.Context, notice ApprovalNotice)
}

// NopNotifier は何も送らない。通知の設定がないとき（開発・テスト）に使う。
type NopNotifier struct{}

func (NopNotifier) NotifyApplication(context.Context, ApplicationNotice) {}
func (NopNotifier) NotifyApproved(context.Context, ApprovalNotice)       {}
