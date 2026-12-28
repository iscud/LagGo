package frames

import "runtime"

func keepAlive(list ...any) { runtime.KeepAlive(list) }
