package debug

import (
	"runtime/debug"
	"strings"

	"github.com/zeromicro/go-zero/core/logx"
)

func CatchPanic(panicCallback func(err any)) {
	if err := recover(); err != nil {
		logx.Errorf("PROCESS PANIC: err %s", err)
		st := debug.Stack()
		if len(st) > 0 {
			logx.Errorf("dump stack (%s):", err)
			lines := strings.Split(string(st), "\n")
			for _, line := range lines {
				logx.Error("  ", line)
			}
		} else {
			logx.Errorf("stack is empty (%s)", err)
		}
		if panicCallback != nil {
			panicCallback(err)
		}
	}
}
