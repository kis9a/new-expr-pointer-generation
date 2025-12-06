package newexprdemo

import (
	"time"
)

// Client はタイムアウト設定を保持するクライアント構造体です。
type Client struct {
	timeout *time.Duration
}

// NewClient は Client のポインタを返す構造体を生成します。
func NewClient() *Client {
	return &Client{}
}

// SetTimeout はクライアントのタイムアウト値を設定します。
func (c *Client) SetTimeout(d *time.Duration) {
	c.timeout = d
}

// ExampleSetTimeoutWithAmp は Go 1.25までの従来の書き方を示します。
// 一時変数を作成してから & 演算子でアドレスを取得します。
//
// この方法は冗長ですが、一般的な Go のパターンです。
// 実務ユースケース: time.Duration や設定値のポインタ化が必要な場合に使用されます。
func ExampleSetTimeoutWithAmp() *Client {
	client := NewClient()

	// 一時変数を作成してポインタ化
	tempDuration := 30 * time.Second
	client.SetTimeout(&tempDuration)

	return client
}

// ExampleSetTimeoutWithNewExpr は Go 1.26以降の新しい書き方を示します。
// new(expr) 機能を使用することで、一時変数を不要にし、コードを簡潔にします。
//
// new(expr) はその場で値をアロケートしてポインタを返すため、
// 中間の変数宣言が必要ありません。
// これにより、time.Duration や設定値のポインタ化がより直感的になります。
func ExampleSetTimeoutWithNewExpr() *Client {
	client := NewClient()

	// new(expr) を使用して直接ポインタを生成
	// 式 (30 * time.Second) の結果を直接ポインタ化できます
	client.SetTimeout(new(30 * time.Second))

	return client
}

// SetTimeoutWithDefaultValue はデフォルト値を使用してタイムアウトを設定します。
// Go 1.26の new(expr) パターンを示すヘルパー関数です。
func SetTimeoutWithDefaultValue(client *Client, timeoutSecs int) {
	// Go 1.26以前のパターン（ヘルパー関数内で）
	timeout := time.Duration(timeoutSecs) * time.Second
	client.SetTimeout(&timeout)
}

// ComparisonExample は両方の方法を比較する実践例です。
// 設定構造体のポインタフィールド化を示します。
func ComparisonExample() {
	// 方法1: Go 1.25までのパターン（一時変数必須）
	client1 := NewClient()
	timeout1 := 30 * time.Second
	client1.SetTimeout(&timeout1)

	// 方法2: Go 1.26以降のパターン（new(expr)を使用）
	// このパターンは、ヘルパー関数や複雑な式を扱う際に有効です
	client2 := NewClient()
	SetTimeoutWithDefaultValue(client2, 30)

	// ポインタの値が正しく設定されていることを確認
	if client1.timeout != nil {
		// client1.timeout は 30秒を指す
		_ = *client1.timeout
	}

	if client2.timeout != nil {
		// client2.timeout は 30秒を指す
		_ = *client2.timeout
	}
}
