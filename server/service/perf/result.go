package perf

import (
	"errors"
	"fmt"
	"math"
	"sort"
	"time"

	"github.com/flipped-aurora/gin-vue-admin/server/global"
	"github.com/flipped-aurora/gin-vue-admin/server/model/perf"
	"github.com/flipped-aurora/gin-vue-admin/server/model/system"
	"github.com/xuri/excelize/v2"
)

// IsPrivilegedViewer 判断查看者是否为人事管理员 Z1(1001)：本部署 888 是普通用户，只有 1001 可看结果与匿名评分痕迹（admin 账号自动挂 1001）
func IsPrivilegedViewer(userID uint) bool {
	var u system.SysUser
	if err := global.GVA_DB.Select("authority_id").First(&u, userID).Error; err != nil {
		return false
	}
	if u.AuthorityId == perfZ1AuthorityIDConst {
		return true
	}
	var cnt int64
	global.GVA_DB.Table("sys_user_authority").Where("sys_user_id = ? AND sys_authority_authority_id = ?", userID, perfZ1AuthorityIDConst).Count(&cnt)
	return cnt > 0
}

const perfZ1AuthorityIDConst = 1001

// ---------- 结果明细 ----------

type ItemResult struct {
	ItemID       uint     `json:"itemId"`
	Module       string   `json:"module"`
	Name         string   `json:"name"`
	MaxScore     float64  `json:"maxScore"`
	ScoreMode    string   `json:"scoreMode"`
	Anonymous    bool     `json:"anonymous"`
	FinalScore   *float64 `json:"finalScore"`
	Adjusted     bool     `json:"adjusted"`
	AdjustReason string   `json:"adjustReason"`
	Hidden       bool     `json:"hidden"`
	Comments     []string `json:"comments"`
	EvaluatorCnt int      `json:"evaluatorCnt"`
}

type EvaluationDetail struct {
	Evaluation    EvaluationView `json:"evaluation"`
	Items         []ItemResult   `json:"items"`
	PeriodName    string         `json:"periodName"`
	ProjectName   string         `json:"projectName"`
	YearMonth     string         `json:"yearMonth"`
}

func (s *PerfService) GetEvaluationDetail(evaluationID, viewerID uint) (EvaluationDetail, error) {
	var out EvaluationDetail
	var eval perf.Evaluation
	if err := global.GVA_DB.First(&eval, evaluationID).Error; err != nil {
		return out, err
	}
	// 口径（2026-12-02 用户确认）：员工看不到任何分数，结果明细仅超级管理员与 Z1 可查，公布走线下打印
	if !IsPrivilegedViewer(viewerID) {
		return out, errors.New("无权查看考核结果")
	}
	privileged := true
	names := userNameMap()
	var tpl perf.Template
	global.GVA_DB.First(&tpl, eval.TemplateID)
	out.Evaluation = EvaluationView{Evaluation: eval, EvaluateeName: names[eval.UserID], TemplateName: tpl.PositionName}
	var period perf.Period
	if global.GVA_DB.First(&period, eval.PeriodID).Error == nil {
		out.PeriodName, out.YearMonth = period.Name, period.YearMonth
		var proj perf.Project
		if global.GVA_DB.First(&proj, period.ProjectID).Error == nil {
			out.ProjectName = proj.Name
		}
	}
	adjMap := map[uint]perf.ScoreAdjustment{}
	var adjs []perf.ScoreAdjustment
	global.GVA_DB.Where("evaluation_id = ?", eval.ID).Find(&adjs)
	for _, a := range adjs {
		adjMap[a.ItemID] = a
	}
	var items []perf.TemplateItem
	global.GVA_DB.Where("template_id = ?", eval.TemplateID).Order("sort").Find(&items)
	for _, item := range items {
		ir := ItemResult{ItemID: item.ID, Module: item.Module, Name: item.Name, MaxScore: item.MaxScore, ScoreMode: item.ScoreMode, Anonymous: item.Anonymous}
		if item.ScoreMode == perf.ModeDataTier {
			var d perf.PeriodData
			if global.GVA_DB.Where("period_id = ? AND metric_id = ?", eval.PeriodID, item.MetricID).First(&d).Error == nil {
				sc := d.Score
				ir.FinalScore = &sc
				if d.Remark != "" {
					ir.Comments = []string{d.Remark}
				}
			}
			if a, ok := adjMap[item.ID]; ok {
				sc := a.Score
				ir.FinalScore = &sc
				ir.Adjusted = true
				ir.AdjustReason = a.Reason
			}
			out.Items = append(out.Items, ir)
			continue
		}
		type scoreRow struct {
			Score   float64
			Comment string
		}
		var rows []scoreRow
		global.GVA_DB.Table("perf_scores").Select("perf_scores.score, perf_scores.comment").
			Joins("JOIN perf_assignments ON perf_assignments.id = perf_scores.assignment_id").
			Where("perf_assignments.evaluation_id = ? AND perf_assignments.item_id = ?", eval.ID, item.ID).Find(&rows)
		ir.EvaluatorCnt = len(rows)
		if len(rows) > 0 {
			sum := 0.0
			for _, r := range rows {
				sum += r.Score
				if r.Comment != "" {
					ir.Comments = append(ir.Comments, r.Comment)
				}
			}
			avg := sum / float64(len(rows))
			ir.FinalScore = &avg
		}
		if a, ok := adjMap[item.ID]; ok {
			sc := a.Score
			ir.FinalScore = &sc
			ir.Adjusted = true
			ir.AdjustReason = a.Reason
		}
		// 匿名保护：非特权查看者（被评人本人）看匿名项时，提交人数<3 不单独出该项；评语打乱顺序且不带评分人
		if item.Anonymous && !privileged {
			if ir.EvaluatorCnt < 3 {
				ir.FinalScore = nil
				ir.Comments = nil
				ir.Hidden = true
			} else {
				sort.Slice(ir.Comments, func(i, j int) bool { return ir.Comments[i] > ir.Comments[j] })
			}
		}
		out.Items = append(out.Items, ir)
	}
	return out, nil
}

