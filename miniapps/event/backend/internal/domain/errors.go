// Package domain は、イベントミニアプリのドメイン共通のエラーを定義する。
// このパッケージと配下のパッケージは、標準ライブラリ以外に依存しない。
package domain

import "errors"

var (
	ErrNotFound              = errors.New("対象が見つかりません")
	ErrNotMember             = errors.New("このサークルのメンバーではありません")
	ErrNotAdmin              = errors.New("このサークルの管理者のみ操作できます")
	ErrTitleRequired         = errors.New("タイトルを入力してください")
	ErrDateRequired          = errors.New("日付を入力してください")
	ErrInvalidLineGroupURL   = errors.New("LINE グループの URL が不正です(https:// から始まる URL を入力してください)")
	ErrQuestionLabelRequired = errors.New("質問の文言を入力してください")
	ErrInvalidQuestionKind   = errors.New("質問の種類が不正です")
	ErrOptionsRequired       = errors.New("選択式の質問には、選択肢を 1 つ以上入力してください")
	ErrInvalidOption         = errors.New("選択肢が不正です(空の選択肢や、重複した選択肢は設定できません)")
	ErrOptionsNotAllowed     = errors.New("自由入力の質問には、選択肢を設定できません")
	ErrQuestionsLocked       = errors.New("参加申込が入っているため、質問は変更できません")
	ErrAlreadyApplied        = errors.New("すでに参加を申し込んでいます")
	ErrNotApplied            = errors.New("参加を申し込んでいません")
	ErrApplicationClosed     = errors.New("見送りとなったため、回答は変更できません")
	ErrUnknownQuestion       = errors.New("存在しない質問への回答が含まれています")
	ErrAnswerRequired        = errors.New("必須の質問に回答してください")
	ErrInvalidAnswer         = errors.New("回答が不正です")
	ErrInvalidStatus         = errors.New("状態は、参加可か見送りのどちらかを指定してください")
	ErrNoTargets             = errors.New("対象の参加者を選んでください")
	ErrEventConfirmed        = errors.New("このイベントは確定済みのため、変更できません")
	ErrQuestionsChanged      = errors.New("質問が変更されたため、もう一度お試しください")
	ErrPastSchedule          = errors.New("過去の日時は予約できません")
	ErrGroupNotLinked        = errors.New("サークルの LINE グループが連携されていません")
	ErrNotScheduled          = errors.New("送信済み、または取り消し済みの予約は変更できません")
)
