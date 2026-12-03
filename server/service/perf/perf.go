package perf

import (
	"errors"
	"time"

	"github.com/flipped-aurora/gin-vue-admin/server/global"
	"github.com/flipped-aurora/gin-vue-admin/server/model/perf"
)

type PerfService struct{}

func (s *PerfService) GetProjects() (list []perf.Project, err error) {
	err = global.GVA_DB.Order("sort").Find(&list).Error
	return
}

func (s *PerfService) CreateProject(p *perf.Project) error {
	return global.GVA_DB.Create(p).Error
}

func (s *PerfService) UpdateProject(p *perf.Project) error {
	return global.GVA_DB.Save(p).Error
}

func (s *PerfService) GetMetrics(projectID uint) (list []perf.Metric, err error) {
	err = global.GVA_DB.Where("project_id = ?", projectID).Order("sort").Find(&list).Error
	return
}

func (s *PerfService) GetTemplates(projectID uint) (list []perf.Template, err error) {
	db := global.GVA_DB.Order("sort")
	if projectID > 0 {
		db = db.Where("project_id = ?", projectID)
	}
	err = db.Find(&list).Error
	return
}

// TemplateDetail 模板详情：指标项 + 每项的评分人规则
type TemplateDetail struct {
	perf.Template
	Items []TemplateItemDetail `json:"items"`
}

type TemplateItemDetail struct {
	perf.TemplateItem
	Evaluators []perf.TemplateEvaluator `json:"evaluators"`
}

func (s *PerfService) GetTemplateDetail(id uint) (detail TemplateDetail, err error) {
	var tpl perf.Template
	if err = global.GVA_DB.First(&tpl, id).Error; err != nil {
		return
	}
	detail.Template = tpl
	var items []perf.TemplateItem
	if err = global.GVA_DB.Where("template_id = ?", id).Order("sort").Find(&items).Error; err != nil {
		return
	}
	for _, it := range items {
		var evs []perf.TemplateEvaluator
		global.GVA_DB.Where("item_id = ?", it.ID).Find(&evs)
		detail.Items = append(detail.Items, TemplateItemDetail{TemplateItem: it, Evaluators: evs})
	}
	return
}

// itemInScoringPeriod 该题目是否正被某个「评分中」周期的任务使用
func itemInScoringPeriod(itemID uint) (bool, error) {
	var cnt int64
	err := global.GVA_DB.Model(&perf.Assignment{}).
		Joins("JOIN perf_periods ON perf_periods.id = perf_assignments.period_id AND perf_periods.deleted_at IS NULL").
		Where("perf_assignments.item_id = ? AND perf_periods.status = 1", itemID).
		Count(&cnt).Error
	return cnt > 0, err
}

func (s *PerfService) CreateTemplateItem(item *perf.TemplateItem) error {
	if err := global.GVA_DB.Create(item).Error; err != nil {
		return err
	}
	// 按评分方式补一条默认评分人规则，方便在明细里继续绑定（数据档位项不需要）
	var evType string
	switch item.ScoreMode {
	case perf.ModeSelf:
		evType = perf.EvalSelf
	case perf.ModeDataTier:
		evType = ""
	default:
		evType = perf.EvalUsers
	}
	if evType != "" {
		_ = global.GVA_DB.Create(&perf.TemplateEvaluator{ItemID: item.ID, Type: evType}).Error
	}
	return nil
}

func (s *PerfService) UpdateTemplateItem(item *perf.TemplateItem) error {
	used, err := itemInScoringPeriod(item.ID)
	if err != nil {
		return err
	}
	if used {
		return errors.New("该题目正在评分中的周期里使用，改动会影响正在进行的评分；请等本期停止打分后再改")
	}
	return global.GVA_DB.Save(item).Error
}

func (s *PerfService) DeleteTemplateItem(id uint) error {
	var cnt int64
	if err := global.GVA_DB.Model(&perf.Assignment{}).Where("item_id = ?", id).Count(&cnt).Error; err != nil {
		return err
	}
	if cnt > 0 {
		return errors.New("该题目已被考核周期使用过，不能删除（会影响历史成绩与导出）；如确实不再使用，请在确认没有进行中的周期后改名停用，或新建模板")
	}
	if err := global.GVA_DB.Where("item_id = ?", id).Delete(&perf.TemplateEvaluator{}).Error; err != nil {
		return err
	}
	return global.GVA_DB.Delete(&perf.TemplateItem{}, id).Error
}

func (s *PerfService) GetPeriods(projectID uint, yearMonth string) (list []perf.Period, err error) {
	db := global.GVA_DB.Order("year_month desc")
	if projectID > 0 {
		db = db.Where("project_id = ?", projectID)
	}
	if yearMonth != "" {
		db = db.Where("year_month = ?", yearMonth)
	}
	err = db.Find(&list).Error
	return
}

