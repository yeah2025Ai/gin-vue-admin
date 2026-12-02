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

// perfAPIList 绩效模块接口清单（同步到 sys_apis 并授权给人事管理员 1001）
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

// perfZ1AuthorityID 人事管理员（Z1）角色ID：唯一能看绩效结果/匿名痕迹、能导出的角色（admin 账号自动挂此角色）
const perfZ1AuthorityID = 1001

// syncPerfApis 把绩效接口写入 sys_apis 并授权（幂等，含历史错误授权的清理）
// 权限模型（2026-12-02 用户确认）：本部署 888=普通用户（全体员工）、1001=人事管理员 Z1。
// 全部绩效接口只授 1001；普通用户(888)与子角色(8881)只授交分接口；admin 账号在菜单同步时自动挂 1001 角色。
func syncPerfApis() error {
	db := global.GVA_DB
	taskAPIs := []struct{ Path, Method string }{{"/perf/myAssignments", "GET"}, {"/perf/score", "POST"}}
	// 清理：删除不存在的 8888 角色的全部绩效授权
	if err := db.Exec("DELETE FROM casbin_rule WHERE ptype = 'p' AND v0 = '8888' AND v1 LIKE '/perf/%'").Error; err != nil {
		return err
	}
	// 清理：普通用户(888)只保留交分接口，其余绩效授权全部收回
	if err := db.Exec("DELETE FROM casbin_rule WHERE ptype = 'p' AND v0 = '888' AND v1 LIKE '/perf/%' AND NOT ((v1 = '/perf/myAssignments' AND v2 = 'GET') OR (v1 = '/perf/score' AND v2 = 'POST'))").Error; err != nil {
		return err
	}
	grant := func(roleID, path, method string) error {
		var cnt int64
		db.Table("casbin_rule").Where("ptype = ? AND v0 = ? AND v1 = ? AND v2 = ?", "p", roleID, path, method).Count(&cnt)
		if cnt == 0 {
			return db.Table("casbin_rule").Create(map[string]interface{}{
				"ptype": "p", "v0": roleID, "v1": path, "v2": method,
			}).Error
		}
		return nil
	}
	for _, a := range taskAPIs {
		for _, role := range []string{"888", "8881"} {
			if err := grant(role, a.Path, a.Method); err != nil {
				return err
			}
		}
	}
	for _, a := range perfAPIList {
		api := system.SysApi{Path: a.Path, Method: a.Method, ApiGroup: "绩效考核", Description: a.Desc}
		if err := db.Where("path = ? AND method = ?", a.Path, a.Method).FirstOrCreate(&api).Error; err != nil {
			return err
		}
		if err := grant("1001", a.Path, a.Method); err != nil {
			return err
		}
	}
	// 把 888 的全部 casbin 策略镜像给 1001：人事管理员是管理员级角色，缺平台基础接口（如用户信息/菜单）
	// 会导致登录与角色切换被拦（“不存在可以登陆的首页”）
	type apiRule struct{ V1, V2 string }
	var baseRules []apiRule
	db.Table("casbin_rule").Select("v1, v2").Where("ptype = 'p' AND v0 = '888'").Scan(&baseRules)
	for _, r := range baseRules {
		if err := grant("1001", r.V1, r.V2); err != nil {
			return err
		}
	}
	return nil
}

