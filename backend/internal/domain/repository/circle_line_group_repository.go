package repository

import "context"

// CircleLineGroupRepository は、サークルと、公式 LINE が入っている LINE グループの対応。
// 1 サークルに 1 グループ、1 グループは 1 サークルにだけ紐づく。
type CircleLineGroupRepository interface {
	// Link は、サークルにグループを紐づける。サークルにすでに別のグループが紐づいていれば、置き換える。
	// そのグループがすでに別のサークルに紐づいていれば、何も変えず、HTTP 409 の apperrors(NewConflict)を返す。
	Link(ctx context.Context, circleID, groupID string) error
	// FindGroupID は、サークルのグループ ID を返す。紐づいていなければ apperrors.ErrNotFound。
	FindGroupID(ctx context.Context, circleID string) (string, error)
	// FindCircleIDByGroup は、グループが紐づいているサークルの ID を返す。紐づいていなければ apperrors.ErrNotFound。
	FindCircleIDByGroup(ctx context.Context, groupID string) (string, error)
}