// ---------- 调分（人事管理员） ----------

// AdjustScore 人事管理员手工调整某被评人某项的最终分并保存，保存后立即重算总分/等级/系数；明细与导出均以调整后为准
func (s *PerfService) AdjustScore(userID, evaluationID, itemID uint, score float64, reason string) error {
	if !IsPrivilegedViewer(userID) {
		return errors.New("只有人事管理员可以调分")
	}
	var eval perf.Evaluation
	if err := global.GVA_DB.First(&eval, evaluationID).Error; err != nil {
		return err
	}
	var period perf.Period
	if err := global.GVA_DB.First(&period, eval.PeriodID).Error; err != nil {
		return err
	}
	if period.Status != 2 && period.Status != 3 && period.Status != 4 {
		return errors.New("周期截止后才能调分")
	}
	var item perf.TemplateItem
	if err := global.GVA_DB.First(&item, itemID).Error; err != nil {
		return err
	}
	if item.TemplateID != eval.TemplateID {
		return errors.New("指标项与被评人不匹配")
	}
	if score < 0 || score > item.MaxScore {
		return errors.New("分数超出该项满分范围")
	}
	if math.Abs(score*2-math.Round(score*2)) > 1e-9 {
		return errors.New("分数步进须为 0.5")
	}
	adj := perf.ScoreAdjustment{EvaluationID: evaluationID, ItemID: itemID, Score: score, Reason: reason, UpdatedBy: userID}
	if err := global.GVA_DB.Where("evaluation_id = ? AND item_id = ?", evaluationID, itemID).FirstOrCreate(&adj).Error; err != nil {
		return err
	}
	if err := global.GVA_DB.Model(&perf.ScoreAdjustment{}).Where("id = ?", adj.ID).Updates(map[string]interface{}{
		"score": score, "reason": reason, "updated_by": userID,
	}).Error; err != nil {
		return err
	}
	detail, err := s.GetEvaluationDetail(evaluationID, userID)
	if err != nil {
		return err
	}
	total := 0.0
	for _, it := range detail.Items {
		if it.FinalScore != nil {
			total += *it.FinalScore
		}
	}
	total = math.Round(total*10) / 10
	grade, coef := GradeOf(total)
	return global.GVA_DB.Model(&perf.Evaluation{}).Where("id = ?", evaluationID).Updates(map[string]interface{}{
		"total_score": total, "grade": grade, "coefficient": coef,
	}).Error
}

// ---------- 公布 ----------

