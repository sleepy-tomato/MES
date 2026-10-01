//go:build !windows

package main

import "syscall"

// setUmask0 取消 umask 掩码（Linux/Docker 内必须，否则上传目录 0750 导致 nginx 403）
func setUmask0() {
	syscall.Umask(0)
}
