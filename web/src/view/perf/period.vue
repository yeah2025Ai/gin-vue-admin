<template>
  <div>
    <div class="gva-table-box">
      <div class="gva-btn-list">
        <el-select v-model="projectId" placeholder="全部项目" clearable style="width: 200px" @change="loadPeriods">
          <el-option v-for="p in projects" :key="p.ID" :label="p.name" :value="p.ID" />
        </el-select>
        <el-button type="primary" icon="plus" style="margin-left: 12px" @click="openCreate">新建考核周期</el-button>
        <el-button type="success" icon="download" style="margin-left: 8px" @click="downloadUsers">导出用户名单</el-button>
      </div>
      <el-table :data="periods" style="width: 100%" row-key="ID">
        <el-table-column align="left" label="月份" prop="yearMonth" width="90" />
        <el-table-column align="left" label="名称" prop="name" min-width="180" />
        <el-table-column align="left" label="项目" width="130">
          <template #default="scope">{{ projectName(scope.row.projectId) }}</template>
        </el-table-column>
        <el-table-column align="left" label="状态" width="90">
          <template #default="scope">{{ statusText(scope.row.status) }}</template>
        </el-table-column>
        <el-table-column align="left" label="操作" min-width="380">
          <template #default="scope">
            <el-button type="primary" link @click="openEdit(scope.row)">编辑</el-button>
            <el-button type="primary" link @click="openParticipants(scope.row)">参评名单</el-button>
            <el-button type="primary" link @click="doExpand(scope.row)">启用评分</el-button>
            <el-button type="primary" link @click="openData(scope.row)">修改指标</el-button>
            <el-button type="primary" link @click="openResults(scope.row)">结果</el-button>
            <el-button type="primary" link @click="openCopy(scope.row)">复制</el-button>
            <el-button v-if="scope.row.status < 4" type="danger" link @click="doDelete(scope.row)">删除</el-button>
            <el-button type="danger" link @click="doClose(scope.row)">停止打分</el-button>
            <el-button v-if="scope.row.status === 1" type="warning" link @click="doFillTest(scope.row)">填充测试数据</el-button>
            <el-button v-if="scope.row.status === 1" type="warning" link @click="doClearTest(scope.row)">清除测试数据</el-button>
          </template>
        </el-table-column>
      </el-table>
    </div>

    <el-dialog v-model="dialogVisible" :title="form.ID ? '编辑周期' : '新建考核周期'" width="480px">
      <el-form :model="form" label-width="90px">
        <el-form-item label="项目">
          <el-select v-model="form.projectId" placeholder="选择项目" style="width: 100%">
            <el-option v-for="p in projects" :key="p.ID" :label="p.name" :value="p.ID" />
          </el-select>
        </el-form-item>
        <el-form-item label="考核月份">
          <el-date-picker v-model="form.yearMonth" type="month" value-format="YYYY-MM" placeholder="选择月份" style="width: 100%" />
        </el-form-item>
        <el-form-item label="名称">
          <el-input v-model="form.name" placeholder="如：华兴矿业2026年11月考核" />
        </el-form-item>
        <el-form-item label="状态">
          <el-select v-model="form.status" style="width: 100%">
            <el-option label="草稿" :value="0" />
            <el-option label="评分中" :value="1" />
            <el-option label="已截止" :value="2" />
            <el-option label="校准中" :value="3" />
            <el-option label="已公布" :value="4" />
            <el-option label="已关闭" :value="5" />
          </el-select>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" @click="submit">保存</el-button>
      </template>
    </el-dialog>

    <el-dialog v-model="partVisible" title="参评名单（勾选当月参评账号并绑定岗位模板）" width="720px">
      <div style="margin-bottom: 10px">
        <el-select v-model="addUserId" placeholder="选择账号" filterable style="width: 220px">
          <el-option v-for="u in users" :key="u.ID" :label="u.nickName || u.username" :value="u.ID" />
        </el-select>
        <el-select v-model="addTemplateId" placeholder="选择岗位模板" style="width: 240px; margin-left: 8px">
          <el-option v-for="t in templates" :key="t.ID" :label="t.positionName" :value="t.ID" />
        </el-select>
        <el-button type="primary" style="margin-left: 8px" @click="addParticipant">添加</el-button>
      </div>
      <el-table :data="participants" style="width: 100%">
        <el-table-column align="left" label="被评人" prop="userName" />
        <el-table-column align="left" label="岗位模板" prop="templateName" />
        <el-table-column align="left" label="操作" width="90">
          <template #default="scope">
            <el-button type="danger" link @click="participants.splice(scope.$index, 1)">移除</el-button>
          </template>
        </el-table-column>
      </el-table>
      <template #footer>
        <el-button @click="partVisible = false">取消</el-button>
        <el-button type="primary" @click="saveParticipants">保存名单</el-button>
      </template>
    </el-dialog>

    <el-dialog v-model="dataVisible" title="共享指标修改（Z1）" width="640px">
      <el-table :data="periodData" style="width: 100%">
        <el-table-column align="left" label="指标" min-width="170">
          <template #default="scope">
            <div>{{ scope.row.metric.name }}（{{ scope.row.metric.unit }}）</div>
            <div v-if="scope.row.metric.subMetricId" style="color: #e6a23c; font-size: 12px">需同时看「{{ subMetricName(scope.row.metric.subMetricId) }}」，两项达标才得分</div>
            <div v-if="isSubMetric(scope.row.metric.ID)" style="color: #909399; font-size: 12px">配套子指标，本身不单独计分</div>
          </template>
        </el-table-column>
        <el-table-column align="left" label="当月实际值" width="170">
          <template #default="scope">
            <el-input-number v-model="scope.row._actual" :precision="2" style="width: 150px" />
          </template>
        </el-table-column>
        <el-table-column align="left" label="当前得分" width="90">
          <template #default="scope">{{ scope.row.data ? scope.row.data.score : '未录入' }}</template>
        </el-table-column>
        <el-table-column align="left" label="操作" width="90">
          <template #default="scope">
            <el-button type="primary" link @click="saveData(scope.row)">保存</el-button>
          </template>
        </el-table-column>
      </el-table>
      <div style="margin-top: 8px; color: #909399">得分按当月档位自动计算，同步给全项目所有被评人；档位每月可由 Z1 在此调整（高级：改档位 JSON）。</div>
    </el-dialog>

    <el-drawer v-model="resultVisible" title="周期结果汇总" size="55%">
      <div style="margin-bottom: 12px">
        <el-button type="primary" size="small" @click="doPublish">公布结果</el-button>
        <el-button size="small" @click="downloadSummary">导出汇总表</el-button>
        <el-button size="small" @click="openAppeals">申诉处理</el-button>
      </div>
      <el-table :data="evaluations" style="width: 100%">
        <el-table-column align="left" label="被评人" prop="evaluateeName" width="120" />
        <el-table-column align="left" label="岗位" prop="templateName" min-width="150" />
        <el-table-column align="left" label="总分" prop="totalScore" width="80" />
        <el-table-column align="left" label="等级" prop="grade" width="90" />
        <el-table-column align="left" label="绩效系数" prop="coefficient" width="90" />
        <el-table-column align="left" label="操作" min-width="200">
          <template #default="scope">
            <el-button type="primary" link @click="openEvalDetail(scope.row)">明细</el-button>
            <el-button type="primary" link @click="downloadPersonal(scope.row)">导出个人表</el-button>
            <el-button type="warning" link @click="registerAppeal(scope.row)">登记申诉</el-button>
          </template>
        </el-table-column>
      </el-table>
    </el-drawer>

    <el-drawer v-model="evalDetailVisible" title="考核明细（仅管理员可见）" size="55%">
      <el-table :data="evalDetailItems" style="width: 100%">
        <el-table-column align="left" label="一级指标" prop="module" width="110" />
        <el-table-column align="left" label="二级指标" prop="name" min-width="150" />
        <el-table-column align="left" label="满分" prop="maxScore" width="60" />
        <el-table-column align="left" label="得分" width="110">
          <template #default="scope">
            {{ scope.row.finalScore ?? '-' }}
            <el-tag v-if="scope.row.adjusted" size="small" type="warning">已调分</el-tag>
          </template>
        </el-table-column>
        <el-table-column align="left" label="调分（人事管理员）" width="220">
          <template #default="scope">
            <el-input-number v-model="scope.row.adjustScore" :min="0" :max="scope.row.maxScore" :step="0.5" :precision="1" size="small" style="width: 118px" />
            <el-button type="primary" size="small" @click="saveAdjust(scope.row)">保存</el-button>
          </template>
        </el-table-column>
        <el-table-column align="left" label="评语/依据" min-width="200">
          <template #default="scope">
            <div v-for="(cmt, i) in scope.row.comments || []" :key="i">{{ cmt }}</div>
          </template>
        </el-table-column>
      </el-table>
    </el-drawer>

    <el-dialog v-model="appealVisible" title="申诉处理（总部办公室）" width="680px">
      <el-table :data="appeals" style="width: 100%">
        <el-table-column align="left" label="周期" prop="periodName" width="170" />
        <el-table-column align="left" label="申诉人" prop="userName" width="100" />
        <el-table-column align="left" label="理由" prop="reason" min-width="180" />
        <el-table-column align="left" label="状态" width="90">
          <template #default="scope">{{ ['待处理', '已处理（维持）', '已处理（修正）'][scope.row.status] }}</template>
        </el-table-column>
        <el-table-column align="left" label="操作" width="90">
          <template #default="scope">
            <el-button v-if="scope.row.status === 0" type="primary" link @click="handleAppeal(scope.row)">处理</el-button>
          </template>
        </el-table-column>
      </el-table>
    </el-dialog>

    <el-dialog v-model="pendingVisible" title="未交名单（停止打分被拦截）" width="560px">
      <el-table :data="pendingList" style="width: 100%">
        <el-table-column align="left" label="评分人（未交）" prop="evaluatorName" />
        <el-table-column align="left" label="被评人" prop="evaluateeName" />
        <el-table-column align="left" label="指标" prop="itemName" />
      </el-table>
    </el-dialog>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import {
  getPerfProjects, getPerfPeriods, createPerfPeriod, updatePerfPeriod,
  getPerfUsers, getPerfTemplates, getPerfParticipants, setPerfParticipants,
  expandPerfPeriod, getPerfPeriodData, savePerfPeriodData, closePerfPeriod, getPerfEvaluations,
  publishPerfPeriod, exportPerfSummary, exportPerfUsers, getPerfAppeals, handlePerfAppeal,
  getPerfEvaluationDetail, adjustPerfScore, createPerfAppeal, exportPerfPersonal,
  copyPerfPeriod, deletePerfPeriod, fillPerfTestData, clearPerfTestData
} from '@/api/perf'