func (s *PerfService) CreatePeriod(p *perf.Period) error {
	return global.GVA_DB.Create(p).Error
}

func (s *PerfService) UpdatePeriod(p *perf.Period) error {
	return global.GVA_DB.Save(p).Error
}

// ---------- 岗位评分标准预览与提醒 ----------

type StandardItem struct {
	Module           string  `json:"module"`
	Name             string  `json:"name"`
	MaxScore         float64 `json:"maxScore"`
	Standard         string  `json:"standard"`
	ScoreMode        string  `json:"scoreMode"`
	Anonymous        bool    `json:"anonymous"`
	EvidenceRequired bool    `json:"evidenceRequired"`
}

type StandardTemplate struct {
	TemplateID   uint           `json:"templateId"`
	ProjectID    uint           `json:"projectId"`
	ProjectName  string         `json:"projectName"`
	PositionName string         `json:"positionName"`
	TotalScore   float64        `json:"totalScore"`
	IsMine       bool           `json:"isMine"`
	RemindedAt   *time.Time     `json:"remindedAt"`
	Items        []StandardItem `json:"items"`
}

// CreateTemplateReminder 人事管理员提醒某岗位人员查看最新评分标准（仪表盘岗位评分标准区会显示提醒标记）
func (s *PerfService) CreateTemplateReminder(operatorID, templateID uint) error {
	if !IsPrivilegedViewer(operatorID) {
		return errors.New("无权限：仅人事管理员可发送提醒")
	}
	var tpl perf.Template
	if err := global.GVA_DB.First(&tpl, templateID).Error; err != nil {
		return errors.New("模板不存在")
	}
	return global.GVA_DB.Create(&perf.TemplateReminder{TemplateID: templateID, CreatedBy: operatorID}).Error
}

// GetStandards 本人岗位评分标准：只返回当前用户在各项目最近一期参评的岗位模板（与其他岗位无关的不下发），含最近提醒时间
func (s *PerfService) GetStandards(userID uint) ([]StandardTemplate, error) {
	type partRow struct {
		TemplateID uint
		ProjectID  uint
		YearMonth  string
	}
	var parts []partRow
	global.GVA_DB.Table("perf_period_participants").
		Select("perf_period_participants.template_id, perf_periods.project_id, perf_periods.year_month").
		Joins("JOIN perf_periods ON perf_periods.id = perf_period_participants.period_id AND perf_periods.deleted_at IS NULL").
		Where("perf_period_participants.user_id = ? AND perf_period_participants.deleted_at IS NULL", userID).
		Scan(&parts)
	maxMonth := map[uint]string{}
	for _, p := range parts {
		if p.YearMonth > maxMonth[p.ProjectID] {
			maxMonth[p.ProjectID] = p.YearMonth
		}
	}
	mine := map[uint]bool{}
	for _, p := range parts {
		if p.YearMonth == maxMonth[p.ProjectID] {
			mine[p.TemplateID] = true
		}
	}
	type remRow struct {
		TemplateID uint
		CreatedAt  time.Time
	}
	var rems []remRow
	global.GVA_DB.Table("perf_template_reminders").
		Select("template_id, MAX(created_at) AS created_at").
		Where("deleted_at IS NULL").
		Group("template_id").Scan(&rems)
	reminded := map[uint]time.Time{}
	for _, r := range rems {
		reminded[r.TemplateID] = r.CreatedAt
	}
	var projects []perf.Project
	if err := global.GVA_DB.Order("sort").Find(&projects).Error; err != nil {
		return nil, err
	}
	out := []StandardTemplate{}
	for _, pr := range projects {
		var templates []perf.Template
		global.GVA_DB.Where("project_id = ?", pr.ID).Order("sort").Find(&templates)
		for _, t := range templates {
			if !mine[t.ID] {
				continue // 只显示本人岗位的评分标准
			}
			var items []perf.TemplateItem
			global.GVA_DB.Where("template_id = ?", t.ID).Order("sort").Find(&items)
			st := StandardTemplate{TemplateID: t.ID, ProjectID: pr.ID, ProjectName: pr.Name, PositionName: t.PositionName, IsMine: mine[t.ID], Items: []StandardItem{}}
			if at, ok := reminded[t.ID]; ok {
				tt := at
				st.RemindedAt = &tt
			}
			for _, it := range items {
				st.TotalScore += it.MaxScore
				st.Items = append(st.Items, StandardItem{Module: it.Module, Name: it.Name, MaxScore: it.MaxScore, Standard: it.Standard, ScoreMode: it.ScoreMode, Anonymous: it.Anonymous, EvidenceRequired: it.EvidenceRequired})
			}
			out = append(out, st)
		}
	}
	return out, nil
}
