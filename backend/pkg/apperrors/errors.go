// Package apperrors は、アプリの内部で使うエラー。何が起きたか(Kind と Code)を表し、
// HTTP のステータスや利用者向けの文言は持たない(変換は handler が行う)。
package apperrors

import (
	"errors"
	"fmt"
)

// Kind は、何が起きたかの種類。分類(正常・異常)は Kind から決まる(document/errors/policy.md)。
type Kind int

const (
	KindUnknown      Kind = iota // 包まれていないエラー(想定外)
	KindInvalid                  // 正常: 入力や指定が誤っている
	KindUnauthorized             // 正常: 本人確認ができない
	KindForbidden                // 正常: 権限がない
	KindNotFound                 // 正常: 対象がない
	KindConflict                 // 正常: 今の状態と矛盾する
	KindInternal                 // 異常: システム側が正しく動けない
)

// Code は、画面との約束になる変わらないエラーコード。
type Code string

const (
	CodeBadRequest               Code = "BAD_REQUEST"
	CodeValidationFailed         Code = "VALIDATION_FAILED"
	CodeInvalidCircleID          Code = "INVALID_CIRCLE_ID"
	CodeInvalidUserID            Code = "INVALID_USER_ID"
	CodeInvalidEventID           Code = "INVALID_EVENT_ID"
	CodeInvalidCircleRole        Code = "INVALID_CIRCLE_ROLE"
	CodeInvalidParticipantStatus Code = "INVALID_PARTICIPANT_STATUS"
	CodeNotVisitor               Code = "NOT_VISITOR"
	CodeUnauthorized             Code = "UNAUTHORIZED"
	CodeInvalidIDToken           Code = "INVALID_ID_TOKEN"
	CodeForbidden                Code = "FORBIDDEN"
	CodeRegistrationRequired     Code = "REGISTRATION_REQUIRED"
	CodeNotRegisteredUser        Code = "NOT_REGISTERED_USER"
	CodeNotCircleAdmin           Code = "NOT_CIRCLE_ADMIN"
	CodeNotFound                 Code = "NOT_FOUND"
	CodeEventNotFound            Code = "EVENT_NOT_FOUND"
	CodeConflict                 Code = "CONFLICT"
	CodeAlreadyRegistered        Code = "ALREADY_REGISTERED"
	CodeAlreadyApplied           Code = "ALREADY_APPLIED"
	CodeAlreadyAppliedOrMember   Code = "ALREADY_APPLIED_OR_MEMBER"
	CodeApplicationHandled       Code = "APPLICATION_ALREADY_HANDLED"
	CodeEventAlreadyConfirmed    Code = "EVENT_ALREADY_CONFIRMED"
	CodeInternal                 Code = "INTERNAL"
)

// AppError はアプリケーション全体で使う構造化エラー。
type AppError struct {
	Kind Kind
	Code Code
	Err  error // 原因。利用者には返さず、ログにだけ出す。
}

func (e *AppError) Error() string {
	if e.Err != nil {
		return e.Err.Error()
	}
	return string(e.Code)
}

func (e *AppError) Unwrap() error {
	return e.Err
}

// --- 決まったエラー ---
// repository 層が、DB のエラーをこれらに変換する。errors.Is() で比較する。

var (
	ErrNotFound = NotFound(CodeNotFound, nil)
	ErrConflict = Conflict(CodeConflict, nil)
)

// --- 型付きコンストラクタ ---

func Invalid(code Code, err error) *AppError {
	return &AppError{Kind: KindInvalid, Code: code, Err: err}
}

func Unauthorized(code Code, err error) *AppError {
	return &AppError{Kind: KindUnauthorized, Code: code, Err: err}
}

func Forbidden(code Code, err error) *AppError {
	return &AppError{Kind: KindForbidden, Code: code, Err: err}
}

func NotFound(code Code, err error) *AppError {
	return &AppError{Kind: KindNotFound, Code: code, Err: err}
}

func Conflict(code Code, err error) *AppError {
	return &AppError{Kind: KindConflict, Code: code, Err: err}
}

// Internal は、システム側の失敗を包む。op は何をしていたか。
func Internal(op string, err error) *AppError {
	return &AppError{Kind: KindInternal, Code: CodeInternal, Err: fmt.Errorf("%s: %w", op, err)}
}

// KindOf は err の種類を返す。AppError でなければ KindUnknown。
func KindOf(err error) Kind {
	var appErr *AppError
	if errors.As(err, &appErr) {
		return appErr.Kind
	}
	return KindUnknown
}

// CodeOf は err のコードを返す。AppError でなければ CodeInternal。
func CodeOf(err error) Code {
	var appErr *AppError
	if errors.As(err, &appErr) {
		return appErr.Code
	}
	return CodeInternal
}
