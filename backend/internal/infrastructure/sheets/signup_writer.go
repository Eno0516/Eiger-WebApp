package sheets

import "fmt"

// SignUpWriter は初期登録用スプレッドシート書き込みの初期化情報を保持する。
// 実際の書き込み処理は今後追加する。
type SignUpWriter struct {
	credentialsJSON []byte
	spreadsheetID   string
	sheetName       string
}

// NewSignUpWriter は初期登録シート書き込み用のライターを初期化する。
func NewSignUpWriter(credentialsJSON []byte, spreadsheetID, sheetName string) (*SignUpWriter, error) {
	if len(credentialsJSON) == 0 {
		return nil, fmt.Errorf("credentials is empty")
	}
	if spreadsheetID == "" {
		return nil, fmt.Errorf("spreadsheet id is empty")
	}
	if sheetName == "" {
		return nil, fmt.Errorf("sheet name is empty")
	}

	return &SignUpWriter{
		credentialsJSON: credentialsJSON,
		spreadsheetID:   spreadsheetID,
		sheetName:       sheetName,
	}, nil
}
