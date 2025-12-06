package newexprdemo

import (
	"encoding/json"
	"time"
)

// Person は個人情報を表す構造体です。
// Age フィールドはポインタ型で、既知の場合のみ値を持ち、それ以外は nil となります。
type Person struct {
	Name string `json:"name"`
	Age  *int   `json:"age,omitempty"`
}

// yearsSince は与えられた時刻から現在までの年数をざっくり計算します。
func yearsSince(t time.Time) int {
	return int(time.Since(t).Hours() / (24 * 365))
}

// パターンA: Go 1.25 以前のスタイル
// 一時変数を用いて & 演算子でポインタを取得します。
// 短いコードですが、一時変数が必要になるため構文がやや冗長です。
func personJSONWithAmp(name string, born time.Time) ([]byte, error) {
	age := yearsSince(born)
	p := Person{
		Name: name,
		Age:  &age,
	}
	return json.Marshal(p)
}

// Ptr[T any] は値 v をポインタに変換するヘルパー関数です。
// Go 1.25 以前のパターンB実装で使用されます。
func Ptr[T any](v T) *T {
	return &v
}

// パターンB: Go 1.25 のスタイル
// ヘルパー関数 Ptr を使用してポインタを生成します。
// 汎用的で再利用可能ですが、ヘルパー関数の定義が必要です。
func personJSONWithPtr(name string, born time.Time) ([]byte, error) {
	p := Person{
		Name: name,
		Age:  Ptr(yearsSince(born)),
	}
	return json.Marshal(p)
}

// パターンC: Go 1.26 以降のスタイル
// new(expr) 構文を使って、式の結果を直接ポインタ化します。
// ヘルパー関数も一時変数も不要で、コードが簡潔で読みやすくなります。
func personJSONWithNewExpr(name string, born time.Time) ([]byte, error) {
	p := Person{
		Name: name,
		Age:  new(yearsSince(born)),
	}
	return json.Marshal(p)
}