func (s *PerfService) PublishPeriod(periodID uint) error {
	var period perf.Period
	if err := global.GVA_DB.First(&period, periodID).Error; err != nil {
		return err
	}
	if period.Status != 2 && period.Status != 3 {
		return errors.New("只有已截止/校准中的周期可以公布")
	}
	now := time.Now()
	return global.GVA_DB.Model(&perf.Period{}).Where("id = ?", periodID).Updates(map[string]interface{}{"status": 4, "published_at": now}).Error
}

// ---------- 我的结果 ----------

type MyResultView struct {
	EvaluationView
	PeriodName string `json:"periodName"`
	YearMonth  string `json:"yearMonth"`
}

func (s *PerfService) GetMyResults(userID uint) (list []MyResultView, err error) {
	if !IsPrivilegedViewer(userID) {
		return nil, errors.New("无权查看考核结果")
	}
	var evals []perf.Evaluation
	if err = global.GVA_DB.Where("user_id = ?", userID).Order("period_id desc").Find(&evals).Error; err != nil {
		return
	}
	names := userNameMap()
	tplNames := map[uint]string{}
	var tpls []perf.Template
	global.GVA_DB.Find(&tpls)
	for _, t := range tpls {
		tplNames[t.ID] = t.PositionName
	}
	for _, e := range evals {
		var period perf.Period
		if global.GVA_DB.First(&period, e.PeriodID).Error != nil || period.Status < 4 {
			continue // 未公布不展示
		}
		list = append(list, MyResultView{
			EvaluationView: EvaluationView{Evaluation: e, EvaluateeName: names[e.UserID], TemplateName: tplNames[e.TemplateID]},
			PeriodName:     period.Name, YearMonth: period.YearMonth,
		})
	}
	return
}

// ---------- 申诉 ----------

// CreateAppeal 由 Z1/超级管理员登记员工的线下申诉（员工本人不在系统内提申诉）
func (s *PerfService) CreateAppeal(userID, evaluationID uint, reason string) error {
	if !IsPrivilegedViewer(userID) {
		return errors.New("只有人事管理员可以登记申诉")
	}
	var eval perf.Evaluation
	if err := global.GVA_DB.First(&eval, evaluationID).Error; err != nil {
		return err
	}
	var period perf.Period
	if err := global.GVA_DB.First(&period, eval.PeriodID).Error; err != nil {
		return err
	}
	if period.Status < 4 {
		return errors.New("结果公布后才能申诉")
	}
	return global.GVA_DB.Create(&perf.Appeal{EvaluationID: evaluationID, UserID: eval.UserID, Reason: reason, Status: 0}).Error
}

type AppealView struct {
	perf.Appeal
	UserName      string `json:"userName"`
	EvaluateeName string `json:"evaluateeName"`
	PeriodName    string `json:"periodName"`
}

func (s *PerfService) GetAppeals() (list []AppealView, err error) {
	var appeals []perf.Appeal
	if err = global.GVA_DB.Order("id desc").Find(&appeals).Error; err != nil {
		return
	}
	names := userNameMap()
	for _, a := range appeals {
		v := AppealView{Appeal: a, UserName: names[a.UserID]}
		var eval perf.Evaluation
		if global.GVA_DB.First(&eval, a.EvaluationID).Error == nil {
			v.EvaluateeName = names[eval.UserID]
			var period perf.Period
			if global.GVA_DB.First(&period, eval.PeriodID).Error == nil {
				v.PeriodName = period.Name
			}
		}
		list = append(list, v)
	}
	return
}

func (s *PerfService) HandleAppeal(handlerID, id uint, status int, result string) error {
	return global.GVA_DB.Model(&perf.Appeal{}).Where("id = ?", id).Updates(map[string]interface{}{
		"status": status, "result": result, "handler_id": handlerID,
	}).Error
}

// ---------- 导出 ----------

func scoreStr(f *float64) string {
	if f == nil {
		return "-"
	}
	return trimNum(*f)
}

// ---------- 导出样式（列宽/行高/边框/字体/对齐/打印设置，写死在导出代码中） ----------

func perfThinBorder() []excelize.Border {
	return []excelize.Border{
		{Type: "left", Color: "BFBFBF", Style: 1},
		{Type: "right", Color: "BFBFBF", Style: 1},
		{Type: "top", Color: "BFBFBF", Style: 1},
		{Type: "bottom", Color: "BFBFBF", Style: 1},
	}
}

