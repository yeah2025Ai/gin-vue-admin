package perf

import (
	"time"

	"github.com/flipped-aurora/gin-vue-admin/server/global"
)

// 绩效考核模块数据模型（perf_ 前缀）
// 口径（2026-12-02 用户确认）：
//   - 评分步进统一 0.5；多人评分未交不计入平均；评分强制，全交齐才能关周期
//   - 匿名项痕迹仅超级管理员与 Z1（人事管理员）可见，靠服务层控制，不靠本表结构
//   - 数据项由 Z1 录入实际值，按档位自动算分，备注记录依据

// Project 项目（华兴矿业 / GLC 矿 / CCB 搅拌站）
type Project struct {
	global.GVA_MODEL
	Name   string `json:"name" gorm:"comment:项目名称;size:64"`
	Code   string `json:"code" gorm:"comment:项目编码;size:32;uniqueIndex"`
	Sort   int    `json:"sort" gorm:"comment:排序"`
	Status int    `json:"status" gorm:"comment:状态 1启用 0停用;default:1"`
}

func (Project) TableName() string { return "perf_projects" }
// Metric 项目级共享数据指标（如华兴的销售目标、GLC 的库存目标、CCB 的站产销方量）
// 同一项目全员共享同一个分数：档位每月由 Z1 商定后在周期内可调，模板里存的是默认档位
type Metric struct {
	global.GVA_MODEL
	ProjectID    uint   `json:"projectId" gorm:"comment:项目ID;index"`
	Name         string `json:"name" gorm:"comment:指标名称;size:64"`
	Unit         string `json:"unit" gorm:"comment:单位（吨/方）;size:16"`
	DefaultTiers string `json:"defaultTiers" gorm:"comment:默认档位JSON;type:text"`
	SubMetricID  uint   `json:"subMetricId" gorm:"comment:配套子指标ID（如GLC库存目标需同时看5/15标号石子库存，档位subMin为子指标下限）"`
	Sort         int    `json:"sort" gorm:"comment:排序"`
}

func (Metric) TableName() string { return "perf_metrics" }

// PeriodData 某考核期某共享指标的当月数据（Z1 录入）
// Tiers 为当月实际执行的档位（从模板默认值带出，Z1 可改）；Score 按当月档位自动算出，同步给全项目所有被评人
type PeriodData struct {
	global.GVA_MODEL
	PeriodID    uint    `json:"periodId" gorm:"comment:考核期ID;index"`
	MetricID    uint    `json:"metricId" gorm:"comment:共享指标ID;index"`
	Tiers       string  `json:"tiers" gorm:"comment:当月档位JSON;type:text"`
	ActualValue float64 `json:"actualValue" gorm:"comment:当月实际值;type:decimal(14,2)"`
	Score       float64 `json:"score" gorm:"comment:自动算出的共享分;type:decimal(5,1)"`
	Remark      string  `json:"remark" gorm:"comment:算分依据备注;size:255"`
	EnteredBy   uint    `json:"enteredBy" gorm:"comment:录入人（Z1）用户ID"`
}

func (PeriodData) TableName() string { return "perf_period_data" }


// Period 考核周期（项目 × 月份）
// Status: 0草稿 1评分中 2已截止 3校准中 4已公布 5已关闭
type Period struct {
	global.GVA_MODEL
	ProjectID    uint       `json:"projectId" gorm:"comment:项目ID;index"`
	YearMonth    string     `json:"yearMonth" gorm:"comment:考核月份 如2026-11;size:7;index"`
	Name         string     `json:"name" gorm:"comment:周期名称;size:64"`
	Status       int        `json:"status" gorm:"comment:状态;default:0"`
	SelfDeadline *time.Time `json:"selfDeadline" gorm:"comment:自评截止时间"`
	PublishedAt  *time.Time `json:"publishedAt" gorm:"comment:公布时间"`
}

func (Period) TableName() string { return "perf_periods" }

// PeriodParticipant 周期参评名单（Z1 勾选当月参评账号并绑定岗位模板，展开任务的数据来源）
type PeriodParticipant struct {
	global.GVA_MODEL
	PeriodID   uint `json:"periodId" gorm:"comment:考核期ID;index;uniqueIndex:idx_perf_participant"`
	ProjectID  uint `json:"projectId" gorm:"comment:项目ID;index"`
	UserID     uint `json:"userId" gorm:"comment:被评人用户ID;uniqueIndex:idx_perf_participant"`
	TemplateID uint `json:"templateId" gorm:"comment:岗位模板ID"`
}

