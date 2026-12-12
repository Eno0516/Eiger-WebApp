// Package linemsg は、LINE Messaging API を使う部品（メッセージの送信・Webhook の署名検証・承認ボタン）。
// 外部ライブラリは使わず、標準ライブラリだけで書いている。
package linemsg

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"
)

const defaultBaseURL = "https://api.line.me"

// buttons テンプレートの本文の上限（画像・タイトルなしの場合）
const maxButtonsTextRunes = 160

// Message は LINE に送るメッセージ 1 件。
type Message map[string]any

// Text はテキストメッセージを作る。
func Text(text string) Message {
	return Message{"type": "text", "text": text}
}

const actionApprove = "approve"

// ApprovalData は、承認ボタンを押したときに postback で届くデータを作る。
func ApprovalData(circleID, applicantUserID string) string {
	v := url.Values{}
	v.Set("action", actionApprove)
	v.Set("circle_id", circleID)
	v.Set("user_id", applicantUserID)
	return v.Encode()
}

// ParseApprovalData は、承認ボタンの postback データから、サークルと申請者を取り出す。
// 承認のデータでない、または欠けているときは ok=false。
func ParseApprovalData(data string) (circleID, applicantUserID string, ok bool) {
	v, err := url.ParseQuery(data)
	if err != nil || v.Get("action") != actionApprove {
		return "", "", false
	}
	circleID, applicantUserID = v.Get("circle_id"), v.Get("user_id")
	if circleID == "" || applicantUserID == "" {
		return "", "", false
	}
	return circleID, applicantUserID, true
}

// ApprovalRequest は、「承認する」ボタンつきのメッセージを作る。
// altText は、通知やトーク一覧に出る文。body はボタンの上に出る本文（160 文字を超える分は切る）。
func ApprovalRequest(altText, body, circleID, applicantUserID string) Message {
	return Message{
		"type":    "template",
		"altText": altText,
		"template": map[string]any{
			"type": "buttons",
			"text": truncateRunes(body, maxButtonsTextRunes),
			"actions": []map[string]any{
				{
					"type":        "postback",
					"label":       "承認する",
					"data":        ApprovalData(circleID, applicantUserID),
					"displayText": "承認する",
				},
			},
		},
	}
}

func truncateRunes(s string, max int) string {
	r := []rune(s)
	if len(r) <= max {
		return s
	}
	return string(r[:max-1]) + "…"
}

// Client は LINE Messaging API のクライアント。
type Client struct {
	token   string
	baseURL string
	http    *http.Client
}

func NewClient(accessToken string) *Client {
	return NewClientWithBaseURL(accessToken, defaultBaseURL)
}

// NewClientWithBaseURL は、送信先の URL を指定してクライアントを作る（テスト用）。
func NewClientWithBaseURL(accessToken, baseURL string) *Client {
	return &Client{token: accessToken, baseURL: baseURL, http: &http.Client{Timeout: 10 * time.Second}}
}

// Push は、指定したユーザー（LINE のユーザー ID）にメッセージを送る。
// 相手が公式アカウントを友だち追加していないときなどは、エラーになる。
func (c *Client) Push(ctx context.Context, to string, messages ...Message) error {
	return c.post(ctx, "/v2/bot/message/push", map[string]any{"to": to, "messages": messages})
}

// Reply は、Webhook で受け取った返信トークンに、メッセージを返す。
func (c *Client) Reply(ctx context.Context, replyToken string, messages ...Message) error {
	return c.post(ctx, "/v2/bot/message/reply", map[string]any{"replyToken": replyToken, "messages": messages})
}

func (c *Client) post(ctx context.Context, path string, payload any) error {
	body, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("marshal line request: %w", err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+path, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("new line request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.token)

	resp, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("line request %s: %w", path, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode/100 != 2 {
		detail, _ := io.ReadAll(io.LimitReader(resp.Body, 1024))
		// アクセストークンは含めない
		return fmt.Errorf("line api %s: status %d: %s", path, resp.StatusCode, string(detail))
	}
	return nil
}

// VerifySignature は、Webhook の X-Line-Signature を検証する。
// 署名は、リクエスト本文を、チャネルシークレットで HMAC-SHA256 した値の Base64。
// シークレットが未設定のときは、必ず false を返す（空のシークレットで作った署名を通さないため）。
func VerifySignature(channelSecret string, body []byte, signature string) bool {
	if channelSecret == "" || signature == "" {
		return false
	}
	got, err := base64.StdEncoding.DecodeString(signature)
	if err != nil {
		return false
	}
	mac := hmac.New(sha256.New, []byte(channelSecret))
	mac.Write(body)
	return hmac.Equal(got, mac.Sum(nil))
}
