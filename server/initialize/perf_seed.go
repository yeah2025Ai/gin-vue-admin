package initialize

import (
	_ "embed"
	"encoding/json"

	"github.com/flipped-aurora/gin-vue-admin/server/global"
	"github.com/flipped-aurora/gin-vue-admin/server/model/perf"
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

// seedPerf 首次启动时把三家岗位模板种子数据写入数据库（已有项目数据则跳过，幂等）
func seedPerf() error {
	db := global.GVA_DB
	var count int64
	if err := db.Model(&perf.Project{}).Count(&count).Error; err != nil {
		return err
	}
	if count > 0 {
		return nil
	}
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
		if err := db.Create(&proj).Error; err != nil {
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
		if err := db.Create(&mt).Error; err != nil {
			return err
		}
		metricIDs[m.Project+"|"+m.Name] = mt.ID
	}
	for ti, t := range sf.Templates {
		tpl := perf.Template{ProjectID: projectIDs[t.Project], PositionName: t.Position, Sort: ti + 1, Status: 1}
		if err := db.Create(&tpl).Error; err != nil {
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
			if err := db.Create(&item).Error; err != nil {
				return err
			}
			for _, e := range it.Evaluators {
				ev := perf.TemplateEvaluator{ItemID: item.ID, Type: e.Type, Note: e.RefNote}
				if err := db.Create(&ev).Error; err != nil {
					return err
				}
			}
		}
	}
	global.GVA_LOG.Info("perf seed data imported", zap.Int("templates", len(sf.Templates)))
	return nil
}
