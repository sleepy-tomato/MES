//go:build windows

package main

// setUmask0 Windows 无 umask 概念，空实现。
// 仅为保证源码树在 Windows 上可编译（本地 go vet / go test 门禁用），运行时行为不变。
func setUmask0() {}
