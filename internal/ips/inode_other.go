//go:build !linux

package ips

import "os"

func inode(os.FileInfo) uint64 { return 0 }
