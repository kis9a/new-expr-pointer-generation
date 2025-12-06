package main

import (
	"fmt"
	"time"
)

// Go 1.25互換のデモコード
// new(expr)を使わないバージョン

type Person struct {
	Name string
	Age  *int
}

func Ptr[T any](v T) *T {
	return &v
}

func main() {
	fmt.Println("=== Go 1.25互換のポインタ初期化パターン ===")
	fmt.Println()
	
	// パターン1: 一時変数 + &
	fmt.Println("【パターン1】一時変数 + & 演算子:")
	age1 := 42
	p1 := &age1
	fmt.Printf("  age := 42\n")
	fmt.Printf("  p := &age\n")
	fmt.Printf("  型: %T, 値: *p = %d\n\n", p1, *p1)
	
	// パターン2: Ptrヘルパー
	fmt.Println("【パターン2】Ptrヘルパー関数:")
	p2 := Ptr(42)
	fmt.Printf("  p := Ptr(42)\n")
	fmt.Printf("  型: %T, 値: *p = %d\n\n", p2, *p2)
	
	// パターン3: 構造体での使用
	fmt.Println("【パターン3】構造体フィールドでの使用:")
	person := Person{
		Name: "alice",
		Age:  Ptr(30),
	}
	fmt.Printf("  person := Person{ Name: \"alice\", Age: Ptr(30) }\n")
	fmt.Printf("  person.Name = %q, *person.Age = %d\n\n", person.Name, *person.Age)
	
	// パターン4: time.Duration
	fmt.Println("【パターン4】time.Durationのポインタ化:")
	timeout := 5 * time.Second
	pTimeout := &timeout
	fmt.Printf("  timeout := 5 * time.Second\n")
	fmt.Printf("  p := &timeout\n")
	fmt.Printf("  型: %T, 値: *p = %v\n", pTimeout, *pTimeout)
}
