package auth

import (
	"context"
	"fmt"
)

type IssueTokenInput struct {
	UserID        string
	IsSystemAdmin bool
}

type IssueTokenOutput struct {
	Token string
}

// JWTGenerator は JWT 生成の抽象。
// pkg/jwt で実装する。
type JWTGenerator interface {
	Generate(userID string, isSystemAdmin bool) (string, error)
}

// IssueTokenUseCase はユーザー情報から JWT を発行する。
type IssueTokenUseCase struct {
	jwtGen JWTGenerator
}

func NewIssueTokenUseCase(jwtGen JWTGenerator) *IssueTokenUseCase {
	return &IssueTokenUseCase{jwtGen: jwtGen}
}

func (uc *IssueTokenUseCase) Execute(_ context.Context, input IssueTokenInput) (*IssueTokenOutput, error) {
	token, err := uc.jwtGen.Generate(input.UserID, input.IsSystemAdmin)
	if err != nil {
		return nil, fmt.Errorf("generate jwt: %w", err)
	}
	return &IssueTokenOutput{Token: token}, nil
}
