package perf

import (
	"strconv"

	"github.com/flipped-aurora/gin-vue-admin/server/global"
	"github.com/flipped-aurora/gin-vue-admin/server/model/common/response"
	"github.com/flipped-aurora/gin-vue-admin/server/model/perf"
	"github.com/flipped-aurora/gin-vue-admin/server/utils"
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

func (a *PerfApi) GetStandards(c *gin.Context) {
	list, err := perfService.GetStandards(utils.GetUserID(c))
	if err != nil {
		response.FailWithMessage("获取失败", c)
		return
	}
	response.OkWithData(list, c)
}

type templateReminderReq struct {
	TemplateID uint `json:"templateId"`
}

func (a *PerfApi) CreateTemplateReminder(c *gin.Context) {
	var req templateReminderReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	if err := perfService.CreateTemplateReminder(utils.GetUserID(c), req.TemplateID); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithMessage("已提醒：该岗位人员将在仪表盘「岗位评分标准」看到更新提示", c)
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

func (a *PerfApi) GetUsers(c *gin.Context) {
	list, err := perfService.GetUsers()
	if err != nil {
		response.FailWithMessage("获取失败", c)
		return
	}
	type userOpt struct {
		ID       uint   `json:"ID"`
		Username string `json:"username"`
		NickName string `json:"nickName"`
	}
	out := make([]userOpt, 0, len(list))
	for _, u := range list {
		out = append(out, userOpt{ID: u.ID, Username: u.Username, NickName: u.NickName})
	}
	response.OkWithData(out, c)
}

func (a *PerfApi) GetParticipants(c *gin.Context) {
	pid, _ := strconv.Atoi(c.Query("periodId"))
	list, err := perfService.GetParticipants(uint(pid))
	if err != nil {
		response.FailWithMessage("获取失败", c)
		return
	}
	response.OkWithData(list, c)
}

type setParticipantsReq struct {
	PeriodID     uint                    `json:"periodId"`
	Participants []perf.PeriodParticipant `json:"participants"`
}

func (a *PerfApi) SetParticipants(c *gin.Context) {
	var req setParticipantsReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	if err := perfService.SetParticipants(req.PeriodID, req.Participants); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithMessage("保存成功", c)
}

type periodIDReq struct {
	PeriodID uint `json:"periodId"`
}

func (a *PerfApi) ExpandPeriod(c *gin.Context) {
	var req periodIDReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	stats, err := perfService.ExpandPeriod(req.PeriodID)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithData(stats, c)
}

func (a *PerfApi) GetMyAssignments(c *gin.Context) {
	list, err := perfService.GetMyAssignments(utils.GetUserID(c))
	if err != nil {
		response.FailWithMessage("获取失败", c)
		return
	}
	response.OkWithData(list, c)
}

type submitScoreReq struct {
	AssignmentID uint    `json:"assignmentId"`
	Score        float64 `json:"score"`
	Comment      string  `json:"comment"`
}

func (a *PerfApi) SubmitScore(c *gin.Context) {
	var req submitScoreReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	if err := perfService.SubmitScore(utils.GetUserID(c), req.AssignmentID, req.Score, req.Comment); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithMessage("提交成功", c)
}

func (a *PerfApi) GetPeriodData(c *gin.Context) {
	pid, _ := strconv.Atoi(c.Query("periodId"))
	list, err := perfService.GetPeriodData(uint(pid))
	if err != nil {
		response.FailWithMessage("获取失败", c)
		return
	}
	response.OkWithData(list, c)
}

type savePeriodDataReq struct {
	PeriodID    uint    `json:"periodId"`
	MetricID    uint    `json:"metricId"`
	ActualValue float64 `json:"actualValue"`
	Tiers       string  `json:"tiers"`
	Remark      string  `json:"remark"`
}

func (a *PerfApi) SavePeriodData(c *gin.Context) {
	var req savePeriodDataReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	d, err := perfService.SavePeriodData(utils.GetUserID(c), req.PeriodID, req.MetricID, req.ActualValue, req.Tiers, req.Remark)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithData(d, c)
}

func (a *PerfApi) ClosePeriod(c *gin.Context) {
	var req periodIDReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	pending, err := perfService.ClosePeriod(req.PeriodID)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	if len(pending) > 0 {
		response.FailWithDetailed(pending, "尚有未提交的评分任务，不能关周期", c)
		return
	}
	response.OkWithMessage("已关周期并完成汇总", c)
}

func (a *PerfApi) GetEvaluations(c *gin.Context) {
	pid, _ := strconv.Atoi(c.Query("periodId"))
	list, err := perfService.GetEvaluations(uint(pid))
	if err != nil {
		response.FailWithMessage("获取失败", c)
		return
	}
	response.OkWithData(list, c)
}

type updateEvaluatorReq struct {
	ID     uint    `json:"id"`
	RefIDs *string `json:"refIds"`
	Note   *string `json:"note"`
}

func (a *PerfApi) UpdateEvaluator(c *gin.Context) {
	var req updateEvaluatorReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	if req.RefIDs != nil {
		if err := perfService.UpdateEvaluatorRefIDs(req.ID, *req.RefIDs); err != nil {
			response.FailWithMessage("绑定失败", c)
			return
		}
	}
	if req.Note != nil {
		if err := perfService.UpdateEvaluatorNote(req.ID, *req.Note); err != nil {
			response.FailWithMessage("保存失败", c)
			return
		}
	}
	response.OkWithMessage("绑定成功", c)
}

func (a *PerfApi) AutoBindEvaluators(c *gin.Context) {
	stats, err := perfService.AutoBindEvaluators()
	if err != nil {
		response.FailWithMessage("自动绑定失败", c)
		return
	}
	response.OkWithData(stats, c)
}

func (a *PerfApi) PublishPeriod(c *gin.Context) {
	var req periodIDReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	if err := perfService.PublishPeriod(req.PeriodID); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithMessage("已公布", c)
}

func (a *PerfApi) GetMyResults(c *gin.Context) {
	list, err := perfService.GetMyResults(utils.GetUserID(c))
	if err != nil {
		response.FailWithMessage("获取失败", c)
		return
	}
	response.OkWithData(list, c)
}

func (a *PerfApi) GetEvaluationDetail(c *gin.Context) {
	id, _ := strconv.Atoi(c.Query("id"))
	detail, err := perfService.GetEvaluationDetail(uint(id), utils.GetUserID(c))
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithData(detail, c)
}

type adjustScoreReq struct {
	EvaluationID uint    `json:"evaluationId"`
	ItemID       uint    `json:"itemId"`
	Score        float64 `json:"score"`
	Reason       string  `json:"reason"`
}

func (a *PerfApi) AdjustScore(c *gin.Context) {
	var req adjustScoreReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	if err := perfService.AdjustScore(utils.GetUserID(c), req.EvaluationID, req.ItemID, req.Score, req.Reason); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithMessage("已保存", c)
}

func (a *PerfApi) FillTestData(c *gin.Context) {
	var req periodIDReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	stats, err := perfService.FillTestData(utils.GetUserID(c), req.PeriodID)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithData(stats, c)
}

func (a *PerfApi) ClearTestData(c *gin.Context) {
	var req periodIDReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	stats, err := perfService.ClearTestData(utils.GetUserID(c), req.PeriodID)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithData(stats, c)
}

type createAppealReq struct {
	EvaluationID uint   `json:"evaluationId"`
	Reason       string `json:"reason"`
}

func (a *PerfApi) CreateAppeal(c *gin.Context) {
	var req createAppealReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	if err := perfService.CreateAppeal(utils.GetUserID(c), req.EvaluationID, req.Reason); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithMessage("申诉已提交", c)
}

func (a *PerfApi) GetAppeals(c *gin.Context) {
	list, err := perfService.GetAppeals()
	if err != nil {
		response.FailWithMessage("获取失败", c)
		return
	}
	response.OkWithData(list, c)
}

type handleAppealReq struct {
	ID     uint   `json:"id"`
	Status int    `json:"status"`
	Result string `json:"result"`
}

func (a *PerfApi) HandleAppeal(c *gin.Context) {
	var req handleAppealReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	if err := perfService.HandleAppeal(utils.GetUserID(c), req.ID, req.Status, req.Result); err != nil {
		response.FailWithMessage("处理失败", c)
		return
	}
	response.OkWithMessage("已处理", c)
}

func (a *PerfApi) ExportPersonal(c *gin.Context) {
	id, _ := strconv.Atoi(c.Query("evaluationId"))
	f, _, err := perfService.ExportPersonal(uint(id), utils.GetUserID(c))
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	c.Header("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	c.Header("Content-Disposition", "attachment; filename=personal.xlsx")
	_ = f.Write(c.Writer)
}

func (a *PerfApi) ExportUsers(c *gin.Context) {
	f, _, err := perfService.ExportUsers(utils.GetUserID(c))
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	c.Header("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	c.Header("Content-Disposition", "attachment; filename=users.xlsx")
	_ = f.Write(c.Writer)
}

func (a *PerfApi) ExportSummary(c *gin.Context) {
	pid, _ := strconv.Atoi(c.Query("periodId"))
	f, _, err := perfService.ExportSummary(uint(pid))
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	c.Header("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	c.Header("Content-Disposition", "attachment; filename=summary.xlsx")
	_ = f.Write(c.Writer)
}

type copyPeriodReq struct {
	SourceID uint   `json:"sourceId"`
	Month    string `json:"month"`
	Name     string `json:"name"`
}

func (a *PerfApi) CopyPeriod(c *gin.Context) {
	var req copyPeriodReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	np, err := perfService.CopyPeriod(req.SourceID, req.Month, req.Name)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithData(np, c)
}

func (a *PerfApi) DeletePeriod(c *gin.Context) {
	id, _ := strconv.Atoi(c.Query("id"))
	if err := perfService.DeletePeriod(uint(id)); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithMessage("已删除", c)
}
