package main

import (
	"fmt"
)

// Go 1.26 の new(expr) 機能デモンストレーション
//
// 使い方（gotipでの試行方法）:
//   1. gotip をインストール:
//      $ go install golang.org/dl/gotip@latest
//      $ gotip download
//
//   2. このモジュールを初期化（既に go.mod がある場合は不要）:
//      $ gotip mod init github.com/kis9a/new-expr-pointer-generation
//
//   3. デモを実行:
//      $ gotip run ./cmd/demo
//
//   4. テストを実行:
//      $ gotip test ./...
//
// 【重要】Go 1.26 から、new() 組み込み関数が値リテラルに対応しました。
// 従来の new(T) 記法（型Tのゼロ値へのポインタを生成）は引き続き利用可能です。

func demo() {
	fmt.Println("=== Go 1.26 new(expr) デモンストレーション ===")
	fmt.Println()

	// 例1: 整数リテラルのポインタ化
	// new(42) で *int 型のポインタを取得し、その中身は 42
	fmt.Println("【例1】整数リテラルのポインタ化:")
	pInt := new(42)
	fmt.Printf("  pInt := new(42)\n")
	fmt.Printf("  型: %T, 値: *pInt = %d\n\n", pInt, *pInt)

	// 例2: 文字列リテラルのポインタ化
	// new("go") で *string 型のポインタを取得し、その中身は "go"
	fmt.Println("【例2】文字列リテラルのポインタ化:")
	pStr := new("go")
	fmt.Printf("  pStr := new(\"go\")\n")
	fmt.Printf("  型: %T, 値: *pStr = %q\n\n", pStr, *pStr)

	// 例3: スライスリテラルのポインタ化
	// new([]int{1, 2, 3}) で *[]int 型のポインタを取得し、
	// その中身はスライス自体
	fmt.Println("【例3】スライスリテラルのポインタ化:")
	pSlice := new([]int{1, 2, 3})
	fmt.Printf("  pSlice := new([]int{1, 2, 3})\n")
	fmt.Printf("  型: %T, 値: *pSlice = %v\n\n", pSlice, *pSlice)

	// 例4: 構造体リテラルのポインタ化
	// new(struct { ... }{...}) で構造体へのポインタを取得
	// これは従来の &struct { ... }{...} と同等です
	fmt.Println("【例4】構造体リテラルのポインタ化:")
	pStruct := new(struct {
		Name string
		Age  int
	}{
		Name: "alice",
		Age:  30,
	})
	fmt.Printf("  pStruct := new(struct { Name string; Age int }{ Name: \"alice\", Age: 30 })\n")
	fmt.Printf("  型: %T\n", pStruct)
	fmt.Printf("  値: pStruct.Name = %q, pStruct.Age = %d\n\n", pStruct.Name, pStruct.Age)

	// 【従来の new(T) との互換性】
	// Go 1.26 では、従来の new(T) 記法も引き続き動作します。
	// これは型Tのゼロ値へのポインタを生成します。
	fmt.Println("【従来の new(T) 記法との互換性】:")
	pIntZero := new(int)
	fmt.Printf("  pIntZero := new(int)  // ゼロ値へのポインタ\n")
	fmt.Printf("  型: %T, 値: *pIntZero = %d\n", pIntZero, *pIntZero)
	pStrZero := new(string)
	fmt.Printf("  pStrZero := new(string)  // ゼロ値へのポインタ\n")
	fmt.Printf("  型: %T, 値: *pStrZero = %q\n\n", pStrZero, *pStrZero)

	// 【コンパイルエラーになる例】
	// new(nil) はコンパイルエラーになります。
	// nil は型を持たないため、new() の引数として指定できません。
	//   pNil := new(nil)  // ❌ エラー: use of untyped nil
	fmt.Println("【注意】new(nil) はコンパイルエラー:")
	fmt.Println("  new(nil) は許可されていません（nil は型を持たないため）")
	fmt.Println("  エラー: use of untyped nil")
}

func main() {
	demo()
}