defineOptions({ name: 'PerfPeriod' })

const projects = ref([])
const periods = ref([])
const projectId = ref(null)
const dialogVisible = ref(false)
const form = ref({ ID: 0, projectId: null, yearMonth: '', name: '', status: 0 })

const users = ref([])
const templates = ref([])
const participants = ref([])
const partVisible = ref(false)
const currentPeriod = ref(null)
const addUserId = ref(null)
const addTemplateId = ref(null)

const periodData = ref([])
const dataVisible = ref(false)
const evaluations = ref([])
const resultVisible = ref(false)
const pendingList = ref([])
const pendingVisible = ref(false)

const statusText = (s) => ['草稿', '评分中', '已截止', '校准中', '已公布', '已关闭'][s] || s
const projectName = (id) => (projects.value.find((p) => p.ID === id) || {}).name || id

const loadPeriods = async () => {
  const res = await getPerfPeriods(projectId.value ? { projectId: projectId.value } : {})
  if (res.code === 0) periods.value = res.data || []
}

const openCreate = () => {
  form.value = { ID: 0, projectId: projectId.value, yearMonth: '', name: '', status: 0 }
  dialogVisible.value = true
}

const openEdit = (row) => {
  form.value = { ...row }
  dialogVisible.value = true
}

const submit = async () => {
  const api = form.value.ID ? updatePerfPeriod : createPerfPeriod
  const res = await api(form.value)
  if (res.code === 0) {
    ElMessage.success('保存成功')
    dialogVisible.value = false
    await loadPeriods()
  }
}

