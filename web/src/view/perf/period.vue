<template>
  <div>
    <div class="gva-table-box">
      <div class="gva-btn-list">
        <el-select v-model="projectId" placeholder="全部项目" clearable style="width: 200px" @change="loadPeriods">
          <el-option v-for="p in projects" :key="p.ID" :label="p.name" :value="p.ID" />
        </el-select>
        <el-button type="primary" icon="plus" style="margin-left: 12px" @click="openCreate">新建考核周期</el-button>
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
            <el-button type="primary" link @click="doExpand(scope.row)">展开任务</el-button>
            <el-button type="primary" link @click="openData(scope.row)">数据录入</el-button>
            <el-button type="primary" link @click="openResults(scope.row)">结果</el-button>
            <el-button type="danger" link @click="doClose(scope.row)">关周期</el-button>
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

    <el-dialog v-model="dataVisible" title="共享指标数据录入（Z1）" width="640px">
      <el-table :data="periodData" style="width: 100%">
        <el-table-column align="left" label="指标" min-width="140">
          <template #default="scope">{{ scope.row.metric.name }}（{{ scope.row.metric.unit }}）</template>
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
      <el-table :data="evaluations" style="width: 100%">
        <el-table-column align="left" label="被评人" prop="evaluateeName" width="120" />
        <el-table-column align="left" label="岗位" prop="templateName" min-width="150" />
        <el-table-column align="left" label="总分" prop="totalScore" width="80" />
        <el-table-column align="left" label="等级" prop="grade" width="90" />
        <el-table-column align="left" label="绩效系数" prop="coefficient" width="90" />
      </el-table>
    </el-drawer>

    <el-dialog v-model="pendingVisible" title="未交名单（关周期被拦截）" width="560px">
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
  expandPerfPeriod, getPerfPeriodData, savePerfPeriodData, closePerfPeriod, getPerfEvaluations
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
    await ElMessageBox.confirm(`确认按模板规则为「${row.name}」展开全部评分任务？展开后名单不可再改。`, '展开任务', { type: 'warning' })
  } catch { return }
  const res = await expandPerfPeriod({ periodId: row.ID })
  if (res.code === 0) {
    ElMessage.success(`已展开：${res.data.evaluations} 个被评人，${res.data.assignments} 条评分任务`)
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

const saveData = async (row) => {
  const res = await savePerfPeriodData({ periodId: currentPeriod.value.ID, metricId: row.metric.ID, actualValue: row._actual, tiers: '', remark: '' })
  if (res.code === 0) {
    ElMessage.success(`已保存，得分 ${res.data.score}（${res.data.remark}）`)
    await openData(currentPeriod.value)
  }
}

const openResults = async (row) => {
  const res = await getPerfEvaluations({ periodId: row.ID })
  if (res.code === 0) {
    evaluations.value = res.data || []
    resultVisible.value = true
  }
}

const doClose = async (row) => {
  try {
    await ElMessageBox.confirm(`确认关闭「${row.name}」并汇总成绩？未交齐时会列出未交名单。`, '关周期', { type: 'warning' })
  } catch { return }
  const res = await closePerfPeriod({ periodId: row.ID })
  if (res.code === 0) {
    ElMessage.success('已关周期并完成汇总')
    await loadPeriods()
  } else if (res.data && res.data.length) {
    pendingList.value = res.data
    pendingVisible.value = true
  }
}

onMounted(async () => {
  const res = await getPerfProjects()
  if (res.code === 0) projects.value = res.data || []
  await loadPeriods()
})
</script>
