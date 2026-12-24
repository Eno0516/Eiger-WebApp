// Package migrations は、イベントミニアプリの DB マイグレーション(SQL)を埋め込んで提供する。
// 版管理の表(event_schema_migrations)は本体のマイグレーションとは別なので、番号は本体と独立している。
package migrations

import "embed"

// FS は、ファイル名の順に適用する *.sql。ファイル名(拡張子を除く)がバージョンになる。
//
//go:embed *.sql
var FS embed.FS
