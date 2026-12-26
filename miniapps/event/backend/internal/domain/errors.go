// Package domain は、イベントミニアプリのドメイン共通のエラーを定義する。
// このパッケージと配下のパッケージは、標準ライブラリ以外に依存しない。
package domain

import "errors"

var (
	ErrNotFound            = errors.New("対象が見つかりません")
	ErrNotMember           = errors.New("このサークルのメンバーではありません")
	ErrNotAdmin            = errors.New("このサークルの管理者のみ操作できます")
	ErrTitleRequired       = errors.New("タイトルを入力してください")
	ErrDateRequired        = errors.New("日付を入力してください")
	ErrInvalidLineGroupURL = errors.New("LINE グループの URL が不正です(https:// から始まる URL を入力してください)")
)
