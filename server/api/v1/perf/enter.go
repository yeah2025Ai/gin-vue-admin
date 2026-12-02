package perf

import "github.com/flipped-aurora/gin-vue-admin/server/service"

type ApiGroup struct {
	PerfApi
}

var perfService = service.ServiceGroupApp.PerfServiceGroup.PerfService
