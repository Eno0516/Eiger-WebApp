package controller

import (
	"net/http"

	"github.com/enoro/eiger-webapp/backend/pkg/apperrors"
)

// 内部のエラー(Kind と Code)を、HTTP のステータスと利用者向けの文言に変換する表。
// KindUnknown と KindInternal は表に置かず、500 にする。
var statusByKind = map[apperrors.Kind]int{
	apperrors.KindInvalid:      http.StatusBadRequest,
	apperrors.KindUnauthorized: http.StatusUnauthorized,
	apperrors.KindForbidden:    http.StatusForbidden,
	apperrors.KindNotFound:     http.StatusNotFound,
	apperrors.KindConflict:     http.StatusConflict,
}

var messageByCode = map[apperrors.Code]string{
	apperrors.CodeBadRequest:               "bad request",
	apperrors.CodeValidationFailed:         "validation failed",
	apperrors.CodeInvalidCircleID:          "invalid circle id",
	apperrors.CodeInvalidUserID:            "invalid user id",
	apperrors.CodeInvalidEventID:           "invalid event id",
	apperrors.CodeInvalidCircleRole:        "invalid circle role",
	apperrors.CodeInvalidParticipantStatus: "invalid status",
	apperrors.CodeNotVisitor:               "target user is not a visitor",
	apperrors.CodeUnauthorized:             "unauthorized",
	apperrors.CodeInvalidIDToken:           "invalid id token",
	apperrors.CodeForbidden:                "forbidden",
	apperrors.CodeRegistrationRequired:     "registration is required to apply",
	apperrors.CodeNotRegisteredUser:        "not a registered user",
	apperrors.CodeNotCircleAdmin:           "only circle admins can approve",
	apperrors.CodeNotFound:                 "not found",
	apperrors.CodeEventNotFound:            "event not found",
	apperrors.CodeConflict:                 "conflict",
	apperrors.CodeAlreadyRegistered:        "already registered",
	apperrors.CodeAlreadyApplied:           "already applied",
	apperrors.CodeAlreadyAppliedOrMember:   "already applied or member",
	apperrors.CodeApplicationHandled:       "application already handled",
	apperrors.CodeEventAlreadyConfirmed:    "event already confirmed",
	apperrors.CodeInternal:                 "internal server error",
}

func statusOf(err error) int {
	if status, ok := statusByKind[apperrors.KindOf(err)]; ok {
		return status
	}
	return http.StatusInternalServerError
}

func messageOf(err error) string {
	if message, ok := messageByCode[apperrors.CodeOf(err)]; ok {
		return message
	}
	return messageByCode[apperrors.CodeInternal]
}