type perfExportStyles struct {
	title, info, header, cell, center, total, sign int
}

func newPerfExportStyles(f *excelize.File) (perfExportStyles, error) {
	var st perfExportStyles
	var err error
	mk := func(s *excelize.Style) (int, error) { return f.NewStyle(s) }
	if st.title, err = mk(&excelize.Style{Font: &excelize.Font{Bold: true, Size: 14}, Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center"}}); err != nil {
		return st, err
	}
	if st.info, err = mk(&excelize.Style{Font: &excelize.Font{Size: 11}, Alignment: &excelize.Alignment{Vertical: "center"}}); err != nil {
		return st, err
	}
	if st.header, err = mk(&excelize.Style{Font: &excelize.Font{Bold: true, Size: 11}, Fill: excelize.Fill{Type: "pattern", Pattern: 1, Color: []string{"D9E1F2"}}, Border: perfThinBorder(), Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center", WrapText: true}}); err != nil {
		return st, err
	}
	if st.cell, err = mk(&excelize.Style{Font: &excelize.Font{Size: 11}, Border: perfThinBorder(), Alignment: &excelize.Alignment{Vertical: "center", WrapText: true}}); err != nil {
		return st, err
	}
	if st.center, err = mk(&excelize.Style{Font: &excelize.Font{Size: 11}, Border: perfThinBorder(), Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center", WrapText: true}}); err != nil {
		return st, err
	}
	if st.total, err = mk(&excelize.Style{Font: &excelize.Font{Bold: true, Size: 11}, Fill: excelize.Fill{Type: "pattern", Pattern: 1, Color: []string{"FFF2CC"}}, Border: perfThinBorder(), Alignment: &excelize.Alignment{Vertical: "center"}}); err != nil {
		return st, err
	}
	if st.sign, err = mk(&excelize.Style{Font: &excelize.Font{Size: 11}, Alignment: &excelize.Alignment{Vertical: "center"}}); err != nil {
		return st, err
	}
	return st, nil
}

func perfPageSetup(f *excelize.File, sheet string) {
	// excelize v2.9.0：纸张/方向/缩放走 SetPageLayout（字段均为指针），FitToPage 走 SetSheetProps
	size, fitWidth, fitHeight := 9, 1, 0
	orientation := "portrait"
	fit := true
	_ = f.SetSheetProps(sheet, &excelize.SheetPropsOptions{FitToPage: &fit})
	_ = f.SetPageLayout(sheet, &excelize.PageLayoutOptions{Size: &size, Orientation: &orientation, FitToWidth: &fitWidth, FitToHeight: &fitHeight})
}

func (s *PerfService) ExportPersonal(evaluationID, viewerID uint) (*excelize.File, string, error) {
	detail, err := s.GetEvaluationDetail(evaluationID, viewerID)
	if err != nil {
		return nil, "", err
	}
	f := excelize.NewFile()
	sheet := "考核表"
	f.SetSheetName("Sheet1", sheet)
	st, err := newPerfExportStyles(f)
	if err != nil {
		return nil, "", err
	}
	title := fmt.Sprintf("%s %s 绩效考核表", detail.ProjectName, detail.YearMonth)
	f.SetCellValue(sheet, "A1", title)
	f.MergeCell(sheet, "A1", "E1")
	f.SetCellStyle(sheet, "A1", "E1", st.title)
	f.SetRowHeight(sheet, 1, 26)
	f.SetCellValue(sheet, "A2", fmt.Sprintf("被评人：%s    岗位：%s    周期：%s", detail.Evaluation.EvaluateeName, detail.Evaluation.TemplateName, detail.PeriodName))
	f.MergeCell(sheet, "A2", "E2")
	f.SetCellStyle(sheet, "A2", "E2", st.info)
	f.SetRowHeight(sheet, 2, 20)
	headers := []string{"一级指标", "二级指标", "满分", "得分", "评分标准/依据"}
	for i, h := range headers {
		cell, _ := excelize.CoordinatesToCellName(i+1, 4)
		f.SetCellValue(sheet, cell, h)
	}
	f.SetCellStyle(sheet, "A4", "E4", st.header)
	f.SetRowHeight(sheet, 4, 20)
	row := 5
	for _, it := range detail.Items {
		f.SetCellValue(sheet, fmt.Sprintf("A%d", row), it.Module)
		f.SetCellValue(sheet, fmt.Sprintf("B%d", row), it.Name)
		f.SetCellValue(sheet, fmt.Sprintf("C%d", row), it.MaxScore)
		f.SetCellValue(sheet, fmt.Sprintf("D%d", row), scoreStr(it.FinalScore))
		note := ""
		for _, c := range it.Comments {
			if note != "" {
				note += "；"
			}
			note += c
		}
		f.SetCellValue(sheet, fmt.Sprintf("E%d", row), note)
		f.SetCellStyle(sheet, fmt.Sprintf("A%d", row), fmt.Sprintf("B%d", row), st.cell)
		f.SetCellStyle(sheet, fmt.Sprintf("C%d", row), fmt.Sprintf("D%d", row), st.center)
		f.SetCellStyle(sheet, fmt.Sprintf("E%d", row), fmt.Sprintf("E%d", row), st.cell)
		f.SetRowHeight(sheet, row, 30)
		row++
	}
	f.SetCellValue(sheet, fmt.Sprintf("A%d", row), fmt.Sprintf("总分：%s    等级：%s    绩效系数：%s", trimNum(detail.Evaluation.TotalScore), detail.Evaluation.Grade, trimNum(detail.Evaluation.Coefficient)))
	f.MergeCell(sheet, fmt.Sprintf("A%d", row), fmt.Sprintf("E%d", row))
	f.SetCellStyle(sheet, fmt.Sprintf("A%d", row), fmt.Sprintf("E%d", row), st.total)
	f.SetRowHeight(sheet, row, 22)
	row += 2
	f.SetCellValue(sheet, fmt.Sprintf("A%d", row), "员工签字：____________    直属上级：____________    总部办公室：____________")
	f.MergeCell(sheet, fmt.Sprintf("A%d", row), fmt.Sprintf("E%d", row))
	f.SetCellStyle(sheet, fmt.Sprintf("A%d", row), fmt.Sprintf("E%d", row), st.sign)
	f.SetRowHeight(sheet, row, 36)
	f.SetColWidth(sheet, "A", "A", 16)
	f.SetColWidth(sheet, "B", "B", 26)
	f.SetColWidth(sheet, "C", "C", 8)
	f.SetColWidth(sheet, "D", "D", 8)
	f.SetColWidth(sheet, "E", "E", 58)
	perfPageSetup(f, sheet)
	return f, fmt.Sprintf("%s-%s-考核表.xlsx", detail.Evaluation.EvaluateeName, detail.YearMonth), nil
}

// ExportUsers 一键导出全部用户名单（仅人事管理员 1001）：用户名/姓名/角色/状态/手机/邮箱
func (s *PerfService) ExportUsers(viewerID uint) (*excelize.File, string, error) {
	if !IsPrivilegedViewer(viewerID) {
		return nil, "", errors.New("无权限：仅人事管理员可导出用户名单")
	}
	var users []system.SysUser
	if err := global.GVA_DB.Preload("Authority").Preload("Authorities").Order("id").Find(&users).Error; err != nil {
		return nil, "", err
	}
	f := excelize.NewFile()
	sheet := "用户名单"
	f.SetSheetName("Sheet1", sheet)
	st, err := newPerfExportStyles(f)
	if err != nil {
		return nil, "", err
	}
	f.SetCellValue(sheet, "A1", fmt.Sprintf("系统用户名单（共 %d 人）", len(users)))
	f.MergeCell(sheet, "A1", "G1")
	f.SetCellStyle(sheet, "A1", "G1", st.title)
	f.SetRowHeight(sheet, 1, 26)
	headers := []string{"序号", "用户名", "姓名", "角色", "状态", "手机号", "邮箱"}
	for i, h := range headers {
		cell, _ := excelize.CoordinatesToCellName(i+1, 3)
		f.SetCellValue(sheet, cell, h)
	}
	f.SetCellStyle(sheet, "A3", "G3", st.header)
	f.SetRowHeight(sheet, 3, 20)
	row := 4
	for i, u := range users {
		roles := ""
		for _, a := range u.Authorities {
			if roles != "" {
				roles += "、"
			}
			roles += a.AuthorityName
		}
		if roles == "" {
			roles = u.Authority.AuthorityName
		}
		status := "正常"
		if u.Enable != 1 {
			status = "冻结"
		}
		f.SetCellValue(sheet, fmt.Sprintf("A%d", row), i+1)
		f.SetCellValue(sheet, fmt.Sprintf("B%d", row), u.Username)
		f.SetCellValue(sheet, fmt.Sprintf("C%d", row), u.NickName)
		f.SetCellValue(sheet, fmt.Sprintf("D%d", row), roles)
		f.SetCellValue(sheet, fmt.Sprintf("E%d", row), status)
		f.SetCellValue(sheet, fmt.Sprintf("F%d", row), u.Phone)
		f.SetCellValue(sheet, fmt.Sprintf("G%d", row), u.Email)
		f.SetCellStyle(sheet, fmt.Sprintf("A%d", row), fmt.Sprintf("A%d", row), st.center)
		f.SetCellStyle(sheet, fmt.Sprintf("B%d", row), fmt.Sprintf("D%d", row), st.cell)
		f.SetCellStyle(sheet, fmt.Sprintf("E%d", row), fmt.Sprintf("E%d", row), st.center)
		f.SetCellStyle(sheet, fmt.Sprintf("F%d", row), fmt.Sprintf("G%d", row), st.cell)
		f.SetRowHeight(sheet, row, 20)
		row++
	}
	f.SetColWidth(sheet, "A", "A", 8)
	f.SetColWidth(sheet, "B", "B", 20)
	f.SetColWidth(sheet, "C", "C", 16)
	f.SetColWidth(sheet, "D", "D", 24)
	f.SetColWidth(sheet, "E", "E", 10)
	f.SetColWidth(sheet, "F", "F", 16)
	f.SetColWidth(sheet, "G", "G", 24)
	perfPageSetup(f, sheet)
	return f, fmt.Sprintf("用户名单-%s.xlsx", time.Now().Format("2006-01-02")), nil
}

func (s *PerfService) ExportSummary(periodID uint) (*excelize.File, string, error) {
	var period perf.Period
	if err := global.GVA_DB.First(&period, periodID).Error; err != nil {
		return nil, "", err
	}
	evals, err := s.GetEvaluations(periodID)
	if err != nil {
		return nil, "", err
	}
	f := excelize.NewFile()
	sheet := "汇总表"
	f.SetSheetName("Sheet1", sheet)
	st, err := newPerfExportStyles(f)
	if err != nil {
		return nil, "", err
	}
	f.SetCellValue(sheet, "A1", fmt.Sprintf("%s 考核汇总表", period.Name))
	f.MergeCell(sheet, "A1", "E1")
	f.SetCellStyle(sheet, "A1", "E1", st.title)
	f.SetRowHeight(sheet, 1, 26)
	headers := []string{"姓名", "岗位", "总分", "等级", "绩效系数"}
	for i, h := range headers {
		cell, _ := excelize.CoordinatesToCellName(i+1, 3)
		f.SetCellValue(sheet, cell, h)
	}
	f.SetCellStyle(sheet, "A3", "E3", st.header)
	f.SetRowHeight(sheet, 3, 20)
	row := 4
	for _, e := range evals {
		f.SetCellValue(sheet, fmt.Sprintf("A%d", row), e.EvaluateeName)
		f.SetCellValue(sheet, fmt.Sprintf("B%d", row), e.TemplateName)
		f.SetCellValue(sheet, fmt.Sprintf("C%d", row), e.TotalScore)
		f.SetCellValue(sheet, fmt.Sprintf("D%d", row), e.Grade)
		f.SetCellValue(sheet, fmt.Sprintf("E%d", row), e.Coefficient)
		f.SetCellStyle(sheet, fmt.Sprintf("A%d", row), fmt.Sprintf("B%d", row), st.cell)
		f.SetCellStyle(sheet, fmt.Sprintf("C%d", row), fmt.Sprintf("E%d", row), st.center)
		f.SetRowHeight(sheet, row, 20)
		row++
	}
	f.SetColWidth(sheet, "A", "A", 14)
	f.SetColWidth(sheet, "B", "B", 28)
	f.SetColWidth(sheet, "C", "C", 10)
	f.SetColWidth(sheet, "D", "D", 10)
	f.SetColWidth(sheet, "E", "E", 12)
	perfPageSetup(f, sheet)
	return f, fmt.Sprintf("%s-汇总表.xlsx", period.Name), nil
}
