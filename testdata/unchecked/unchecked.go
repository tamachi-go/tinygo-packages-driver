// Package unchecked machine の API のエラーを捨てて、golangci-lint に指摘させるテスト用のパッケージ
package unchecked

import "machine"

// Configure errcheck は machine の型情報がないと、戻り値が error だとわからない
func Configure() {
	machine.I2C0.Configure(machine.I2CConfig{})
}
