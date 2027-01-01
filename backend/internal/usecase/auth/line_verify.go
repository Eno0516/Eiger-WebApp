package auth

import (
	"context"

	"github.com/enoro/eiger-webapp/backend/pkg/apperrors"
)

// LINEIDTokenVerifier は LINE ID トークンの検証抽象。
// pkg/lineauth で実装する。
type LINEIDTokenVerifier interface {
	Verify(ctx context.Context, idToken string) (lineUserID string, err error)
}

type LineVerifyInput struct {
	IDToken string
}

type LineVerifyOutput struct {
	LineUserID string
}

// LineVerifyUseCase は LINE ID トークンを検証し、LineUserID（sub クレーム）を返す。
// ユーザーの取得・作成・JWT 生成は行わない。
type LineVerifyUseCase struct {
	verifier LINEIDTokenVerifier
}

func NewLineVerifyUseCase(verifier LINEIDTokenVerifier) *LineVerifyUseCase {
	return &LineVerifyUseCase{verifier: verifier}
}

func (uc *LineVerifyUseCase) Execute(ctx context.Context, input LineVerifyInput) (*LineVerifyOutput, error) {
	lineUserID, err := uc.verifier.Verify(ctx, input.IDToken)
	if err != nil {
		return nil, apperrors.Unauthorized(apperrors.CodeInvalidIDToken, err)
	}
	return &LineVerifyOutput{LineUserID: lineUserID}, nil
}
