// Package unchecked machine の API のエラーを捨てて、golangci-lint に指摘させるテスト用のパッケージ
package unchecked

import "machine"

// machine の型情報がないと、errcheck は machine.I2C0.Configure の戻り値が error だとわからない
func Configure() {
	machine.I2C0.Configure(machine.I2CConfig{})
}
