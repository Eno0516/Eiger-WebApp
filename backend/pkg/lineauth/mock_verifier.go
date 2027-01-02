package lineauth

import (
	"context"
	"errors"
	"strings"

	"github.com/enoro/eiger-webapp/backend/pkg/apperrors"
)

const mockTokenPrefix = "dev:"

// MockVerifier は開発用の検証器。LINE へは問い合わせず、"dev:<名前>" を LINE ユーザー ID "dev-<名前>" として通す。
// 本番で使われないよう、有効化は config 側で ENV=development に限っている。
type MockVerifier struct{}

func NewMockVerifier() *MockVerifier { return &MockVerifier{} }

func (MockVerifier) Verify(_ context.Context, idToken string) (string, error) {
	name, ok := strings.CutPrefix(idToken, mockTokenPrefix)
	if !ok || name == "" {
		return "", apperrors.Unauthorized(apperrors.CodeInvalidIDToken, errors.New("invalid mock id token"))
	}
	return "dev-" + name, nil
}
