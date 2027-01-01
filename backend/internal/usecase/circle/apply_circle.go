package circle

import (
	"context"
	"errors"
	"fmt"

	"github.com/enoro/eiger-webapp/backend/internal/domain/entity"
	domainrepo "github.com/enoro/eiger-webapp/backend/internal/domain/repository"
	"github.com/enoro/eiger-webapp/backend/pkg/apperrors"
)

type ApplyCircleInput struct {
	CircleID string
	UserID   string
}

// ApplyCircleUseCase はユーザーがサークルに参加申請する。
// visitor レコードを作成し、サークルの admin 全員にアプリ内通知を送る。
type ApplyCircleUseCase struct {
	circleRepo       domainrepo.CircleRepository
	circleMemberRepo domainrepo.CircleMemberRepository
	userRepo         domainrepo.UserRepository
	profileRepo      domainrepo.UserProfileRepository
	notifier         MemberNotifier
}

func NewApplyCircleUseCase(
	circleRepo domainrepo.CircleRepository,
	circleMemberRepo domainrepo.CircleMemberRepository,
	userRepo domainrepo.UserRepository,
	profileRepo domainrepo.UserProfileRepository,
	notifier MemberNotifier,
) *ApplyCircleUseCase {
	return &ApplyCircleUseCase{
		circleRepo: circleRepo, circleMemberRepo: circleMemberRepo,
		userRepo: userRepo, profileRepo: profileRepo, notifier: notifier,
	}
}

// Execute は指定サークルに visitor としてメンバーを追加し、admin に通知する。
func (uc *ApplyCircleUseCase) Execute(ctx context.Context, input ApplyCircleInput) error {
	// 初期登録（プロフィール入力）を終えた人だけが申請できる。
	applicant, err := uc.userRepo.FindByID(ctx, input.UserID)
	if err != nil && !errors.Is(err, apperrors.ErrNotFound) {
		return err
	}
	if applicant == nil || !applicant.IsRegistered {
		return apperrors.Forbidden(apperrors.CodeRegistrationRequired, nil)
	}
	circle, err := uc.circleRepo.FindByID(ctx, input.CircleID)
	if err != nil {
		return err
	}
	existing, err := uc.circleMemberRepo.FindByCircleAndUser(ctx, input.CircleID, input.UserID)
	if err != nil && !errors.Is(err, apperrors.ErrNotFound) {
		return err
	}
	if existing != nil {
		return apperrors.Conflict(apperrors.CodeAlreadyAppliedOrMember, nil)
	}
	member := &entity.CircleMember{
		CircleID: input.CircleID,
		UserID:   input.UserID,
		Role:     entity.CircleRoleVisitor,
	}
	if err := uc.circleMemberRepo.Upsert(ctx, member); err != nil {
		return fmt.Errorf("upsert member: %w", err)
	}
	uc.notifyAdmins(ctx, circle, input.UserID)
	return nil
}

// notifyAdmins は admin 全員に申請を知らせる。付随処理なので、失敗しても申請は成功させる。
func (uc *ApplyCircleUseCase) notifyAdmins(ctx context.Context, circle *entity.Circle, applicantID string) {
	admins, err := uc.circleMemberRepo.FindAdminsByCircle(ctx, circle.ID)
	if err != nil {
		return
	}
	var lineIDs []string
	for _, a := range admins {
		u, err := uc.userRepo.FindByID(ctx, a.UserID)
		if err != nil || u.LineUserID == "" {
			continue
		}
		lineIDs = append(lineIDs, u.LineUserID)
	}
	if len(lineIDs) == 0 {
		return
	}
	notice := ApplicationNotice{
		CircleID:         circle.ID,
		CircleName:       circle.Name,
		ApplicantUserID:  applicantID,
		ApplicantName:    "新しいメンバー",
		AdminLineUserIDs: lineIDs,
	}
	if p, err := uc.profileRepo.FindByUserID(ctx, applicantID); err == nil {
		if p.DisplayName != "" {
			notice.ApplicantName = p.DisplayName
		}
		notice.University, notice.Faculty, notice.Grade = p.University, p.Faculty, string(p.Grade)
	}
	uc.notifier.NotifyApplication(ctx, notice)
}

// displayNameOf は表示名を返す。プロフィールが無ければ仮の呼び方を返す。
func displayNameOf(ctx context.Context, repo domainrepo.UserProfileRepository, userID string) string {
	if p, err := repo.FindByUserID(ctx, userID); err == nil && p.DisplayName != "" {
		return p.DisplayName
	}
	return "新しいメンバー"
}
