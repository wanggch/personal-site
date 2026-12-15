package main

import (
	"fmt"
	"runtime"
	"syscall"
)

// peakRSS 用 getrusage 报告进程的峰值常驻内存。Linux 单位是 KB，macOS 是字节。
func peakRSS() {
	var ru syscall.Rusage
	if err := syscall.Getrusage(syscall.RUSAGE_SELF, &ru); err != nil {
		return
	}
	mb := float64(ru.Maxrss) / 1024
	if runtime.GOOS == "darwin" {
		mb = float64(ru.Maxrss) / 1024 / 1024
	}
	fmt.Printf("  进程峰值 RSS（getrusage）：%.1f MB\n", mb)
}