const openParticipants = async (row) => {
  currentPeriod.value = row
  const ures = await getPerfUsers()
  if (ures.code === 0) users.value = ures.data || []
  const tres = await getPerfTemplates({ projectId: row.projectId })
  if (tres.code === 0) templates.value = tres.data || []
  const pres = await getPerfParticipants({ periodId: row.ID })
  participants.value = pres.code === 0 ? (pres.data || []) : []
  partVisible.value = true
}

const addParticipant = () => {
  if (!addUserId.value || !addTemplateId.value) {
    ElMessage.warning('请选择账号和岗位模板')
    return
  }
  if (participants.value.some((p) => p.userId === addUserId.value)) {
    ElMessage.warning('该账号已在名单中')
    return
  }
  const u = users.value.find((x) => x.ID === addUserId.value)
  const t = templates.value.find((x) => x.ID === addTemplateId.value)
  participants.value.push({ userId: addUserId.value, templateId: addTemplateId.value, userName: (u && (u.nickName || u.username)) || '', templateName: (t && t.positionName) || '' })
}

const saveParticipants = async () => {
  const payload = participants.value.map((p) => ({ userId: p.userId, templateId: p.templateId }))
  const res = await setPerfParticipants({ periodId: currentPeriod.value.ID, participants: payload })
  if (res.code === 0) {
    ElMessage.success('名单已保存')
    partVisible.value = false
  }
}

