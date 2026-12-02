package perf

import api "github.com/flipped-aurora/gin-vue-admin/server/api/v1"

type RouterGroup struct {
	PerfRouter
}

var perfApi = api.ApiGroupApp.PerfApiGroup.PerfApi
