package perf

import (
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

func (s *PerfService) CreateTemplateItem(item *perf.TemplateItem) error {
	return global.GVA_DB.Create(item).Error
}

func (s *PerfService) UpdateTemplateItem(item *perf.TemplateItem) error {
	return global.GVA_DB.Save(item).Error
}

func (s *PerfService) DeleteTemplateItem(id uint) error {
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