const doExpand = async (row) => {
  try {
    await ElMessageBox.confirm(`确认按模板规则为「${row.name}」启用评分？启用后将生成全部评分任务，名单不可再改。`, '启用评分', { type: 'warning' })
  } catch { return }
  const res = await expandPerfPeriod({ periodId: row.ID })
  if (res.code === 0) {
    ElMessage.success(`已启用评分：${res.data.evaluations} 个被评人，${res.data.assignments} 条评分任务`)
    await loadPeriods()
  }
}

const openData = async (row) => {
  currentPeriod.value = row
  const res = await getPerfPeriodData({ periodId: row.ID })
  if (res.code === 0) {
    periodData.value = (res.data || []).map((v) => ({ ...v, _actual: v.data ? v.data.actualValue : 0 }))
    dataVisible.value = true
  }
}

const subMetricName = (id) => {
  const v = periodData.value.find((x) => x.metric.ID === id)
  return v ? v.metric.name : '子指标'
}
const isSubMetric = (id) => periodData.value.some((x) => x.metric.subMetricId === id)

const saveData = async (row) => {
  const res = await savePerfPeriodData({ periodId: currentPeriod.value.ID, metricId: row.metric.ID, actualValue: row._actual, tiers: '', remark: '' })
  if (res.code === 0) {
    ElMessage.success(`已保存，得分 ${res.data.score}（${res.data.remark}）`)
    await openData(currentPeriod.value)
  }
}

const openResults = async (row) => {
  currentResultPeriod.value = row.ID
  const res = await getPerfEvaluations({ periodId: row.ID })
  if (res.code === 0) {
    evaluations.value = res.data || []
    resultVisible.value = true
  }
}

const appeals = ref([])
const appealVisible = ref(false)

const doPublish = async () => {
  const res = await publishPerfPeriod({ periodId: currentResultPeriod.value })
  if (res.code === 0) {
    ElMessage.success('已公布（结果为纸质公布，请导出打印后线下发放）')
    await loadPeriods()
  }
}

const currentResultPeriod = ref(null)

const downloadSummary = async () => {
  const res = await exportPerfSummary({ periodId: currentResultPeriod.value })
  const blob = res && res.data ? res.data : res
  const url = URL.createObjectURL(new Blob([blob], { type: 'application/vnd.openxmlformats-officedocument.spreadsheetml.sheet' }))
  const a = document.createElement('a')
  a.href = url
  a.download = '考核汇总表.xlsx'
  a.click()
  URL.revokeObjectURL(url)
}

const downloadUsers = async () => {
  const res = await exportPerfUsers()
  const blob = res && res.data ? res.data : res
  const url = URL.createObjectURL(new Blob([blob], { type: 'application/vnd.openxmlformats-officedocument.spreadsheetml.sheet' }))
  const a = document.createElement('a')
  a.href = url
  a.download = '用户名单.xlsx'
  a.click()
  URL.revokeObjectURL(url)
}

const openAppeals = async () => {
  const res = await getPerfAppeals()
  if (res.code === 0) {
    appeals.value = res.data || []
    appealVisible.value = true
  }
}

const handleAppeal = async (row) => {
  const { value } = await ElMessageBox.prompt('处理结果（维持原分填维持；修正请写明修正后总分与原因，改分请同步在结果中调整）', '处理申诉', { confirmButtonText: '维持原结果', cancelButtonText: '取消' }).catch(() => ({ value: null }))
  if (value === null) return
  const res = await handlePerfAppeal({ id: row.ID, status: 1, result: value || '维持原结果' })
  if (res.code === 0) {
    ElMessage.success('已处理')
    await openAppeals()
  }
}

const evalDetailVisible = ref(false)
const evalDetailItems = ref([])

const currentEvalId = ref(0)
const openEvalDetail = async (row) => {
  currentEvalId.value = row.ID
  const res = await getPerfEvaluationDetail({ id: row.ID })
  if (res.code === 0) {
    evalDetailItems.value = (res.data.items || []).map((it) => ({ ...it, adjustScore: it.finalScore ?? 0 }))
    evalDetailVisible.value = true
  }
}

