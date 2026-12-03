package perf

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/flipped-aurora/gin-vue-admin/server/global"
	"github.com/flipped-aurora/gin-vue-admin/server/model/perf"
	"github.com/flipped-aurora/gin-vue-admin/server/model/system"
	"gorm.io/gorm"
)

// ---------- 基础查询 ----------

func (s *PerfService) GetUsers() (list []system.SysUser, err error) {
	err = global.GVA_DB.Select("id, username, nick_name, authority_id, enable").Order("id").Find(&list).Error
	return
}

func userNameMap() map[uint]string {
	m := map[uint]string{}
	var users []system.SysUser
	global.GVA_DB.Select("id, nick_name, username").Find(&users)
	for _, u := range users {
		name := u.NickName
		if name == "" {
			name = u.Username
		}
		m[u.ID] = name
	}
	return m
}

func parseRefIDs(s string) []uint {
	var ids []uint
	if s == "" {
		return ids
	}
	_ = json.Unmarshal([]byte(s), &ids)
	return ids
}

func usersByRoles(roleIDs []uint) []uint {
	if len(roleIDs) == 0 {
		return nil
	}
	seen := map[uint]bool{}
	var out []uint
	var a []uint
	global.GVA_DB.Table("sys_users").Where("authority_id IN ?", roleIDs).Pluck("id", &a)
	var b []uint
	global.GVA_DB.Table("sys_user_authority").Where("sys_authority_authority_id IN ?", roleIDs).Pluck("sys_user_id", &b)
	for _, id := range append(a, b...) {
		if !seen[id] {
			seen[id] = true
			out = append(out, id)
		}
	}
	return out
}

// ---------- 参评名单 ----------

type ParticipantView struct {
	perf.PeriodParticipant
	UserName     string `json:"userName"`
	TemplateName string `json:"templateName"`
}

func (s *PerfService) GetParticipants(periodID uint) (list []ParticipantView, err error) {
	var parts []perf.PeriodParticipant
	if err = global.GVA_DB.Where("period_id = ?", periodID).Find(&parts).Error; err != nil {
		return
	}
	names := userNameMap()
	tplNames := map[uint]string{}
	var tpls []perf.Template
	global.GVA_DB.Find(&tpls)
	for _, t := range tpls {
		tplNames[t.ID] = t.PositionName
	}
	for _, p := range parts {
		list = append(list, ParticipantView{PeriodParticipant: p, UserName: names[p.UserID], TemplateName: tplNames[p.TemplateID]})
	}
	return
}

