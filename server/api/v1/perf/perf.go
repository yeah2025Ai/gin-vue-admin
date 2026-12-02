package perf

import (
	"strconv"

	"github.com/flipped-aurora/gin-vue-admin/server/global"
	"github.com/flipped-aurora/gin-vue-admin/server/model/common/response"
	"github.com/flipped-aurora/gin-vue-admin/server/model/perf"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type PerfApi struct{}

func (a *PerfApi) GetProjects(c *gin.Context) {
	list, err := perfService.GetProjects()
	if err != nil {
		global.GVA_LOG.Error("获取项目失败", zap.Error(err))
		response.FailWithMessage("获取失败", c)
		return
	}
	response.OkWithData(list, c)
}

func (a *PerfApi) CreateProject(c *gin.Context) {
	var p perf.Project
	if err := c.ShouldBindJSON(&p); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	if err := perfService.CreateProject(&p); err != nil {
		response.FailWithMessage("创建失败", c)
		return
	}
	response.OkWithData(p, c)
}

func (a *PerfApi) UpdateProject(c *gin.Context) {
	var p perf.Project
	if err := c.ShouldBindJSON(&p); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	if err := perfService.UpdateProject(&p); err != nil {
		response.FailWithMessage("更新失败", c)
		return
	}
	response.OkWithData(p, c)
}

func (a *PerfApi) GetMetrics(c *gin.Context) {
	pid, _ := strconv.Atoi(c.Query("projectId"))
	list, err := perfService.GetMetrics(uint(pid))
	if err != nil {
		response.FailWithMessage("获取失败", c)
		return
	}
	response.OkWithData(list, c)
}

func (a *PerfApi) GetTemplates(c *gin.Context) {
	pid, _ := strconv.Atoi(c.Query("projectId"))
	list, err := perfService.GetTemplates(uint(pid))
	if err != nil {
		response.FailWithMessage("获取失败", c)
		return
	}
	response.OkWithData(list, c)
}

func (a *PerfApi) GetTemplateDetail(c *gin.Context) {
	id, _ := strconv.Atoi(c.Query("id"))
	detail, err := perfService.GetTemplateDetail(uint(id))
	if err != nil {
		response.FailWithMessage("获取失败", c)
		return
	}
	response.OkWithData(detail, c)
}

func (a *PerfApi) CreateTemplateItem(c *gin.Context) {
	var item perf.TemplateItem
	if err := c.ShouldBindJSON(&item); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	if err := perfService.CreateTemplateItem(&item); err != nil {
		response.FailWithMessage("创建失败", c)
		return
	}
	response.OkWithData(item, c)
}

func (a *PerfApi) UpdateTemplateItem(c *gin.Context) {
	var item perf.TemplateItem
	if err := c.ShouldBindJSON(&item); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	if err := perfService.UpdateTemplateItem(&item); err != nil {
		response.FailWithMessage("更新失败", c)
		return
	}
	response.OkWithData(item, c)
}

func (a *PerfApi) DeleteTemplateItem(c *gin.Context) {
	id, _ := strconv.Atoi(c.Query("id"))
	if err := perfService.DeleteTemplateItem(uint(id)); err != nil {
		response.FailWithMessage("删除失败", c)
		return
	}
	response.OkWithMessage("删除成功", c)
}

func (a *PerfApi) GetPeriods(c *gin.Context) {
	pid, _ := strconv.Atoi(c.Query("projectId"))
	list, err := perfService.GetPeriods(uint(pid), c.Query("yearMonth"))
	if err != nil {
		response.FailWithMessage("获取失败", c)
		return
	}
	response.OkWithData(list, c)
}

func (a *PerfApi) CreatePeriod(c *gin.Context) {
	var p perf.Period
	if err := c.ShouldBindJSON(&p); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	if err := perfService.CreatePeriod(&p); err != nil {
		response.FailWithMessage("创建失败", c)
		return
	}
	response.OkWithData(p, c)
}

func (a *PerfApi) UpdatePeriod(c *gin.Context) {
	var p perf.Period
	if err := c.ShouldBindJSON(&p); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	if err := perfService.UpdatePeriod(&p); err != nil {
		response.FailWithMessage("更新失败", c)
		return
	}
	response.OkWithData(p, c)
}
