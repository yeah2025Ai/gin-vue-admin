package initialize

import (
	_ "embed"
	"encoding/json"

	"github.com/flipped-aurora/gin-vue-admin/server/global"
	"github.com/flipped-aurora/gin-vue-admin/server/model/perf"
	"github.com/flipped-aurora/gin-vue-admin/server/model/system"
	"go.uber.org/zap"
)

//go:embed perf_seed_huaxing.json
var perfSeedHuaxing []byte

//go:embed perf_seed_glc.json
var perfSeedGLC []byte

//go:embed perf_seed_ccb.json
var perfSeedCCB []byte

type seedTier struct {
	Min   float64  `json:"min"`
	Max   *float64 `json:"max"`
	Score float64  `json:"score"`
}

type seedEvaluator struct {
	Type    string `json:"type"`
	RefNote string `json:"refNote"`
}

type seedItem struct {
	Module           string          `json:"module"`
	Name             string          `json:"name"`
	MaxScore         float64         `json:"maxScore"`
	Standard         string          `json:"standard"`
	Mode             string          `json:"mode"`
	Metric           string          `json:"metric"`
	Anonymous        bool            `json:"anonymous"`
	EvidenceRequired bool            `json:"evidenceRequired"`
	MaxEvaluators    int             `json:"maxEvaluators"`
	Tiers            []seedTier      `json:"tiers"`
	Evaluators       []seedEvaluator `json:"evaluators"`
}

type seedMetric struct {
	Project string     `json:"project"`
	Name    string     `json:"name"`
	Unit    string     `json:"unit"`
	Tiers   []seedTier `json:"tiers"`
}

type seedTemplate struct {
	Project  string     `json:"project"`
	Position string     `json:"position"`
	Items    []seedItem `json:"items"`
}

type seedFile struct {
	Projects []struct {
		Code string `json:"code"`
		Name string `json:"name"`
		Sort int    `json:"sort"`
	} `json:"projects"`
	Metrics   []seedMetric   `json:"metrics"`
	Templates []seedTemplate `json:"templates"`
}

// seedPerf 把三家岗位模板种子数据同步进数据库（按业务键对账：项目编码 / 项目+指标名 / 项目+岗位名 / 模板+序号）
// 每次启动都执行：缺失的补建，已有字段按种子更新，支撑种子数据持续修正
func seedPerf() error {
	db := global.GVA_DB
	var sf seedFile
	for i, raw := range [][]byte{perfSeedHuaxing, perfSeedGLC, perfSeedCCB} {
		var part seedFile
		if err := json.Unmarshal(raw, &part); err != nil {
			return err
		}
		if i == 0 {
			sf.Projects = part.Projects
		}
		sf.Metrics = append(sf.Metrics, part.Metrics...)
		sf.Templates = append(sf.Templates, part.Templates...)
	}
	projectIDs := make(map[string]uint)
	for _, p := range sf.Projects {
		proj := perf.Project{Name: p.Name, Code: p.Code, Sort: p.Sort, Status: 1}
		if err := db.Where("code = ?", p.Code).FirstOrCreate(&proj).Error; err != nil {
			return err
		}
		projectIDs[p.Code] = proj.ID
	}
	metricIDs := make(map[string]uint)
	for _, m := range sf.Metrics {
		var tiersJSON string
		if len(m.Tiers) > 0 {
			b, err := json.Marshal(m.Tiers)
			if err != nil {
				return err
			}
			tiersJSON = string(b)
		}
		mt := perf.Metric{ProjectID: projectIDs[m.Project], Name: m.Name, Unit: m.Unit, DefaultTiers: tiersJSON}
		if err := db.Where("project_id = ? AND name = ?", mt.ProjectID, mt.Name).FirstOrCreate(&mt).Error; err != nil {
			return err
		}
		metricIDs[m.Project+"|"+m.Name] = mt.ID
	}
	for ti, t := range sf.Templates {
		tpl := perf.Template{ProjectID: projectIDs[t.Project], PositionName: t.Position, Sort: ti + 1, Status: 1}
		if err := db.Where("project_id = ? AND position_name = ?", tpl.ProjectID, tpl.PositionName).FirstOrCreate(&tpl).Error; err != nil {
			return err
		}
		for ii, it := range t.Items {
			var tierJSON string
			if len(it.Tiers) > 0 {
				b, err := json.Marshal(it.Tiers)
				if err != nil {
					return err
				}
				tierJSON = string(b)
			}
			item := perf.TemplateItem{
				TemplateID:       tpl.ID,
				Module:           it.Module,
				Name:             it.Name,
				MaxScore:         it.MaxScore,
				Standard:         it.Standard,
				ScoreMode:        it.Mode,
				MetricID:         metricIDs[t.Project+"|"+it.Metric],
				Anonymous:        it.Anonymous,
				EvidenceRequired: it.EvidenceRequired,
				TierConfig:       tierJSON,
				MaxEvaluators:    it.MaxEvaluators,
				Sort:             ii + 1,
			}
			var existing perf.TemplateItem
			err := db.Where("template_id = ? AND sort = ?", tpl.ID, ii+1).First(&existing).Error
			if err == nil {
				item.ID = existing.ID
				item.CreatedAt = existing.CreatedAt
				if err := db.Save(&item).Error; err != nil {
					return err
				}
			} else {
				if err := db.Create(&item).Error; err != nil {
					return err
				}
			}
			for _, e := range it.Evaluators {
				ev := perf.TemplateEvaluator{ItemID: item.ID, Type: e.Type, Note: e.RefNote}
				if err := db.Where("item_id = ? AND note = ?", item.ID, e.RefNote).FirstOrCreate(&ev).Error; err != nil {
					return err
				}
			}
		}
	}
	if err := syncPerfApis(); err != nil {
		return err
	}
	return syncPerfMenus()
	global.GVA_LOG.Info("perf seed data synced", zap.Int("templates", len(sf.Templates)))
	return nil
}