func (PeriodParticipant) TableName() string { return "perf_period_participants" }

// Template 岗位模板（项目 × 岗位）
type Template struct {
	global.GVA_MODEL
	ProjectID    uint   `json:"projectId" gorm:"comment:项目ID;index"`
	PositionName string `json:"positionName" gorm:"comment:岗位名称;size:64"`
	Sort         int    `json:"sort" gorm:"comment:排序"`
	Status       int    `json:"status" gorm:"comment:状态 1启用 0停用;default:1"`
}

func (Template) TableName() string { return "perf_templates" }

// ScoreMode 评分模式
const (
	ModeDataTier = "data_tier" // 数据档位：Z1录入实际值，按档位表自动算分
	ModeSingle   = "single"    // 单人评分
	ModeMultiAvg = "multi_avg" // 多人评分取平均（未交不计入）
	ModeSelf     = "self"      // 员工自评
	ModeHQ       = "hq"        // 总部核评
)

// TemplateItem 模板指标项（二级指标）
// TierConfig 仅 data_tier 用，JSON 数组：[{"min":60000,"max":65000,"score":5}, ...]，min/max 为实际量区间（含下限不含上限的约定在服务层统一），最后一档 max 可为 null 表示无上限
type TemplateItem struct {
	global.GVA_MODEL
	TemplateID       uint    `json:"templateId" gorm:"comment:模板ID;index"`
	Module           string  `json:"module" gorm:"comment:一级指标;size:64"`
	Name             string  `json:"name" gorm:"comment:二级考核指标;size:128"`
	MaxScore         float64 `json:"maxScore" gorm:"comment:分值上限;type:decimal(5,1)"`
	Standard         string  `json:"standard" gorm:"comment:评分标准;type:text"`
	MetricID         uint    `json:"metricId" gorm:"comment:共享数据指标ID（仅data_tier项）"`
	ScoreMode        string  `json:"scoreMode" gorm:"comment:评分模式;size:16"`
	Anonymous        bool    `json:"anonymous" gorm:"comment:是否匿名评分"`
	EvidenceRequired bool    `json:"evidenceRequired" gorm:"comment:扣分是否必须写事实凭据"`
	TierConfig       string  `json:"tierConfig" gorm:"comment:档位配置JSON;type:text"`
	MaxEvaluators    int     `json:"maxEvaluators" gorm:"comment:评分人数上限 0不限（如互评最多11人）"`
	Sort             int     `json:"sort" gorm:"comment:排序"`
}

func (TemplateItem) TableName() string { return "perf_template_items" }

// EvaluatorType 评分人规则类型
const (
	EvalUsers        = "users"         // 指定用户（可多个，如孙总+韩总双评）
	EvalRole         = "role"          // 指定角色（如总部核评岗）
	EvalProjectAll   = "project_all"   // 本项目全员（同事互评）
	EvalCrossUsers   = "cross_users"   // 跨项目指定用户
	EvalSelf         = "self"          // 被评人本人（自评）
	EvalDataZ1       = "data_z1"       // 数据项：Z1 人事管理员录入实际值算分
	EvalSuperiorRole = "superior_role" // 直属上级（按组织关系，展开时解析到具体人）
)

// TemplateEvaluator 指标项的评分人规则（周期发布时按此展开为 Assignment）
// RefIDs 为 JSON 数组：用户ID或角色ID，按 Type 解释；project_all / self / data_z1 可为空
type TemplateEvaluator struct {
	global.GVA_MODEL
	ItemID uint   `json:"itemId" gorm:"comment:指标项ID;index"`
	Type   string `json:"type" gorm:"comment:评分人规则类型;size:16"`
	RefIDs string `json:"refIds" gorm:"comment:引用ID的JSON数组;type:text"`
	Note   string `json:"note" gorm:"comment:备注（如原表评分人说明）;size:255"`
}

func (TemplateEvaluator) TableName() string { return "perf_template_evaluators" }

// Evaluation 被评实例（考核期 × 被评人 × 模板）
type Evaluation struct {
	global.GVA_MODEL
	PeriodID      uint    `json:"periodId" gorm:"comment:考核期ID;index"`
	TemplateID    uint    `json:"templateId" gorm:"comment:岗位模板ID"`
	UserID        uint    `json:"userId" gorm:"comment:被评人用户ID;index"`
	TotalScore    float64 `json:"totalScore" gorm:"comment:总分;type:decimal(5,1)"`
	Grade         string  `json:"grade" gorm:"comment:考核等级;size:16"`
	Coefficient   float64 `json:"coefficient" gorm:"comment:绩效系数;type:decimal(3,1)"`
	RedlineFlag   bool    `json:"redlineFlag" gorm:"comment:是否触发红线"`
	RedlineReason string  `json:"redlineReason" gorm:"comment:红线认定理由;size:255"`
	BonusNext     float64 `json:"bonusNext" gorm:"comment:下月基础加分（如GLC优秀+5）;type:decimal(4,1)"`
}

