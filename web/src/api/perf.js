import service from '@/utils/request'

export const getPerfProjects = () => service({ url: '/perf/projects', method: 'get' })
export const createPerfProject = (data) => service({ url: '/perf/project', method: 'post', data })
export const updatePerfProject = (data) => service({ url: '/perf/project', method: 'put', data })
export const getPerfMetrics = (params) => service({ url: '/perf/metrics', method: 'get', params })
export const getPerfTemplates = (params) => service({ url: '/perf/templates', method: 'get', params })
export const getPerfTemplate = (params) => service({ url: '/perf/template', method: 'get', params })
export const createPerfTemplateItem = (data) => service({ url: '/perf/templateItem', method: 'post', data })
export const updatePerfTemplateItem = (data) => service({ url: '/perf/templateItem', method: 'put', data })
export const deletePerfTemplateItem = (params) => service({ url: '/perf/templateItem', method: 'delete', params })
export const getPerfPeriods = (params) => service({ url: '/perf/periods', method: 'get', params })
export const createPerfPeriod = (data) => service({ url: '/perf/period', method: 'post', data })
export const updatePerfPeriod = (data) => service({ url: '/perf/period', method: 'put', data })