// perfAPIList 绩效模块接口清单（同步到 sys_apis 并授权给超级管理员 888）
var perfAPIList = []struct{ Path, Method, Desc string }{
	{"/perf/projects", "GET", "绩效-项目列表"},
	{"/perf/project", "POST", "绩效-新建项目"},
	{"/perf/project", "PUT", "绩效-更新项目"},
	{"/perf/metrics", "GET", "绩效-共享指标列表"},
	{"/perf/templates", "GET", "绩效-模板列表"},
	{"/perf/template", "GET", "绩效-模板详情"},
	{"/perf/templateItem", "POST", "绩效-新建指标项"},
	{"/perf/templateItem", "PUT", "绩效-更新指标项"},
	{"/perf/templateItem", "DELETE", "绩效-删除指标项"},
	{"/perf/periods", "GET", "绩效-周期列表"},
	{"/perf/period", "POST", "绩效-新建周期"},
	{"/perf/period", "PUT", "绩效-更新周期"},
	{"/perf/users", "GET", "绩效-用户列表"},
	{"/perf/participants", "GET", "绩效-参评名单"},
	{"/perf/participants", "POST", "绩效-设置参评名单"},
	{"/perf/expand", "POST", "绩效-展开评分任务"},
	{"/perf/myAssignments", "GET", "绩效-我的待评"},
	{"/perf/score", "POST", "绩效-提交评分"},
	{"/perf/periodData", "GET", "绩效-周期数据"},
	{"/perf/periodData", "POST", "绩效-录入周期数据"},
	{"/perf/closePeriod", "POST", "绩效-关周期汇总"},
	{"/perf/evaluations", "GET", "绩效-周期结果"},
	{"/perf/evaluator", "PUT", "绩效-绑定评分人"},
	{"/perf/autoBindEvaluators", "POST", "绩效-自动绑定评分人"},
	{"/perf/publish", "POST", "绩效-公布周期"},
	{"/perf/myResults", "GET", "绩效-我的结果"},
	{"/perf/evaluationDetail", "GET", "绩效-结果明细"},
	{"/perf/appeal", "POST", "绩效-提交申诉"},
	{"/perf/appeals", "GET", "绩效-申诉列表"},
	{"/perf/appeal", "PUT", "绩效-处理申诉"},
	{"/perf/exportPersonal", "GET", "绩效-导出个人表"},
	{"/perf/exportSummary", "GET", "绩效-导出汇总表"},
}

// perfZ1AuthorityID 人事管理员（Z1）角色ID：与超级管理员一起，是仅有的两个能看匿名评分痕迹的角色
const perfZ1AuthorityID = 1001

