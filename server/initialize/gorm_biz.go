package initialize

import (
	"github.com/flipped-aurora/gin-vue-admin/server/global"
	"github.com/flipped-aurora/gin-vue-admin/server/model/perf"
)

func bizModel() error {
	db := global.GVA_DB
	err := db.AutoMigrate(
		perf.Project{},
		perf.Period{},
		perf.Template{},
		perf.TemplateItem{},
		perf.TemplateEvaluator{},
		perf.Evaluation{},
		perf.Assignment{},
		perf.Score{},
		perf.Appeal{},
	)
	if err != nil {
		return err
	}
	return nil
}
