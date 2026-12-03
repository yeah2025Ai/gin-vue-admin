package initialize

import (
	"github.com/flipped-aurora/gin-vue-admin/server/global"
	"github.com/flipped-aurora/gin-vue-admin/server/model/perf"
	"go.uber.org/zap"
)

func bizModel() error {
	db := global.GVA_DB
	err := db.AutoMigrate(
		perf.Project{},
		perf.Metric{},
		perf.PeriodData{},
		perf.Period{},
		perf.PeriodParticipant{},
		perf.Template{},
		perf.TemplateItem{},
		perf.TemplateEvaluator{},
		perf.Evaluation{},
		perf.Assignment{},
		perf.Score{},
		perf.Appeal{},
		perf.ScoreAdjustment{},
		perf.TemplateReminder{},
	)
	if err != nil {
		return err
	}
	if err := seedPerf(); err != nil {
		// 种子导入失败不阻断启动，记录后继续
		global.GVA_LOG.Error("perf seed failed", zap.Error(err))
	}
	return nil
}