func (Evaluation) TableName() string { return "perf_evaluations" }

// Assignment 评分任务（谁评谁的哪一项）
// 这张表只管「谁还没交」，与评分内容分离，支撑强制交齐与追交名单
// Status: 0待评 1已提交
type Assignment struct {
	global.GVA_MODEL
	PeriodID     uint       `json:"periodId" gorm:"comment:考核期ID;index"`
	EvaluationID uint       `json:"evaluationId" gorm:"comment:被评实例ID;index"`
	ItemID       uint       `json:"itemId" gorm:"comment:指标项ID;index"`
	EvaluatorID  uint       `json:"evaluatorId" gorm:"comment:评分人用户ID;index"`
	Status       int        `json:"status" gorm:"comment:状态 0待评 1已提交;default:0"`
	SubmittedAt  *time.Time `json:"submittedAt" gorm:"comment:提交时间"`
}

func (Assignment) TableName() string { return "perf_assignments" }

// Score 评分记录（与任务一对一）
// EvaluatorID 冗余保存仅供审计：匿名项的结果查询接口禁止返回此字段，仅超级管理员与 Z1 角色可查
// ActualValue 仅数据项用：Z1 录入的实际量（如月销量），Comment 记录算分依据
type Score struct {
	global.GVA_MODEL
	AssignmentID uint    `json:"assignmentId" gorm:"comment:评分任务ID;uniqueIndex"`
	EvaluatorID  uint    `json:"evaluatorId" gorm:"comment:评分人用户ID（审计用）"`
	Score        float64 `json:"score" gorm:"comment:得分;type:decimal(5,1)"`
	ActualValue  float64 `json:"actualValue" gorm:"comment:数据项实际值;type:decimal(14,2)"`
	Comment      string  `json:"comment" gorm:"comment:事实凭据/备注;type:text"`
}

func (Score) TableName() string { return "perf_scores" }

// Appeal 申诉
// Status: 0待处理 1已处理（维持） 2已处理（修正）
type Appeal struct {
	global.GVA_MODEL
	EvaluationID uint   `json:"evaluationId" gorm:"comment:被评实例ID;index"`
	UserID       uint   `json:"userId" gorm:"comment:申诉人用户ID"`
	Reason       string `json:"reason" gorm:"comment:申诉理由;type:text"`
	Status       int    `json:"status" gorm:"comment:状态;default:0"`
	HandlerID    uint   `json:"handlerId" gorm:"comment:处理人用户ID"`
	Result       string `json:"result" gorm:"comment:处理结果;type:text"`
}

func (Appeal) TableName() string { return "perf_appeals" }

// ScoreAdjustment 人事管理员（Z1）对某被评人某项最终分的手工调整：覆盖自动汇总分，明细/导出/总分均以调整后为准
type ScoreAdjustment struct {
	global.GVA_MODEL
	EvaluationID uint    `json:"evaluationId" gorm:"comment:被评实例ID;uniqueIndex:idx_perf_adj"`
	ItemID       uint    `json:"itemId" gorm:"comment:指标项ID;uniqueIndex:idx_perf_adj"`
	Score        float64 `json:"score" gorm:"comment:调整后得分;type:decimal(5,1)"`
	Reason       string  `json:"reason" gorm:"comment:调整原因;size:255"`
	UpdatedBy    uint    `json:"updatedBy" gorm:"comment:调整人用户ID"`
}

func (ScoreAdjustment) TableName() string { return "perf_score_adjustments" }

// TemplateReminder 人事管理员对某岗位模板的一次「提醒查看评分标准」记录：
// 该岗位人员在仪表盘「岗位评分标准」区会看到更新提醒标记
type TemplateReminder struct {
	global.GVA_MODEL
	TemplateID uint `json:"templateId" gorm:"comment:岗位模板ID;index"`
	CreatedBy  uint `json:"createdBy" gorm:"comment:提醒人用户ID"`
}

func (TemplateReminder) TableName() string { return "perf_template_reminders" }
