//go:build !darwin && !windows

package main

import "context"

func tray(ctx context.Context, _ func() bool, openNow bool, open func()) {
	if openNow {
		open()
	}
	<-ctx.Done()
}
