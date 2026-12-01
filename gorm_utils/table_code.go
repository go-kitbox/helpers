package gorm_utils

import (
	"runtime"
	"strconv"
	"strings"
	"sync"
)

var (
	tenantCodeCtx sync.Map // goid -> tenantCode
)

// 获取当前goroutine id（轻量版）
func getGID() uint64 {
	b := make([]byte, 64)
	b = b[:runtime.Stack(b, false)]
	bs := strings.Fields(strings.TrimPrefix(string(b), "goroutine "))[0]
	n, _ := strconv.ParseUint(bs, 10, 64)
	return n
}

func SetTenantCode(tenantCode string) {
	gid := getGID()
	tenantCodeCtx.Store(gid, tenantCode)
}

func GetTenantCode() string {
	gid := getGID()
	if val, ok := tenantCodeCtx.Load(gid); ok {
		return val.(string)
	}
	return ""
}

func Clear() {
	gid := getGID()
	tenantCodeCtx.Delete(gid)
}
