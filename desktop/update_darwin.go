package main

import (
	"fmt"
	"time"

	"golang.org/x/sys/unix"
)

func markDownload(path string) error {
	value := fmt.Sprintf("0081;%x;VOID Control;", time.Now().Unix())
	return unix.Setxattr(path, "com.apple.quarantine", []byte(value), 0)
}
