package initialize

import (
	_ "embed"
	"encoding/json"
	"strings"

	"github.com/flipped-aurora/gin-vue-admin/server/global"
	"github.com/flipped-aurora/gin-vue-admin/server/model/perf"
	"github.com/flipped-aurora/gin-vue-admin/server/model/system"
	perfsvc "github.com/flipped-aurora/gin-vue-admin/server/service/perf"
	"github.com/flipped-aurora/gin-vue-admin/server/utils"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

//go:embed perf_seed_huaxing.json
var perfSeedHuaxing []byte

//go:embed perf_seed_glc.json
var perfSeedGLC []byte

//go:embed perf_seed_ccb.json
var perfSeedCCB []byte

//go:embed perf_seed_hq.json
var perfSeedHQ []byte

type seedTier struct {
	Min    float64  `json:"min"`
	Max    *float64 `json:"max"`
	Score  float64  `json:"score"`
	SubMin *float64 `json:"subMin,omitempty"`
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
	for i, raw := range [][]byte{perfSeedHuaxing, perfSeedGLC, perfSeedCCB, perfSeedHQ} {
		var part seedFile
		if err := json.Unmarshal(raw, &part); err != nil {
			return err
		}
		_ = i
		sf.Projects = append(sf.Projects, part.Projects...)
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
	// 单位修正（2026-12-03）：华兴指标档位数值以吨计，早期种子误写「万吨」，统一改为「吨」
	_ = db.Model(&perf.Metric{}).Where("unit = ?", "万吨").Update("unit", "吨").Error
	for ti, t := range sf.Templates {
		tpl := perf.Template{ProjectID: projectIDs[t.Project], PositionName: t.Position, Sort: ti + 1, Status: 1}
		if err := db.Where("project_id = ? AND position_name = ?", tpl.ProjectID, tpl.PositionName).FirstOrCreate(&tpl).Error; err != nil {
			return err
		}
		// 题目仅在模板尚无任何题目时首次导入；之后以人事管理员在界面上的增删改为准，
		// 避免每月调整评分标准后被种子在重启时覆盖/复活（2026-12-03 改）
		var existItemCount int64
		if err := db.Model(&perf.TemplateItem{}).Where("template_id = ?", tpl.ID).Count(&existItemCount).Error; err != nil {
			return err
		}
		if existItemCount > 0 {
			continue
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
	if err := syncPerfMenus(); err != nil {
		return err
	}
	if err := syncPerfRoster(); err != nil {
		return err
	}
	if err := syncDecemberPeriods(); err != nil {
		return err
	}
	if err := fixGLCInventory(); err != nil {
		return err
	}
	// 为评分中的周期补齐缺失的评分任务（如 superior_role 按岗位解析出上级后新增的任务）；失败只记日志不阻断启动
	if n, err := (&perfsvc.PerfService{}).SupplementScoringPeriods(); err != nil {
		global.GVA_LOG.Error("perf: 补齐评分任务失败", zap.Error(err))
	} else if n > 0 {
		global.GVA_LOG.Info("perf: 已为评分中周期补齐缺失的评分任务", zap.Int("created", n))
	}
	if err := fixEvaluatorBindings(); err != nil {
		return err
	}
	return applyConfirmedBindings()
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
	{"/perf/period", "DELETE", "绩效-删除周期（仅草稿）"},
	{"/perf/copyPeriod", "POST", "绩效-复制上期周期"},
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
	{"/perf/adjustScore", "POST", "绩效-调整分数"},
	{"/perf/fillTestData", "POST", "绩效-填充测试数据"},
	{"/perf/clearTestData", "POST", "绩效-清除测试数据"},
	{"/perf/appeal", "POST", "绩效-提交申诉"},
	{"/perf/appeals", "GET", "绩效-申诉列表"},
	{"/perf/appeal", "PUT", "绩效-处理申诉"},
	{"/perf/exportPersonal", "GET", "绩效-导出个人表"},
	{"/perf/exportSummary", "GET", "绩效-导出汇总表"},
	{"/perf/exportUsers", "GET", "绩效-导出用户名单"},
	{"/perf/standards", "GET", "绩效-岗位评分标准"},
	{"/perf/templateReminder", "POST", "绩效-提醒岗位人员"},
}

// perfZ1AuthorityID 人事管理员（Z1）角色ID：唯一能看绩效结果/匿名痕迹、能导出的角色（admin 账号自动挂此角色）
const perfZ1AuthorityID = 1001

// syncPerfApis 把绩效接口写入 sys_apis 并授权（幂等，含历史错误授权的清理）
// 权限模型（2026-12-02 用户确认）：本部署 888=普通用户（全体员工）、1001=人事管理员 Z1。
// 全部绩效接口只授 1001；普通用户(888)与子角色(8881)只授交分接口；admin 账号在菜单同步时自动挂 1001 角色。
func syncPerfApis() error {
	db := global.GVA_DB
	taskAPIs := []struct{ Path, Method string }{{"/perf/myAssignments", "GET"}, {"/perf/score", "POST"}, {"/perf/standards", "GET"}}
	// 清理：删除不存在的 8888 角色的全部绩效授权
	if err := db.Exec("DELETE FROM casbin_rule WHERE ptype = 'p' AND v0 = '8888' AND v1 LIKE '/perf/%'").Error; err != nil {
		return err
	}
	// 清理：普通用户(888)只保留交分接口，其余绩效授权全部收回
	if err := db.Exec("DELETE FROM casbin_rule WHERE ptype = 'p' AND v0 = '888' AND v1 LIKE '/perf/%' AND NOT ((v1 = '/perf/myAssignments' AND v2 = 'GET') OR (v1 = '/perf/score' AND v2 = 'POST') OR (v1 = '/perf/standards' AND v2 = 'GET'))").Error; err != nil {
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
		for _, role := range []string{"888", "8881", "1122"} {
			if err := grant(role, a.Path, a.Method); err != nil {
				return err
			}
		}
	}
	// HX(1122) 是用户自建的评分人员角色（韩总/孙总/矿长/员工甲乙等 6 人仅挂此角色）：
	// 除交分接口外，只补登录后必需的平台基础接口（取菜单/个人信息/退出/改密），不给任何管理接口
	hxBasics := []struct{ Path, Method string }{
		{"/menu/getMenu", "POST"}, {"/user/getUserInfo", "GET"},
		{"/jwt/jsonInBlacklist", "POST"}, {"/user/changePassword", "POST"},
	}
	for _, a := range hxBasics {
		if err := grant("1122", a.Path, a.Method); err != nil {
			return err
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
	return nil
}

// syncPerfMenus 注册绩效前端菜单并授权（幂等，含清理）；同时确保人事管理员角色存在，并把 admin 账号挂到该角色
func syncPerfMenus() error {
	db := global.GVA_DB
	zero := uint(0)
	z1 := system.SysAuthority{AuthorityId: perfZ1AuthorityID, AuthorityName: "人事管理员", ParentId: &zero, DefaultRouter: "perfPeriod"}
	if err := db.Where("authority_id = ?", perfZ1AuthorityID).FirstOrCreate(&z1).Error; err != nil {
		return err
	}
	// 根因修复：1001 的默认路由必须是它实际拥有的路由。之前写死 "dashboard" 但未授仪表盘菜单，
	// 切角色时报“找不到默认路由”，且 admin 锁在 1001 上后登录直接报“不存在可以登陆的首页”
	if err := db.Model(&system.SysAuthority{}).Where("authority_id = ?", perfZ1AuthorityID).Update("default_router", "perfPeriod").Error; err != nil {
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
			// 我的待评：全体员工（普通用户 888 / 子角色 8881）+ 人事管理员 + HX 评分人员(1122)
			for _, roleID := range []uint{888, 8881, perfZ1AuthorityID, 1122} {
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
	// 菜单关联自愈：888 恢复为“全部菜单减去绩效管理两页”（与系统种子口径一致，admin 靠此操作系统菜单，
	// 曾被清空导致角色管理/用户管理 404）。注意：1001 只授绩效菜单 + 仪表盘，不批量授系统管理菜单，
	// 否则挂着 1001 的 z1renshi 也会拿到系统管理权限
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
		// 收紧 1001 的菜单（收回 push12 临时授的全部菜单）：只保留仪表盘 + 绩效模板 + 考核周期 + 我的待评
		var menus1001 []system.SysBaseMenu
		for _, mm := range allMenus {
			if mm.Name == "dashboard" || mm.Name == "perfTemplate" || mm.Name == "perfPeriod" || mm.Name == "perfMyTasks" {
				menus1001 = append(menus1001, mm)
			}
		}
		var authZ1 system.SysAuthority
		if err := db.Where("authority_id = ?", perfZ1AuthorityID).First(&authZ1).Error; err == nil {
			_ = db.Model(&authZ1).Association("SysBaseMenus").Replace(menus1001)
		}
	}
	return nil
}

// perfRosterUsers 人员花名册（用户 2026-12-02 提供）：真实人员账号，密码统一 123456。
// 孙总/韩总沿用既有 sunzong/hanzong 账号（已绑定为总部双评 A2/B3），不在此重复注册。
// 齐宪杰只用 HX 角色（要参与办公楼新岗位「人事专员」的评分）；人事管理员(1001)仍由既有 z1renshi 账号担任。
var perfRosterUsers = []struct {
	Username, Nick string
	Authority      uint
}{
	{"liuzong", "刘总", 1122}, {"aone", "Aone", 1122}, {"zhouwenjie", "周文杰", 1122},
	{"qixianjie", "齐宪杰", 1122}, {"xianghao", "向浩", 1122},
	{"caoquanwei", "曹全伟", 1122}, {"zhangrongyang", "张荣扬", 1122}, {"chenchaogen", "陈朝根", 1122},
	{"penghuahu", "彭化虎", 1122}, {"xulingxue", "许令学", 1122}, {"xumingdong", "徐明东", 1122},
	{"yuandehong", "袁德红", 1122}, {"weiyongfeng", "魏永峰", 1122}, {"suwenyuan", "苏文元", 1122}, {"chenyao", "陈瑶", 1122},
	{"liangchangfu", "梁昌付", 1122}, {"wuzhenbao", "武振宝", 1122}, {"liweican", "李为灿", 1122},
	{"caizimeng", "蔡自猛", 1122}, {"renyubing", "任育兵", 1122}, {"zhangshuying", "张树营", 1122},
	{"zhangzike", "张子柯", 1122}, {"yangjinyu", "杨金玉", 1122},
	{"zhuguangbing", "朱广兵", 1122}, {"mouchaoyun", "牟朝云", 1122}, {"wangjiansheng", "王建生", 1122},
	{"yedaobao", "叶道报", 1122}, {"tianjun", "田俊", 1122}, {"songcongrong", "宋从容", 1122},
}

// perfOldTestUsernames 上一批岗位测试账号（hx_/glc_/ccb_ 前缀），花名册注册后删除
var perfOldTestUsernames = []string{
	"hx_xmjl", "hx_kz", "hx_pbkj", "hx_bpg", "hx_jxgl", "hx_jxg", "hx_kgy", "hx_scx",
	"glc_xmjl", "glc_kz", "glc_pbkj", "glc_jxgl", "glc_scx",
	"ccb_zz", "ccb_bsg", "ccb_syszr", "ccb_qxg", "ccb_dg", "ccb_scx", "ccb_pbkj",
	// 早期测试账号（用户 2026-12-02 指示删除；z1renshi 保留，不在此列）
	"kuangzhang", "yuangongjia", "yuangongyi", "a303176530",
}

// syncPerfRoster 启动时：注册花名册真实账号（幂等，已存在不覆盖），并删除上一批岗位测试账号
func syncPerfRoster() error {
	db := global.GVA_DB
	for _, un := range perfOldTestUsernames {
		var u system.SysUser
		if err := db.Where("username = ?", un).First(&u).Error; err == nil {
			db.Exec("DELETE FROM sys_user_authority WHERE sys_user_id = ?", u.ID)
			db.Exec("DELETE FROM sys_users WHERE id = ?", u.ID)
		}
	}
	for _, ru := range perfRosterUsers {
		user := system.SysUser{
			UUID: uuid.New(), Username: ru.Username, NickName: ru.Nick,
			Password: utils.BcryptHash("123456"), AuthorityId: ru.Authority, Enable: 1,
		}
		if err := db.Where("username = ?", ru.Username).FirstOrCreate(&user).Error; err != nil {
			return err
		}
		if ru.Authority != perfZ1AuthorityID {
			// 纠正早期误授：非人事管理员的花名册账号不得持有 1001（如齐宪杰曾误挂）
			db.Exec("DELETE FROM sys_user_authority WHERE sys_user_id = ? AND sys_authority_authority_id = ?", user.ID, perfZ1AuthorityID)
			db.Model(&system.SysUser{}).Where("id = ? AND authority_id = ?", user.ID, perfZ1AuthorityID).Update("authority_id", ru.Authority)
		}
		for _, authID := range []uint{ru.Authority, 1122} {
			var cnt int64
			db.Table("sys_user_authority").Where("sys_user_id = ? AND sys_authority_authority_id = ?", user.ID, authID).Count(&cnt)
			if cnt == 0 {
				if err := db.Table("sys_user_authority").Create(map[string]interface{}{
					"sys_user_id": user.ID, "sys_authority_authority_id": authID,
				}).Error; err != nil {
					return err
				}
			}
		}
	}
	return nil
}

// perfDecemberSpec 2026-12 各项目参评名单（用户 2026-12-02 指示脚本注入）：用户名 -> 岗位模板名
var perfDecemberSpec = []struct {
	ProjectCode, PeriodName string
	Members                 [][2]string
}{
	{"HUAXING", "华兴矿业2026年12月考核", [][2]string{
		{"caoquanwei", "项目经理"}, {"zhangrongyang", "矿长"}, {"chenyao", "磅房会计"}, {"chenchaogen", "爆破工"},
		{"penghuahu", "机械管理员"}, {"yuandehong", "机修工"}, {"weiyongfeng", "库管员"}, {"suwenyuan", "库管员"},
		{"xulingxue", "生产线生产及维保"}, {"xumingdong", "生产线生产及维保"},
	}},
	{"GLC", "GLC矿2026年12月考核", [][2]string{
		{"zhuguangbing", "项目经理"}, {"mouchaoyun", "矿长（兼生产线生产及维保、库管）"}, {"songcongrong", "磅房会计（兼厨房管理）"},
		{"yedaobao", "机械管理员"}, {"tianjun", "机械管理员"}, {"wangjiansheng", "生产线生产与维保"},
	}},
	{"CCB", "CCB搅拌站2026年12月考核", [][2]string{
		{"liangchangfu", "站长兼车辆管理兼施工现场勘察"}, {"renyubing", "泵送工兼施工现场勘察"}, {"liweican", "实验室主任"},
		{"caizimeng", "公司汽修驻搅拌站"}, {"zhangshuying", "公司电工兼搅拌站库管"}, {"zhangzike", "生产线"}, {"yangjinyu", "磅房会计"},
	}},
	{"BGL", "办公楼2026年12月考核", [][2]string{
		{"qixianjie", "绩效专员"},
	}},
}

// syncDecemberPeriods 建好 2026-12 四个项目周期（草稿）并关联参评账户；已存在的周期不重复建
func syncDecemberPeriods() error {
	db := global.GVA_DB
	for _, spec := range perfDecemberSpec {
		var proj perf.Project
		if err := db.Where("code = ?", spec.ProjectCode).First(&proj).Error; err != nil {
			continue
		}
		var period perf.Period
		if err := db.Where("project_id = ? AND year_month = ?", proj.ID, "2026-12").First(&period).Error; err != nil {
			period = perf.Period{ProjectID: proj.ID, YearMonth: "2026-12", Name: spec.PeriodName, Status: 0}
			if err := db.Create(&period).Error; err != nil {
				return err
			}
		}
		// 自愈：清掉指向已删除用户的孤儿名单行（如早期复制周期残留的测试账号名单），再按名单补齐
		db.Exec("DELETE FROM perf_period_participants WHERE period_id = ? AND user_id NOT IN (SELECT id FROM sys_users WHERE deleted_at IS NULL)", period.ID)
		for _, m := range spec.Members {
			var user system.SysUser
			if err := db.Where("username = ?", m[0]).First(&user).Error; err != nil {
				continue
			}
			var tpl perf.Template
			if err := db.Where("project_id = ? AND position_name = ?", proj.ID, m[1]).First(&tpl).Error; err != nil {
				continue
			}
			part := perf.PeriodParticipant{PeriodID: period.ID, ProjectID: proj.ID, UserID: user.ID, TemplateID: tpl.ID}
			if err := db.Where("period_id = ? AND user_id = ?", period.ID, user.ID).FirstOrCreate(&part).Error; err != nil {
				return err
			}
		}
	}
	return nil
}

// fixEvaluatorBindings 清理评分人绑定中的失效账号：已删除用户的 ID 从 refIds 中移除；
// 已删测试账号 kuangzhang（原昵称「矿长」，曾被自动绑定到各矿模板）按项目改绑现任矿长（华兴→张荣扬、GLC→牟朝云）
func fixEvaluatorBindings() error {
	db := global.GVA_DB
	var alive []uint
	if err := db.Model(&system.SysUser{}).Pluck("id", &alive).Error; err != nil {
		return err
	}
	aliveSet := make(map[uint]bool, len(alive))
	for _, id := range alive {
		aliveSet[id] = true
	}
	var projects []perf.Project
	db.Find(&projects)
	projCode := make(map[uint]string)
	for _, p := range projects {
		projCode[p.ID] = p.Code
	}
	var templates []perf.Template
	db.Find(&templates)
	tplProj := make(map[uint]string)
	for _, t := range templates {
		tplProj[t.ID] = projCode[t.ProjectID]
	}
	var items []perf.TemplateItem
	db.Find(&items)
	itemProj := make(map[uint]string)
	for _, it := range items {
		itemProj[it.ID] = tplProj[it.TemplateID]
	}
	succID := make(map[string]uint)
	for code, username := range map[string]string{"HUAXING": "zhangrongyang", "GLC": "mouchaoyun"} {
		var u system.SysUser
		if err := db.Where("username = ?", username).First(&u).Error; err == nil {
			succID[code] = u.ID
		}
	}
	var evals []perf.TemplateEvaluator
	db.Find(&evals)
	for _, ev := range evals {
		if ev.RefIDs == "" {
			continue
		}
		var ids []uint
		if err := json.Unmarshal([]byte(ev.RefIDs), &ids); err != nil {
			continue
		}
		out := make([]uint, 0, len(ids))
		changed := false
		for _, id := range ids {
			if aliveSet[id] {
				out = append(out, id)
				continue
			}
			changed = true
			if sid, ok := succID[itemProj[ev.ItemID]]; ok {
				dup := false
				for _, o := range out {
					if o == sid {
						dup = true
					}
				}
				if !dup {
					out = append(out, sid)
				}
			}
		}
		if changed {
			b, _ := json.Marshal(out)
			db.Model(&perf.TemplateEvaluator{}).Where("id = ?", ev.ID).Update("ref_ids", string(b))
		}
	}
	return nil
}

// applyConfirmedBindings 按用户 2026-12-02 确认的映射，把备注明确、仍为空的 users/cross_users 评分人槽位一次绑好（只填空槽，不覆盖已有绑定）
func applyConfirmedBindings() error {
	db := global.GVA_DB
	ids := make(map[string]uint)
	for _, username := range []string{"caoquanwei", "zhuguangbing", "liuzong", "aone", "xianghao", "wuzhenbao", "liweican", "zhouwenjie", "zhangzike", "z1renshi"} {
		var u system.SysUser
		if err := db.Where("username = ?", username).First(&u).Error; err == nil {
			ids[username] = u.ID
		}
	}
	pick := func(names ...string) []uint {
		out := make([]uint, 0, len(names))
		for _, n := range names {
			if id, ok := ids[n]; ok {
				out = append(out, id)
			}
		}
		return out
	}
	targetFor := func(note string) []uint {
		switch {
		case strings.Contains(note, "华兴矿、GLC"):
			return pick("caoquanwei", "zhuguangbing") // 跨矿评分：两矿项目经理（用户确认）
		case strings.Contains(note, "GLC项目经理"):
			return pick("zhuguangbing")
		case strings.Contains(note, "实验室实习主任"):
			return pick("wuzhenbao")
		case strings.Contains(note, "实验室主任"), strings.Contains(note, "实验室"):
			return pick("liweican")
		case strings.Contains(note, "销售"):
			return pick("liuzong", "aone", "xianghao") // 销售3个号（用户确认）
		case strings.Contains(note, "CCB财务"):
			return pick("zhouwenjie")
		case strings.Contains(note, "生产线"):
			return pick("zhangzike")
		case strings.Contains(note, "总部检查"):
			return pick("z1renshi")
		}
		return nil
	}
	var evals []perf.TemplateEvaluator
	db.Where("type IN ?", []string{"users", "cross_users"}).Find(&evals)
	for _, ev := range evals {
		trimmed := strings.TrimSpace(ev.RefIDs)
		if trimmed != "" && trimmed != "[]" {
			continue
		}
		target := targetFor(ev.Note)
		if len(target) == 0 {
			continue
		}
		b, _ := json.Marshal(target)
		db.Model(&perf.TemplateEvaluator{}).Where("id = ?", ev.ID).Update("ref_ids", string(b))
	}
	return nil
}

// glcInventoryTiers GLC 库存目标双条件档位：总库存落档且 5/15 标号石子达到 subMin 才取该档分
const glcInventoryTiers = `[{"min":0,"max":25000,"score":0},{"min":25000,"max":30000,"score":5,"subMin":15000},{"min":30000,"max":null,"score":15,"subMin":20000}]`

func calcTierScoreSeed(tiersJSON string, actual, subActual float64, hasSub bool) float64 {
	var tiers []seedTier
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

// fixGLCInventory GLC 库存得分双条件修正（2026-12-03）：库存目标关联 5/15 标号石子为配套子指标，
// 同步默认档位、模板题目档位与未结束周期的当月档位，并按双条件重算已录入的库存得分
func fixGLCInventory() error {
	db := global.GVA_DB
	var project perf.Project
	if err := db.Where("code = ?", "GLC").First(&project).Error; err != nil {
		return nil
	}
	var main, sub perf.Metric
	if err := db.Where("project_id = ? AND name = ?", project.ID, "库存目标").First(&main).Error; err != nil {
		return nil
	}
	if err := db.Where("project_id = ? AND name = ?", project.ID, "5/15标号石子").First(&sub).Error; err != nil {
		return nil
	}
	if main.SubMetricID != sub.ID || main.DefaultTiers != glcInventoryTiers {
		if err := db.Model(&perf.Metric{}).Where("id = ?", main.ID).Updates(map[string]interface{}{"sub_metric_id": sub.ID, "default_tiers": glcInventoryTiers}).Error; err != nil {
			return err
		}
	}
	_ = db.Model(&perf.TemplateItem{}).Where("metric_id = ?", main.ID).Update("tier_config", glcInventoryTiers).Error
	var periodIDs []uint
	db.Model(&perf.Period{}).Where("project_id = ? AND status < 2", project.ID).Pluck("id", &periodIDs)
	for _, pid := range periodIDs {
		var d perf.PeriodData
		if db.Where("period_id = ? AND metric_id = ?", pid, main.ID).First(&d).Error != nil {
			continue
		}
		var sd perf.PeriodData
		hasSub := db.Where("period_id = ? AND metric_id = ?", pid, sub.ID).First(&sd).Error == nil
		subActual := 0.0
		if hasSub {
			subActual = sd.ActualValue
		}
		score := calcTierScoreSeed(glcInventoryTiers, d.ActualValue, subActual, hasSub)
		_ = db.Model(&perf.PeriodData{}).Where("id = ?", d.ID).Updates(map[string]interface{}{"tiers": glcInventoryTiers, "score": score}).Error
	}
	return nil
}