func (s *PerfService) SetParticipants(periodID uint, parts []perf.PeriodParticipant) error {
	var period perf.Period
	if err := global.GVA_DB.First(&period, periodID).Error; err != nil {
		return err
	}
	var evalCount int64
	global.GVA_DB.Model(&perf.Evaluation{}).Where("period_id = ?", periodID).Count(&evalCount)
	if evalCount > 0 {
		return errors.New("该周期已展开任务，不能再修改参评名单")
	}
	return global.GVA_DB.Transaction(func(tx *gorm.DB) error {
		// 必须硬删：名单表有 (period_id,user_id) 唯一索引，软删残行会让重建同名名单报 duplicate key
		if err := tx.Unscoped().Where("period_id = ?", periodID).Delete(&perf.PeriodParticipant{}).Error; err != nil {
			return err
		}
		for i := range parts {
			parts[i].ID = 0
			parts[i].PeriodID = periodID
			parts[i].ProjectID = period.ProjectID
			if err := tx.Create(&parts[i]).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

// ---------- 任务展开 ----------

func (s *PerfService) ExpandPeriod(periodID uint) (map[string]int, error) {
	var period perf.Period
	if err := global.GVA_DB.First(&period, periodID).Error; err != nil {
		return nil, err
	}
	if period.Status != 0 && period.Status != 1 {
		return nil, errors.New("该周期状态不允许展开任务")
	}
	var evalCount int64
	global.GVA_DB.Model(&perf.Evaluation{}).Where("period_id = ?", periodID).Count(&evalCount)
	if evalCount > 0 {
		return nil, errors.New("该周期已展开过任务")
	}
	var parts []perf.PeriodParticipant
	if err := global.GVA_DB.Where("period_id = ?", periodID).Find(&parts).Error; err != nil {
		return nil, err
	}
	if len(parts) == 0 {
		return nil, errors.New("尚未设置参评名单")
	}
	var allUserIDs []uint
	for _, p := range parts {
		allUserIDs = append(allUserIDs, p.UserID)
	}
	posUsers := positionUserMap(global.GVA_DB, periodID)
	stats := map[string]int{"evaluations": 0, "assignments": 0}
	err := global.GVA_DB.Transaction(func(tx *gorm.DB) error {
		for _, part := range parts {
			eval := perf.Evaluation{PeriodID: periodID, TemplateID: part.TemplateID, UserID: part.UserID}
			if err := tx.Create(&eval).Error; err != nil {
				return err
			}
			stats["evaluations"]++
			var items []perf.TemplateItem
			if err := tx.Where("template_id = ?", part.TemplateID).Order("sort").Find(&items).Error; err != nil {
				return err
			}
			for _, item := range items {
				if item.ScoreMode == perf.ModeDataTier {
					continue // 数据项不建任务，分由周期数据提供
				}
				evaluatorIDs := resolveItemEvaluators(tx, item, part.UserID, posUsers, allUserIDs)
				for _, eid := range evaluatorIDs {
					as := perf.Assignment{PeriodID: periodID, EvaluationID: eval.ID, ItemID: item.ID, EvaluatorID: eid, Status: 0}
					if err := tx.Create(&as).Error; err != nil {
						return err
					}
					stats["assignments"]++
				}
			}
		}
		return tx.Model(&perf.Period{}).Where("id = ?", periodID).Update("status", 1).Error
	})
	if err != nil {
		return nil, err
	}
	return stats, nil
}


// positionUserMap 某周期参评名单中「岗位名 → 用户ID」的映射，供 superior_role 按岗位找直属上级
func positionUserMap(db *gorm.DB, periodID uint) map[string]uint {
	var parts []perf.PeriodParticipant
	db.Where("period_id = ?", periodID).Find(&parts)
	m := map[string]uint{}
	for _, p := range parts {
		var tpl perf.Template
		if db.First(&tpl, p.TemplateID).Error == nil && tpl.PositionName != "" {
			if _, ok := m[tpl.PositionName]; !ok {
				m[tpl.PositionName] = p.UserID
			}
		}
	}
	return m
}

// resolveSuperior 按岗位名找直属上级：备注是岗位名（如 项目经理/矿长/站长），在当期名单里按岗位匹配到具体人（不评自己）
func resolveSuperior(note string, posUsers map[string]uint, evaluateeID uint) uint {
	note = strings.TrimSpace(note)
	if note == "" {
		return 0
	}
	for pos, uid := range posUsers { // 先精确匹配
		if uid != evaluateeID && note == pos {
			return uid
		}
	}
	for pos, uid := range posUsers { // 再包含匹配（如备注「矿长」对岗位「矿长（兼生产线生产及维保、库管）」）
		if uid != evaluateeID && (strings.Contains(pos, note) || strings.Contains(note, pos)) {
			return uid
		}
	}
	return 0
}

// resolveItemEvaluators 按题目的评分人规则解析出评分人用户ID（去重、按人数上限截断）
func resolveItemEvaluators(tx *gorm.DB, item perf.TemplateItem, evaluateeID uint, posUsers map[string]uint, allUserIDs []uint) []uint {
	var evs []perf.TemplateEvaluator
	tx.Where("item_id = ?", item.ID).Find(&evs)
	seen := map[uint]bool{}
	var evaluatorIDs []uint
	add := func(id uint) {
		if id > 0 && !seen[id] {
			seen[id] = true
			evaluatorIDs = append(evaluatorIDs, id)
		}
	}
	for _, ev := range evs {
		switch ev.Type {
		case perf.EvalSelf:
			add(evaluateeID)
		case perf.EvalUsers, perf.EvalCrossUsers:
			for _, id := range parseRefIDs(ev.RefIDs) {
				add(id)
			}
		case perf.EvalRole:
			for _, id := range usersByRoles(parseRefIDs(ev.RefIDs)) {
				add(id)
			}
		case perf.EvalSuperiorRole:
			if id := resolveSuperior(ev.Note, posUsers, evaluateeID); id > 0 {
				add(id)
			}
			for _, id := range usersByRoles(parseRefIDs(ev.RefIDs)) {
				add(id)
			}
		case perf.EvalProjectAll:
			for _, uid := range allUserIDs {
				if uid != evaluateeID {
					add(uid)
				}
			}
		}
	}
	if item.MaxEvaluators > 0 && len(evaluatorIDs) > item.MaxEvaluators {
		evaluatorIDs = evaluatorIDs[:item.MaxEvaluators]
	}
	return evaluatorIDs
}

// SupplementScoringPeriods 为所有评分中（status=1）的周期补齐缺失的评分任务：
// 评分人规则后来才解析出具体人时（如 superior_role 按岗位找上级），已展开的周期不会自动新增任务，
// 这里按当前规则补建缺失项；已有任务与评分一律不动。启动时由种子同步调用。
func (s *PerfService) SupplementScoringPeriods() (int, error) {
	var periods []perf.Period
	if err := global.GVA_DB.Where("status = ?", 1).Find(&periods).Error; err != nil {
		return 0, err
	}
	created := 0
	for _, period := range periods {
		n, err := s.supplementPeriod(period.ID)
		if err != nil {
			return created, err
		}
		created += n
	}
	return created, nil
}

func (s *PerfService) supplementPeriod(periodID uint) (int, error) {
	created := 0
	err := global.GVA_DB.Transaction(func(tx *gorm.DB) error {
		var parts []perf.PeriodParticipant
		if err := tx.Where("period_id = ?", periodID).Find(&parts).Error; err != nil {
			return err
		}
		posUsers := positionUserMap(tx, periodID)
		var allUserIDs []uint
		for _, p := range parts {
			allUserIDs = append(allUserIDs, p.UserID)
		}
		for _, part := range parts {
			var eval perf.Evaluation
			if err := tx.Where("period_id = ? AND user_id = ?", periodID, part.UserID).First(&eval).Error; err != nil {
				continue
			}
			var items []perf.TemplateItem
			if err := tx.Where("template_id = ?", part.TemplateID).Order("sort").Find(&items).Error; err != nil {
				return err
			}
			for _, item := range items {
				if item.ScoreMode == perf.ModeDataTier {
					continue
				}
				for _, eid := range resolveItemEvaluators(tx, item, part.UserID, posUsers, allUserIDs) {
					var cnt int64
					tx.Model(&perf.Assignment{}).Where("evaluation_id = ? AND item_id = ? AND evaluator_id = ?", eval.ID, item.ID, eid).Count(&cnt)
					if cnt > 0 {
						continue
					}
					if err := tx.Create(&perf.Assignment{PeriodID: periodID, EvaluationID: eval.ID, ItemID: item.ID, EvaluatorID: eid, Status: 0}).Error; err != nil {
						return err
					}
					created++
				}
			}
		}
		return nil
	})
	return created, err
}

// ---------- 我的评分任务 ----------

type AssignmentView struct {
	perf.Assignment
	EvaluateeName    string   `json:"evaluateeName"`
	PeriodName       string   `json:"periodName"`
	Module           string   `json:"module"`
	ItemName         string   `json:"itemName"`
	MaxScore         float64  `json:"maxScore"`
	Standard         string   `json:"standard"`
	Anonymous        bool     `json:"anonymous"`
	EvidenceRequired bool     `json:"evidenceRequired"`
	MyScore          *float64 `json:"myScore"`
	MyComment        string   `json:"myComment"`
}

func (s *PerfService) GetMyAssignments(userID uint) (list []AssignmentView, err error) {
	var asgs []perf.Assignment
	if err = global.GVA_DB.Where("evaluator_id = ?", userID).Order("status, id").Find(&asgs).Error; err != nil {
		return
	}
	names := userNameMap()
	for _, a := range asgs {
		v := AssignmentView{Assignment: a}
		var eval perf.Evaluation
		if global.GVA_DB.First(&eval, a.EvaluationID).Error == nil {
			v.EvaluateeName = names[eval.UserID]
		}
		var item perf.TemplateItem
		if global.GVA_DB.First(&item, a.ItemID).Error == nil {
			v.Module, v.ItemName, v.MaxScore, v.Standard = item.Module, item.Name, item.MaxScore, item.Standard
			v.Anonymous, v.EvidenceRequired = item.Anonymous, item.EvidenceRequired
		}
		var period perf.Period
		if global.GVA_DB.First(&period, a.PeriodID).Error == nil {
			v.PeriodName = period.Name
		}
		if a.Status == 1 {
			var sc perf.Score
			if global.GVA_DB.Where("assignment_id = ?", a.ID).First(&sc).Error == nil {
				v.MyScore = &sc.Score
				v.MyComment = sc.Comment
			}
		}
		list = append(list, v)
	}
	return
}

// ---------- 提交评分 ----------

func (s *PerfService) SubmitScore(userID, assignmentID uint, scoreVal float64, comment string) error {
	var a perf.Assignment
	if err := global.GVA_DB.First(&a, assignmentID).Error; err != nil {
		return err
	}
	if a.EvaluatorID != userID {
		return errors.New("这不是你的评分任务")
	}
	var period perf.Period
	if err := global.GVA_DB.First(&period, a.PeriodID).Error; err != nil {
		return err
	}
	if period.Status != 1 {
		return errors.New("该周期不在评分中状态")
	}
	if strings.TrimSpace(comment) == "" {
		return errors.New("备注必填：请写明评分依据后再提交")
	}
	var item perf.TemplateItem
	if err := global.GVA_DB.First(&item, a.ItemID).Error; err != nil {
		return err
	}
	if math.Abs(scoreVal*2-math.Round(scoreVal*2)) > 1e-9 {
		return errors.New("评分步进为 0.5，请按 0.5 的整数倍打分")
	}
	if item.MaxScore > 0 {
		if scoreVal < 0 || scoreVal > item.MaxScore {
			return fmt.Errorf("分数须在 0 ~ %v 之间", item.MaxScore)
		}
	} else {
		if scoreVal > 0 || scoreVal < -50 {
			return errors.New("扣分项分数须为 0 或负数")
		}
	}
	if item.EvidenceRequired && scoreVal < item.MaxScore && comment == "" {
		return errors.New("该项扣分必须填写事实凭据")
	}
	now := time.Now()
	return global.GVA_DB.Transaction(func(tx *gorm.DB) error {
		var sc perf.Score
		err := tx.Where("assignment_id = ?", a.ID).First(&sc).Error
		if err == gorm.ErrRecordNotFound {
			sc = perf.Score{AssignmentID: a.ID, EvaluatorID: userID, Score: scoreVal, Comment: comment}
			if err := tx.Create(&sc).Error; err != nil {
				return err
			}
		} else if err != nil {
			return err
		} else {
			if err := tx.Model(&sc).Updates(map[string]interface{}{"score": scoreVal, "comment": comment}).Error; err != nil {
				return err
			}
		}
		return tx.Model(&perf.Assignment{}).Where("id = ?", a.ID).Updates(map[string]interface{}{"status": 1, "submitted_at": now}).Error
	})
}

// ---------- 周期数据（共享指标） ----------

type Tier struct {
	Min    float64  `json:"min"`
	Max    *float64 `json:"max"`
	Score  float64  `json:"score"`
	SubMin *float64 `json:"subMin,omitempty"` // 配套子指标下限（如 GLC 库存档位要求 5/15 标号石子不低于该值）
}

func CalcTierScore(tiersJSON string, actual float64) float64 {
	return CalcTierScoreWithSub(tiersJSON, actual, 0, false)
}

// CalcTierScoreWithSub 双条件档位：主值落档且（该档无 subMin 或子指标值已录入并达到 subMin）才取该档分；无档匹配得 0
func CalcTierScoreWithSub(tiersJSON string, actual float64, subActual float64, hasSub bool) float64 {
	var tiers []Tier
	if err := json.Unmarshal([]byte(tiersJSON), &tiers); err != nil {
		return 0
	}
	for _, t := range tiers {
		if actual < t.Min || (t.Max != nil && actual >= *t.Max) {
			continue
		}
		if t.SubMin != nil && (!hasSub || subActual < *t.SubMin) {
			continue
		}
		return t.Score
	}
	return 0
}

type PeriodDataView struct {
	Metric       perf.Metric   `json:"metric"`
	Data         *perf.PeriodData `json:"data"`
	EffectiveTiers string      `json:"effectiveTiers"`
}

func (s *PerfService) GetPeriodData(periodID uint) (list []PeriodDataView, err error) {
	var period perf.Period
	if err = global.GVA_DB.First(&period, periodID).Error; err != nil {
		return
	}
	var metrics []perf.Metric
	if err = global.GVA_DB.Where("project_id = ?", period.ProjectID).Order("sort").Find(&metrics).Error; err != nil {
		return
	}
	for _, m := range metrics {
		v := PeriodDataView{Metric: m, EffectiveTiers: m.DefaultTiers}
		var d perf.PeriodData
		if global.GVA_DB.Where("period_id = ? AND metric_id = ?", periodID, m.ID).First(&d).Error == nil {
			dd := d
			v.Data = &dd
			if d.Tiers != "" {
				v.EffectiveTiers = d.Tiers
			}
		}
		list = append(list, v)
	}
	return
}

func trimNum(f float64) string {
	if f == math.Trunc(f) {
		return fmt.Sprintf("%d", int64(f))
	}
	return fmt.Sprintf("%v", f)
}

// calcMetricScore 计算某共享指标的得分并生成自动备注（支持配套子指标的双条件档位）
func (s *PerfService) calcMetricScore(periodID uint, metric perf.Metric, tiers string, actual float64) (float64, string) {
	if metric.SubMetricID == 0 {
		score := CalcTierScore(tiers, actual)
		return score, fmt.Sprintf("实际值 %s%s，按当月档位得 %s 分", trimNum(actual), metric.Unit, trimNum(score))
	}
	var sub perf.Metric
	if err := global.GVA_DB.First(&sub, metric.SubMetricID).Error; err != nil {
		score := CalcTierScore(tiers, actual)
		return score, fmt.Sprintf("实际值 %s%s，按当月档位得 %s 分", trimNum(actual), metric.Unit, trimNum(score))
	}
	var sd perf.PeriodData
	hasSub := global.GVA_DB.Where("period_id = ? AND metric_id = ?", periodID, sub.ID).First(&sd).Error == nil
	subActual := 0.0
	if hasSub {
		subActual = sd.ActualValue
	}
	score := CalcTierScoreWithSub(tiers, actual, subActual, hasSub)
	if hasSub {
		return score, fmt.Sprintf("实际值 %s%s（其中%s %s%s），按当月档位得 %s 分", trimNum(actual), metric.Unit, sub.Name, trimNum(subActual), sub.Unit, trimNum(score))
	}
	return score, fmt.Sprintf("实际值 %s%s（%s未录入，暂按不达标计），按当月档位得 %s 分", trimNum(actual), metric.Unit, sub.Name, trimNum(score))
}

// recalcMainMetrics 保存的是配套子指标时，连带重算同周期主指标的得分（自动备注一并刷新）
func (s *PerfService) recalcMainMetrics(periodID, savedMetricID uint) {
	var mains []perf.Metric
	global.GVA_DB.Where("sub_metric_id = ?", savedMetricID).Find(&mains)
	for _, m := range mains {
		var d perf.PeriodData
		if global.GVA_DB.Where("period_id = ? AND metric_id = ?", periodID, m.ID).First(&d).Error != nil {
			continue
		}
		tiers := d.Tiers
		if tiers == "" {
			tiers = m.DefaultTiers
		}
		score, remark := s.calcMetricScore(periodID, m, tiers, d.ActualValue)
		updates := map[string]interface{}{"score": score}
		if strings.HasPrefix(d.Remark, "实际值") {
			updates["remark"] = remark
		}
		global.GVA_DB.Model(&perf.PeriodData{}).Where("id = ?", d.ID).Updates(updates)
	}
}

func (s *PerfService) SavePeriodData(userID, periodID, metricID uint, actual float64, tiersJSON, remark string) (perf.PeriodData, error) {
	var metric perf.Metric
	if err := global.GVA_DB.First(&metric, metricID).Error; err != nil {
		return perf.PeriodData{}, err
	}
	var existing perf.PeriodData
	existErr := global.GVA_DB.Where("period_id = ? AND metric_id = ?", periodID, metricID).First(&existing).Error
	// 当月档位优先级：入参 > 本周期已存档位 > 指标默认档位
	tiers := tiersJSON
	if tiers == "" && existErr == nil && existing.Tiers != "" {
		tiers = existing.Tiers
	}
	if tiers == "" {
		tiers = metric.DefaultTiers
	}
	score, autoRemark := s.calcMetricScore(periodID, metric, tiers, actual)
	if remark == "" {
		remark = autoRemark
	}
	if existErr == gorm.ErrRecordNotFound {
		d := perf.PeriodData{PeriodID: periodID, MetricID: metricID, Tiers: tiers, ActualValue: actual, Score: score, Remark: remark, EnteredBy: userID}
		if err := global.GVA_DB.Create(&d).Error; err != nil {
			return perf.PeriodData{}, err
		}
		s.recalcMainMetrics(periodID, metricID)
		return d, nil
	}
	if existErr != nil {
		return perf.PeriodData{}, existErr
	}
	d := existing
	d.Tiers, d.ActualValue, d.Score, d.Remark, d.EnteredBy = tiers, actual, score, remark, userID
	if err := global.GVA_DB.Save(&d).Error; err != nil {
		return perf.PeriodData{}, err
	}
	s.recalcMainMetrics(periodID, metricID)
	return d, nil
}

// ---------- 关周期与汇总 ----------

type PendingView struct {
	EvaluatorName string `json:"evaluatorName"`
	EvaluateeName string `json:"evaluateeName"`
	ItemName      string `json:"itemName"`
}

func GradeOf(total float64) (string, float64) {
	switch {
	case total >= 90:
		return "优秀", 1.4
	case total >= 80:
		return "良好", 1.3
	case total >= 70:
		return "合格", 1.2
	case total >= 60:
		return "待改进", 1.0
	default:
		return "不合格", 0.8
	}
}

func (s *PerfService) ClosePeriod(periodID uint) (pending []PendingView, err error) {
	var period perf.Period
	if err = global.GVA_DB.First(&period, periodID).Error; err != nil {
		return
	}
	var asgs []perf.Assignment
	global.GVA_DB.Where("period_id = ? AND status = 0", periodID).Find(&asgs)
	if len(asgs) > 0 {
		names := userNameMap()
		for _, a := range asgs {
			var eval perf.Evaluation
			global.GVA_DB.First(&eval, a.EvaluationID)
			var item perf.TemplateItem
			global.GVA_DB.First(&item, a.ItemID)
			pending = append(pending, PendingView{EvaluatorName: names[a.EvaluatorID], EvaluateeName: names[eval.UserID], ItemName: item.Name})
		}
		return pending, nil
	}
	// 数据项齐全性：项目每个共享指标都应有当月数据
	var evals []perf.Evaluation
	if err = global.GVA_DB.Where("period_id = ?", periodID).Find(&evals).Error; err != nil {
		return
	}
	err = global.GVA_DB.Transaction(func(tx *gorm.DB) error {
		for _, eval := range evals {
			var items []perf.TemplateItem
			if err := tx.Where("template_id = ?", eval.TemplateID).Find(&items).Error; err != nil {
				return err
			}
			total := 0.0
			for _, item := range items {
				if item.ScoreMode == perf.ModeDataTier {
					var d perf.PeriodData
					if tx.Where("period_id = ? AND metric_id = ?", periodID, item.MetricID).First(&d).Error == nil {
						total += d.Score
					}
					continue
				}
				var scores []perf.Score
				tx.Table("perf_scores").Joins("JOIN perf_assignments ON perf_assignments.id = perf_scores.assignment_id").
					Where("perf_assignments.evaluation_id = ? AND perf_assignments.item_id = ?", eval.ID, item.ID).Find(&scores)
				if len(scores) == 0 {
					continue
				}
				sum := 0.0
				for _, sc := range scores {
					sum += sc.Score
				}
				total += sum / float64(len(scores))
			}
			total = math.Round(total*10) / 10
			grade, coef := GradeOf(total)
			if err := tx.Model(&perf.Evaluation{}).Where("id = ?", eval.ID).Updates(map[string]interface{}{
				"total_score": total, "grade": grade, "coefficient": coef,
			}).Error; err != nil {
				return err
			}
		}
		return tx.Model(&perf.Period{}).Where("id = ?", periodID).Update("status", 2).Error
	})
	return nil, err
}

// ---------- 周期结果列表 ----------

type EvaluationView struct {
	perf.Evaluation
	EvaluateeName string `json:"evaluateeName"`
	TemplateName  string `json:"templateName"`
}

func (s *PerfService) GetEvaluations(periodID uint) (list []EvaluationView, err error) {
	var evals []perf.Evaluation
	if err = global.GVA_DB.Where("period_id = ?", periodID).Order("total_score desc").Find(&evals).Error; err != nil {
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
		list = append(list, EvaluationView{Evaluation: e, EvaluateeName: names[e.UserID], TemplateName: tplNames[e.TemplateID]})
	}
	return
}

// ---------- 评分人绑定 ----------

func (s *PerfService) UpdateEvaluatorRefIDs(id uint, refIDs string) error {
	return global.GVA_DB.Model(&perf.TemplateEvaluator{}).Where("id = ?", id).Update("ref_ids", refIDs).Error
}

// UpdateEvaluatorNote 修改评分人规则的备注（superior_role 的备注即直属上级岗位名）
func (s *PerfService) UpdateEvaluatorNote(id uint, note string) error {
	return global.GVA_DB.Model(&perf.TemplateEvaluator{}).Where("id = ?", id).Update("note", note).Error
}

// AutoBindEvaluators 按备注文字把系统用户昵称匹配进未绑定的 users/cross_users 规则（如备注含「韩总」且存在昵称为韩总的用户）
func (s *PerfService) AutoBindEvaluators() (map[string]int, error) {
	var users []system.SysUser
	if err := global.GVA_DB.Select("id, username, nick_name").Find(&users).Error; err != nil {
		return nil, err
	}
	var evs []perf.TemplateEvaluator
	if err := global.GVA_DB.Where("type IN ?", []string{perf.EvalUsers, perf.EvalCrossUsers}).Find(&evs).Error; err != nil {
		return nil, err
	}
	// 找 Z1 账号（昵称含 Z1 或用户名含 z1）
	var z1ID uint
	for _, u := range users {
		if strings.Contains(u.NickName, "Z1") || strings.Contains(strings.ToLower(u.Username), "z1") {
			z1ID = u.ID
			break
		}
	}
	bound, skipped := 0, 0
	for _, ev := range evs {
		if len(parseRefIDs(ev.RefIDs)) > 0 {
			skipped++
			continue
		}
		var matched []uint
		for _, u := range users {
			name := u.NickName
			if name == "" {
				name = u.Username
			}
			if name != "" && ev.Note != "" && strings.Contains(ev.Note, name) {
				matched = append(matched, u.ID)
			}
		}
		if len(matched) == 0 {
			skipped++
			continue
		}
		b, _ := json.Marshal(matched)
		if err := global.GVA_DB.Model(&perf.TemplateEvaluator{}).Where("id = ?", ev.ID).Update("ref_ids", string(b)).Error; err != nil {
			return nil, err
		}
		bound++
	}
	// 第二遍：修正历史种子里把「总部核评」误标为 data_z1 的评分人规则（非数据项的 data_z1 改绑 Z1 账号），
	// 以及备注里写明直属上级姓名的 superior_role 规则（按昵称改绑具体人）
	var evs2 []perf.TemplateEvaluator
	global.GVA_DB.Where("type IN ?", []string{perf.EvalDataZ1, perf.EvalSuperiorRole}).Find(&evs2)
	fixed := 0
	for _, ev := range evs2 {
		if len(parseRefIDs(ev.RefIDs)) > 0 {
			continue
		}
		var item perf.TemplateItem
		if global.GVA_DB.First(&item, ev.ItemID).Error != nil {
			continue
		}
		if ev.Type == perf.EvalDataZ1 {
			if item.ScoreMode == perf.ModeDataTier || z1ID == 0 {
				continue
			}
			b, _ := json.Marshal([]uint{z1ID})
			if err := global.GVA_DB.Model(&perf.TemplateEvaluator{}).Where("id = ?", ev.ID).Updates(map[string]interface{}{"type": perf.EvalUsers, "ref_ids": string(b)}).Error; err == nil {
				fixed++
			}
			continue
		}
		// superior_role：备注含用户昵称时改绑该用户
		var matched []uint
		for _, u := range users {
			name := u.NickName
			if name == "" {
				name = u.Username
			}
			if name != "" && ev.Note != "" && strings.Contains(ev.Note, name) {
				matched = append(matched, u.ID)
			}
		}
		if len(matched) == 0 {
			continue
		}
		b, _ := json.Marshal(matched)
		if err := global.GVA_DB.Model(&perf.TemplateEvaluator{}).Where("id = ?", ev.ID).Updates(map[string]interface{}{"type": perf.EvalUsers, "ref_ids": string(b)}).Error; err == nil {
			fixed++
		}
	}
	return map[string]int{"bound": bound, "skipped": skipped, "fixed": fixed}, nil
}


// ---------- 复制上期与删除草稿 ----------

// CopyPeriod 复制周期：同项目新建一期，参评名单与数据档位配置一并复制（实际值/得分清零，Z1 剔除不参评的人即可）
func (s *PerfService) CopyPeriod(sourceID uint, newMonth, newName string) (perf.Period, error) {
	var src perf.Period
	if err := global.GVA_DB.First(&src, sourceID).Error; err != nil {
		return perf.Period{}, err
	}
	month := newMonth
	if month == "" {
		t, err := time.Parse("2006-01", src.YearMonth)
		if err != nil {
			return perf.Period{}, errors.New("源周期月份格式不正确")
		}
		month = t.AddDate(0, 1, 0).Format("2006-01")
	}
	name := newName
	if name == "" {
		var proj perf.Project
		_ = global.GVA_DB.First(&proj, src.ProjectID).Error
		t, _ := time.Parse("2006-01", month)
		name = fmt.Sprintf("%s%d年%d月考核", strings.TrimSuffix(proj.Name, "项目"), t.Year(), int(t.Month()))
	}
	np := perf.Period{ProjectID: src.ProjectID, YearMonth: month, Name: name, Status: 0}
	if err := global.GVA_DB.Create(&np).Error; err != nil {
		return perf.Period{}, err
	}
	var parts []perf.PeriodParticipant
	global.GVA_DB.Where("period_id = ?", src.ID).Find(&parts)
	for _, p := range parts {
		_ = global.GVA_DB.Create(&perf.PeriodParticipant{PeriodID: np.ID, ProjectID: p.ProjectID, UserID: p.UserID, TemplateID: p.TemplateID}).Error
	}
	var datas []perf.PeriodData
	global.GVA_DB.Where("period_id = ?", src.ID).Find(&datas)
	for _, d := range datas {
		_ = global.GVA_DB.Create(&perf.PeriodData{PeriodID: np.ID, MetricID: d.MetricID, Tiers: d.Tiers}).Error
	}
	return np, nil
}

// DeletePeriod 删除未公布的周期（状态<4），连带名单/任务/评分/周期数据/结果
func (s *PerfService) DeletePeriod(periodID uint) error {
	var p perf.Period
	if err := global.GVA_DB.First(&p, periodID).Error; err != nil {
		return err
	}
	if p.Status >= 4 {
		return errors.New("已公布/已关闭的周期不能删除")
	}
	db := global.GVA_DB
	var assignIDs []uint
	db.Model(&perf.Assignment{}).Where("period_id = ?", periodID).Pluck("id", &assignIDs)
	if len(assignIDs) > 0 {
		db.Where("assignment_id IN ?", assignIDs).Delete(&perf.Score{})
	}
	db.Where("period_id = ?", periodID).Delete(&perf.Assignment{})
	db.Where("period_id = ?", periodID).Delete(&perf.PeriodParticipant{})
	db.Where("period_id = ?", periodID).Delete(&perf.PeriodData{})
	db.Where("period_id = ?", periodID).Delete(&perf.Evaluation{})
	return db.Delete(&p).Error
}

// ---------- 测试数据一键填充/清除（仅人事管理员，周期须为评分中） ----------

// FillTestData 为周期内所有未提交的评分任务填充测试分数（满分，个别按任务ID小幅扣减），
// 并为尚未录入的共享指标填入中间档实际值；已由真人提交/录入的不动。
func (s *PerfService) FillTestData(operatorID, periodID uint) (map[string]int, error) {
	if !IsPrivilegedViewer(operatorID) {
		return nil, errors.New("仅人事管理员可填充测试数据")
	}
	var period perf.Period
	if err := global.GVA_DB.First(&period, periodID).Error; err != nil {
		return nil, err
	}
	if period.Status != 1 {
		return nil, errors.New("仅评分中状态的周期可填充测试数据")
	}
	stats := map[string]int{"filledAssignments": 0, "skippedAssignments": 0, "filledMetrics": 0}
	var asgs []perf.Assignment
	if err := global.GVA_DB.Where("period_id = ?", periodID).Find(&asgs).Error; err != nil {
		return nil, err
	}
	now := time.Now()
	err := global.GVA_DB.Transaction(func(tx *gorm.DB) error {
		for _, a := range asgs {
			if a.Status == 1 {
				stats["skippedAssignments"]++
				continue
			}
			var item perf.TemplateItem
			if err := tx.First(&item, a.ItemID).Error; err != nil {
				return err
			}
			scoreVal := 0.0
			if item.MaxScore > 0 {
				scoreVal = item.MaxScore
				switch {
				case a.ID%7 == 0:
					scoreVal -= 1
				case a.ID%3 == 0:
					scoreVal -= 0.5
				}
				if scoreVal < 0 {
					scoreVal = 0
				}
			}
			const testComment = "测试数据（一键填充）"
			var sc perf.Score
			err := tx.Where("assignment_id = ?", a.ID).First(&sc).Error
			if err == gorm.ErrRecordNotFound {
				// 清掉可能残留的软删行，避免唯一索引冲突
				tx.Unscoped().Where("assignment_id = ?", a.ID).Delete(&perf.Score{})
				sc = perf.Score{AssignmentID: a.ID, EvaluatorID: a.EvaluatorID, Score: scoreVal, Comment: testComment}
				if err := tx.Create(&sc).Error; err != nil {
					return err
				}
			} else if err != nil {
				return err
			} else {
				if err := tx.Model(&sc).Updates(map[string]interface{}{"score": scoreVal, "comment": testComment}).Error; err != nil {
					return err
				}
			}
			if err := tx.Model(&perf.Assignment{}).Where("id = ?", a.ID).Updates(map[string]interface{}{"status": 1, "submitted_at": now}).Error; err != nil {
				return err
			}
			stats["filledAssignments"]++
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	// 共享指标：未录入（无备注）的填中间档实际值；已有录入备注的不动
	var metrics []perf.Metric
	global.GVA_DB.Where("project_id = ?", period.ProjectID).Order("sort").Find(&metrics)
	for _, m := range metrics {
		var d perf.PeriodData
		derr := global.GVA_DB.Where("period_id = ? AND metric_id = ?", periodID, m.ID).First(&d).Error
		if derr == nil && d.Remark != "" {
			continue
		}
		tiersJSON := m.DefaultTiers
		if derr == nil && d.Tiers != "" {
			tiersJSON = d.Tiers
		}
		var tiers []Tier
		if json.Unmarshal([]byte(tiersJSON), &tiers) != nil || len(tiers) == 0 {
			continue
		}
		mid := tiers[len(tiers)/2]
		if _, err := s.SavePeriodData(operatorID, periodID, m.ID, mid.Min, tiersJSON, ""); err == nil {
			stats["filledMetrics"]++
			// 带配套子指标的（如 GLC 库存目标）：把子指标填到中间档要求的下限，保证双条件达标
			if m.SubMetricID > 0 && mid.SubMin != nil {
				var sd perf.PeriodData
				serr := global.GVA_DB.Where("period_id = ? AND metric_id = ?", periodID, m.SubMetricID).First(&sd).Error
				if serr != nil || sd.Remark == "" {
					_, _ = s.SavePeriodData(operatorID, periodID, m.SubMetricID, *mid.SubMin, "", "")
				}
			}
		}
	}
	return stats, nil
}

// ClearTestData 清除周期内全部已提交评分与周期数据，回到刚展开状态（周期须为评分中）。
func (s *PerfService) ClearTestData(operatorID, periodID uint) (map[string]int, error) {
	if !IsPrivilegedViewer(operatorID) {
		return nil, errors.New("仅人事管理员可清除测试数据")
	}
	var period perf.Period
	if err := global.GVA_DB.First(&period, periodID).Error; err != nil {
		return nil, err
	}
	if period.Status != 1 {
		return nil, errors.New("仅评分中状态的周期可清除（已停止打分/已公布的周期请走删除）")
	}
	stats := map[string]int{"clearedScores": 0, "clearedData": 0}
	err := global.GVA_DB.Transaction(func(tx *gorm.DB) error {
		var assignIDs []uint
		tx.Model(&perf.Assignment{}).Where("period_id = ?", periodID).Pluck("id", &assignIDs)
		if len(assignIDs) > 0 {
			// 必须硬删：Score 对 assignment_id 有唯一索引，软删残行会挡住清除后的再次填充
			res := tx.Unscoped().Where("assignment_id IN ?", assignIDs).Delete(&perf.Score{})
			stats["clearedScores"] = int(res.RowsAffected)
			if err := tx.Model(&perf.Assignment{}).Where("period_id = ?", periodID).Updates(map[string]interface{}{"status": 0, "submitted_at": nil}).Error; err != nil {
				return err
			}
		}
		res := tx.Where("period_id = ?", periodID).Delete(&perf.PeriodData{})
		stats["clearedData"] = int(res.RowsAffected)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return stats, nil
}
