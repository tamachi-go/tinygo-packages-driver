// Package blink TinyGo の GOROOT にしかない machine を使う、run のテスト用のパッケージ
package blink

import "machine"

// ボードの LED のピンを返す
func LED() machine.Pin {
	return machine.LED
}
