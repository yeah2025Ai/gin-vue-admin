package perf

import "github.com/gin-gonic/gin"

type PerfRouter struct{}

func (r *PerfRouter) InitPerfRouter(Router *gin.RouterGroup) {
	perfRouter := Router.Group("perf")
	{
		perfRouter.GET("projects", perfApi.GetProjects)
		perfRouter.POST("project", perfApi.CreateProject)
		perfRouter.PUT("project", perfApi.UpdateProject)
		perfRouter.GET("metrics", perfApi.GetMetrics)
		perfRouter.GET("templates", perfApi.GetTemplates)
		perfRouter.GET("template", perfApi.GetTemplateDetail)
		perfRouter.POST("templateItem", perfApi.CreateTemplateItem)
		perfRouter.PUT("templateItem", perfApi.UpdateTemplateItem)
		perfRouter.DELETE("templateItem", perfApi.DeleteTemplateItem)
		perfRouter.GET("periods", perfApi.GetPeriods)
		perfRouter.POST("period", perfApi.CreatePeriod)
		perfRouter.PUT("period", perfApi.UpdatePeriod)
		perfRouter.POST("copyPeriod", perfApi.CopyPeriod)
		perfRouter.DELETE("period", perfApi.DeletePeriod)
		perfRouter.GET("users", perfApi.GetUsers)
		perfRouter.GET("participants", perfApi.GetParticipants)
		perfRouter.POST("participants", perfApi.SetParticipants)
		perfRouter.POST("expand", perfApi.ExpandPeriod)
		perfRouter.GET("myAssignments", perfApi.GetMyAssignments)
		perfRouter.POST("score", perfApi.SubmitScore)
		perfRouter.GET("periodData", perfApi.GetPeriodData)
		perfRouter.POST("periodData", perfApi.SavePeriodData)
		perfRouter.POST("closePeriod", perfApi.ClosePeriod)
		perfRouter.POST("fillTestData", perfApi.FillTestData)
		perfRouter.POST("clearTestData", perfApi.ClearTestData)
		perfRouter.GET("evaluations", perfApi.GetEvaluations)
		perfRouter.PUT("evaluator", perfApi.UpdateEvaluator)
		perfRouter.POST("publish", perfApi.PublishPeriod)
		perfRouter.GET("myResults", perfApi.GetMyResults)
		perfRouter.GET("evaluationDetail", perfApi.GetEvaluationDetail)
		perfRouter.POST("adjustScore", perfApi.AdjustScore)
		perfRouter.POST("appeal", perfApi.CreateAppeal)
		perfRouter.GET("appeals", perfApi.GetAppeals)
		perfRouter.PUT("appeal", perfApi.HandleAppeal)
		perfRouter.GET("exportPersonal", perfApi.ExportPersonal)
		perfRouter.GET("exportSummary", perfApi.ExportSummary)
		perfRouter.GET("exportUsers", perfApi.ExportUsers)
		perfRouter.GET("standards", perfApi.GetStandards)
		perfRouter.POST("templateReminder", perfApi.CreateTemplateReminder)
		perfRouter.POST("autoBindEvaluators", perfApi.AutoBindEvaluators)
	}
}