// syncPerfApis 把绩效接口写入 sys_apis 并给超级管理员(888)与人事管理员(1001)加 casbin 策略（幂等）
func syncPerfApis() error {
	db := global.GVA_DB
	// 普通用户(8888)只授予评分动作接口（我的待评/提交评分），保证全员能交分但看不到管理接口
	taskAPIs := []struct{ Path, Method string }{{"/perf/myAssignments", "GET"}, {"/perf/score", "POST"}}
	for _, a := range taskAPIs {
		var cnt int64
		db.Table("casbin_rule").Where("ptype = ? AND v0 = ? AND v1 = ? AND v2 = ?", "p", "8888", a.Path, a.Method).Count(&cnt)
		if cnt == 0 {
			if err := db.Table("casbin_rule").Create(map[string]interface{}{
				"ptype": "p", "v0": "8888", "v1": a.Path, "v2": a.Method,
			}).Error; err != nil {
				return err
			}
		}
	}
	for _, a := range perfAPIList {
		api := system.SysApi{Path: a.Path, Method: a.Method, ApiGroup: "绩效考核", Description: a.Desc}
		if err := db.Where("path = ? AND method = ?", a.Path, a.Method).FirstOrCreate(&api).Error; err != nil {
			return err
		}
		rule := map[string]interface{}{"ptype": "p", "v0": "888", "v1": a.Path, "v2": a.Method}
		var cnt int64
		db.Table("casbin_rule").Where("ptype = ? AND v0 = ? AND v1 = ? AND v2 = ?", "p", "888", a.Path, a.Method).Count(&cnt)
		if cnt == 0 {
			if err := db.Table("casbin_rule").Create(rule).Error; err != nil {
				return err
			}
		}
	}
	return nil
}

// syncPerfMenus 注册绩效前端菜单并授权给超级管理员与人事管理员（幂等）；同时确保人事管理员角色存在
func syncPerfMenus() error {
	db := global.GVA_DB
	zero := uint(0)
	z1 := system.SysAuthority{AuthorityId: perfZ1AuthorityID, AuthorityName: "人事管理员", ParentId: &zero, DefaultRouter: "dashboard"}
	if err := db.Where("authority_id = ?", perfZ1AuthorityID).FirstOrCreate(&z1).Error; err != nil {
		return err
	}
	menus := []system.SysBaseMenu{
		{Path: "perfTemplate", Name: "perfTemplate", Component: "view/perf/template.vue", Sort: 90, Meta: system.Meta{Title: "绩效模板", Icon: "document"}},
		{Path: "perfPeriod", Name: "perfPeriod", Component: "view/perf/period.vue", Sort: 91, Meta: system.Meta{Title: "考核周期", Icon: "calendar"}},
		{Path: "perfMyTasks", Name: "perfMyTasks", Component: "view/perf/myTasks.vue", Sort: 92, Meta: system.Meta{Title: "我的待评", Icon: "edit-pen"}},
	}
	for _, m := range menus {
		menu := m
		if err := db.Where("name = ?", menu.Name).FirstOrCreate(&menu).Error; err != nil {
			return err
		}
		if menu.Name == "perfMyTasks" {
			// 我的待评菜单同时授予普通用户(8888)，全员可见
			var cnt int64
			db.Table("sys_authority_menus").Where("sys_authority_authority_id = ? AND sys_base_menu_id = ?", 8888, menu.ID).Count(&cnt)
			if cnt == 0 {
				if err := db.Table("sys_authority_menus").Create(map[string]interface{}{
					"sys_authority_authority_id": 8888,
					"sys_base_menu_id":           menu.ID,
				}).Error; err != nil {
					return err
				}
			}
		}
		for _, roleID := range []uint{888, perfZ1AuthorityID} {
			var cnt int64
			db.Table("sys_authority_menus").Where("sys_authority_authority_id = ? AND sys_base_menu_id = ?", roleID, menu.ID).Count(&cnt)
			if cnt == 0 {
				if err := db.Table("sys_authority_menus").Create(map[string]interface{}{
					"sys_authority_authority_id": roleID,
					"sys_base_menu_id":           menu.ID,
				}).Error; err != nil {
					return err
				}
			}
		}
	}
	return nil
}