// syncPerfMenus 注册绩效前端菜单并授权（幂等，含清理）；同时确保人事管理员角色存在，并把 admin 账号挂到该角色
func syncPerfMenus() error {
	db := global.GVA_DB
	zero := uint(0)
	z1 := system.SysAuthority{AuthorityId: perfZ1AuthorityID, AuthorityName: "人事管理员", ParentId: &zero, DefaultRouter: "dashboard"}
	if err := db.Where("authority_id = ?", perfZ1AuthorityID).FirstOrCreate(&z1).Error; err != nil {
		return err
	}
	// admin 账号（ID 1）角色修复与挂载：主角色恢复为普通用户(888，本部署中 admin 靠它持有系统权限)，
	// 清理误挂的子角色(8881)/测试角色(9528)，仅保留 888 与人事管理员(1001)
	if err := db.Exec("UPDATE sys_users SET authority_id = 888 WHERE id = 1 AND authority_id <> 888").Error; err != nil {
		return err
	}
	if err := db.Exec("DELETE FROM sys_user_authority WHERE sys_user_id = 1 AND sys_authority_authority_id NOT IN (888, ?)", perfZ1AuthorityID).Error; err != nil {
		return err
	}
	var linkCnt int64
	db.Table("sys_user_authority").Where("sys_user_id = ? AND sys_authority_authority_id = ?", 1, perfZ1AuthorityID).Count(&linkCnt)
	if linkCnt == 0 {
		if err := db.Table("sys_user_authority").Create(map[string]interface{}{
			"sys_user_id": 1, "sys_authority_authority_id": perfZ1AuthorityID,
		}).Error; err != nil {
			return err
		}
	}
	menus := []system.SysBaseMenu{
		{Path: "perfTemplate", Name: "perfTemplate", Component: "view/perf/template.vue", Sort: 90, Meta: system.Meta{Title: "绩效模板", Icon: "document"}},
		{Path: "perfPeriod", Name: "perfPeriod", Component: "view/perf/period.vue", Sort: 91, Meta: system.Meta{Title: "考核周期", Icon: "calendar"}},
		{Path: "perfMyTasks", Name: "perfMyTasks", Component: "view/perf/myTasks.vue", Sort: 92, Meta: system.Meta{Title: "我的待评", Icon: "edit-pen"}},
	}
	grantMenu := func(roleID, menuID uint) error {
		var cnt int64
		db.Table("sys_authority_menus").Where("sys_authority_authority_id = ? AND sys_base_menu_id = ?", roleID, menuID).Count(&cnt)
		if cnt == 0 {
			return db.Table("sys_authority_menus").Create(map[string]interface{}{
				"sys_authority_authority_id": roleID,
				"sys_base_menu_id":           menuID,
			}).Error
		}
		return nil
	}
	// 人事管理员需要仪表盘作为默认路由落点，否则角色切换会报“找不到默认路由”
	var dash system.SysBaseMenu
	if err := db.Where("name = ?", "dashboard").First(&dash).Error; err == nil {
		var dcnt int64
		db.Table("sys_authority_menus").Where("sys_authority_authority_id = ? AND sys_base_menu_id = ?", perfZ1AuthorityID, dash.ID).Count(&dcnt)
		if dcnt == 0 {
			if err := db.Table("sys_authority_menus").Create(map[string]interface{}{
				"sys_authority_authority_id": perfZ1AuthorityID,
				"sys_base_menu_id":           dash.ID,
			}).Error; err != nil {
				return err
			}
		}
	}
	for _, m := range menus {
		menu := m
		if err := db.Where("name = ?", menu.Name).FirstOrCreate(&menu).Error; err != nil {
			return err
		}
		// 清理幻影角色 8888 的菜单授权
		if err := db.Exec("DELETE FROM sys_authority_menus WHERE sys_authority_authority_id = 8888 AND sys_base_menu_id = ?", menu.ID).Error; err != nil {
			return err
		}
		if menu.Name == "perfMyTasks" {
			// 我的待评：全体员工（普通用户 888 / 子角色 8881）+ 人事管理员
			for _, roleID := range []uint{888, 8881, perfZ1AuthorityID} {
				if err := grantMenu(roleID, menu.ID); err != nil {
					return err
				}
			}
			continue
		}
		// 管理菜单（模板/周期）：仅人事管理员；收回普通用户(888)的历史误授
		if err := db.Exec("DELETE FROM sys_authority_menus WHERE sys_authority_authority_id = 888 AND sys_base_menu_id = ?", menu.ID).Error; err != nil {
			return err
		}
		if err := grantMenu(perfZ1AuthorityID, menu.ID); err != nil {
			return err
		}
	}
	// 菜单关联整体修复（自愈）：888 恢复为“全部菜单减去绩效管理两页”（与系统种子口径一致，admin 靠此操作系统菜单，
	// 曾被清空导致角色管理/用户管理 404）；1001 授予全部菜单，保证其默认路由 dashboard 可落地、绩效菜单齐全
	var allMenus []system.SysBaseMenu
	if err := db.Find(&allMenus).Error; err == nil {
		var menus888 []system.SysBaseMenu
		for _, mm := range allMenus {
			if mm.Name == "perfTemplate" || mm.Name == "perfPeriod" {
				continue
			}
			menus888 = append(menus888, mm)
		}
		var auth888 system.SysAuthority
		if err := db.Where("authority_id = ?", 888).First(&auth888).Error; err == nil {
			_ = db.Model(&auth888).Association("SysBaseMenus").Replace(menus888)
		}
		var authZ1 system.SysAuthority
		if err := db.Where("authority_id = ?", perfZ1AuthorityID).First(&authZ1).Error; err == nil {
			_ = db.Model(&authZ1).Association("SysBaseMenus").Replace(allMenus)
		}
	}
	return nil
}