const saveAdjust = async (row) => {
  const res = await adjustPerfScore({ evaluationId: currentEvalId.value, itemId: row.itemId, score: row.adjustScore, reason: '' })
  if (res.code === 0) {
    ElMessage.success('已保存，总分/等级/系数已重算')
    await openEvalDetail({ ID: currentEvalId.value })
    const ev = await getPerfEvaluations({ periodId: currentResultPeriod.value })
    if (ev.code === 0) evaluations.value = ev.data || []
  }
}

const downloadPersonal = async (row) => {
  const res = await exportPerfPersonal({ evaluationId: row.ID })
  const blob = res && res.data ? res.data : res
  const url = URL.createObjectURL(new Blob([blob], { type: 'application/vnd.openxmlformats-officedocument.spreadsheetml.sheet' }))
  const a = document.createElement('a')
  a.href = url
  a.download = `${row.evaluateeName || '个人'}-考核表.xlsx`
  a.click()
  URL.revokeObjectURL(url)
}

const registerAppeal = async (row) => {
  const { value } = await ElMessageBox.prompt(`为 ${row.evaluateeName} 登记线下申诉理由`, '登记申诉', { confirmButtonText: '提交', cancelButtonText: '取消' }).catch(() => ({ value: null }))
  if (!value) return
  const res = await createPerfAppeal({ evaluationId: row.ID, reason: value })
  if (res.code === 0) ElMessage.success('申诉已登记，可在申诉处理中跟进')
}

const openCopy = async (row) => {
  const { value } = await ElMessageBox.prompt('输入新周期月份（格式 2026-12），留空则自动顺延一个月。参评名单与数据档位配置会一并复制，名单里不参加的人在新周期里剔除即可', '复制周期', {
    confirmButtonText: '复制', cancelButtonText: '取消', inputPlaceholder: '2026-12'
  }).catch(() => ({ value: undefined }))
  if (value === undefined) return
  const res = await copyPerfPeriod({ sourceId: row.ID, month: value || '' })
  if (res.code === 0) {
    ElMessage.success(`已复制为「${res.data.name}」（草稿），请核对参评名单后启用评分`)
    getTableData()
  }
}

const doDelete = async (row) => {
  await ElMessageBox.confirm(`确认删除周期「${row.name}」？名单、任务与评分会一并删除`, '删除周期', { type: 'warning' }).catch(() => Promise.reject())
  const res = await deletePerfPeriod(row.ID)
  if (res.code === 0) {
    ElMessage.success('已删除')
    getTableData()
  }
}

const doClose = async (row) => {
  try {
    await ElMessageBox.confirm(`确认对「${row.name}」停止打分并汇总成绩？未交齐时会列出未交名单。`, '停止打分', { type: 'warning' })
  } catch { return }
  const res = await closePerfPeriod({ periodId: row.ID })
  if (res.code === 0) {
    ElMessage.success('已停止打分并完成汇总')
    await loadPeriods()
  } else if (res.data && res.data.length) {
    pendingList.value = res.data
    pendingVisible.value = true
  }
}

const doFillTest = async (row) => {
  try {
    await ElMessageBox.confirm(`确认为「${row.name}」一键填充测试数据？所有未提交的评分任务将被填为测试分数（接近满分），未录入的共享指标填中间档。已由真人提交的不受影响。仅供测试，正式评分请勿使用。`, '填充测试数据', { type: 'warning' })
  } catch { return }
  const res = await fillPerfTestData({ periodId: row.ID })
  if (res.code === 0) {
    const d = res.data || {}
    ElMessage.success(`已填充：评分任务 ${d.filledAssignments || 0} 条（跳过已提交 ${d.skippedAssignments || 0} 条），共享指标 ${d.filledMetrics || 0} 个`)
  }
}

const doClearTest = async (row) => {
  try {
    await ElMessageBox.confirm(`确认清除「${row.name}」的全部已提交评分与指标数据？周期将回到刚启用评分状态，此操作不可恢复。`, '清除测试数据', { type: 'error' })
  } catch { return }
  const res = await clearPerfTestData({ periodId: row.ID })
  if (res.code === 0) {
    const d = res.data || {}
    ElMessage.success(`已清除：评分 ${d.clearedScores || 0} 条，指标数据 ${d.clearedData || 0} 条`)
  }
}

onMounted(async () => {
  const res = await getPerfProjects()
  if (res.code === 0) projects.value = res.data || []
  await loadPeriods()
})
</script>
