<template>
  <div>
    <div class="gva-table-box">
      <div class="gva-btn-list">
        <el-select v-model="projectId" placeholder="选择项目" style="width: 220px" @change="loadTemplates">
          <el-option v-for="p in projects" :key="p.ID" :label="p.name" :value="p.ID" />
        </el-select>
        <span style="margin-left: 12px; color: #909399">共 {{ templates.length }} 个岗位模板，点击查看指标明细</span>
      </div>
      <el-table :data="templates" style="width: 100%" row-key="ID">
        <el-table-column align="left" label="岗位" prop="positionName" min-width="220" />
        <el-table-column align="left" label="状态" width="100">
          <template #default="scope">{{ scope.row.status === 1 ? '启用' : '停用' }}</template>
        </el-table-column>
        <el-table-column align="left" label="操作" width="210">
          <template #default="scope">
            <el-button type="primary" link icon="view" @click="openDetail(scope.row)">查看明细</el-button>
            <el-button type="warning" link icon="bell" @click="doRemind(scope.row)">提醒本岗位</el-button>
          </template>
        </el-table-column>
      </el-table>
    </div>

    <el-drawer v-model="drawerVisible" :title="detailTitle" size="62%">
      <div style="margin-bottom: 12px">
        <el-button type="primary" size="small" @click="doAutoBind">按备注自动绑定评分人</el-button>
        <el-button type="success" size="small" @click="openItemForm()">新增题目</el-button>
        <span style="margin-left: 8px; color: #909399">备注里写了姓名的（如韩总/孙总）会自动匹配同名昵称账号；也可以在每项里手动改绑。题目增删改请在下期启用评分前完成；已被周期用过的题目不能删除，评分中的题目不能修改</span>
      </div>
      <div v-if="metrics.length" style="margin-bottom: 12px">
        <el-tag v-for="m in metrics" :key="m.ID" type="success" style="margin-right: 8px">
          共享指标：{{ m.name }}（{{ m.unit }}）
        </el-tag>
      </div>
      <el-table :data="detailItems" style="width: 100%" row-key="ID">
        <el-table-column align="left" label="一级指标" prop="module" width="110" />
        <el-table-column align="left" label="二级指标" prop="name" width="170" />
        <el-table-column align="left" label="满分" prop="maxScore" width="60" />
        <el-table-column align="left" label="评分方式" width="110">
          <template #default="scope">{{ modeText(scope.row.scoreMode) }}</template>
        </el-table-column>
        <el-table-column align="left" label="评分人" min-width="230">
          <template #default="scope">
            <div v-for="e in scope.row.evaluators" :key="e.ID" style="margin-bottom: 6px">
              <template v-if="e.type === 'superior_role'">
                <div style="color: #606266">直属上级岗位（启用评分时按当期名单自动找该岗位的人打分）</div>
                <el-select :model-value="e.note" filterable size="small" placeholder="选择上级岗位" style="width: 210px" @change="(v) => saveSuperior(e, v)">
                  <el-option v-for="p in projectPositions" :key="p" :label="p" :value="p" />
                </el-select>
              </template>
              <template v-else>
                <div>{{ e.note || e.type }}</div>
                <el-select v-if="e.type === 'users' || e.type === 'cross_users'" :model-value="parseIds(e.refIds)" multiple filterable size="small" placeholder="绑定账号" style="width: 210px" @change="(v) => saveBinding(e, v)">
                  <el-option v-for="u in users" :key="u.ID" :label="u.nickName || u.username" :value="u.ID" />
                </el-select>
                <el-tag v-else size="small" type="info">{{ typeText[e.type] || e.type }}</el-tag>
              </template>
            </div>
          </template>
        </el-table-column>
        <el-table-column align="left" label="评分标准" min-width="260">
          <template #default="scope">
            <span style="white-space: pre-wrap">{{ scope.row.standard }}</span>
            <el-tag v-if="scope.row.anonymous" size="small" type="warning" style="margin-left: 6px">匿名</el-tag>
            <el-tag v-if="scope.row.evidenceRequired" size="small" type="danger" style="margin-left: 6px">扣分须凭据</el-tag>
          </template>
        </el-table-column>
        <el-table-column align="left" label="操作" width="120">
          <template #default="scope">
            <el-button type="primary" link @click="openItemForm(scope.row)">编辑</el-button>
            <el-button type="danger" link @click="doDeleteItem(scope.row)">删除</el-button>
          </template>
        </el-table-column>
      </el-table>
      <div style="margin-top: 10px; color: #606266">满分合计：{{ totalScore }} 分</div>
    </el-drawer>

    <el-dialog v-model="itemFormVisible" :title="itemForm.ID ? '编辑题目' : '新增题目'" width="560px">
      <el-form :model="itemForm" label-width="96px">
        <el-form-item label="一级指标">
          <el-input v-model="itemForm.module" placeholder="如：岗位职责" />
        </el-form-item>
        <el-form-item label="二级指标">
          <el-input v-model="itemForm.name" placeholder="题目名称" />
        </el-form-item>
        <el-form-item label="满分">
          <el-input-number v-model="itemForm.maxScore" :min="0" :step="0.5" :precision="1" />
        </el-form-item>
        <el-form-item label="评分方式">
          <el-select v-model="itemForm.scoreMode" style="width: 200px">
            <el-option label="单人评分" value="single" />
            <el-option label="多人平均" value="multi_avg" />
            <el-option label="员工自评" value="self" />
            <el-option label="总部核评" value="hq" />
            <el-option label="数据档位" value="data_tier" />
          </el-select>
        </el-form-item>
        <el-form-item v-if="itemForm.scoreMode === 'data_tier'" label="共享指标">
          <el-select v-model="itemForm.metricId" placeholder="选择共享指标" style="width: 240px">
            <el-option v-for="m in metrics" :key="m.ID" :label="`${m.name}（${m.unit}）`" :value="m.ID" />
          </el-select>
          <div style="color: #909399; font-size: 12px">档位表在「考核周期 - 修改指标」里按月维护，不在此处改</div>
        </el-form-item>
        <el-form-item label="评分标准">
          <el-input v-model="itemForm.standard" type="textarea" :rows="4" placeholder="评分标准/说明原文" />
        </el-form-item>
        <el-form-item label="匿名评分">
          <el-switch v-model="itemForm.anonymous" />
        </el-form-item>
        <el-form-item label="扣分须凭据">
          <el-switch v-model="itemForm.evidenceRequired" />
        </el-form-item>
        <el-form-item label="最多评人数">
          <el-input-number v-model="itemForm.maxEvaluators" :min="0" :step="1" />
          <span style="margin-left: 8px; color: #909399">0 = 不限（互评类用）</span>
        </el-form-item>
        <el-form-item label="排序">
          <el-input-number v-model="itemForm.sort" :min="0" :step="1" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="itemFormVisible = false">取消</el-button>
        <el-button type="primary" @click="saveItem">保存</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { getPerfProjects, getPerfTemplates, getPerfTemplate, getPerfMetrics, getPerfUsers, updatePerfEvaluator, autoBindPerfEvaluators, createPerfTemplateItem, updatePerfTemplateItem, deletePerfTemplateItem, createPerfTemplateReminder } from '@/api/perf'
import { ElMessage, ElMessageBox } from 'element-plus'

defineOptions({ name: 'PerfTemplate' })

const projects = ref([])
const templates = ref([])
const metrics = ref([])
const projectId = ref(null)
const drawerVisible = ref(false)
const detailItems = ref([])
const detailTitle = ref('')

const totalScore = computed(() => detailItems.value.reduce((s, i) => s + (i.maxScore || 0), 0))

const modeText = (m) => ({ data_tier: '数据档位', single: '单人评分', multi_avg: '多人平均', self: '员工自评', hq: '总部核评' }[m] || m)

const loadTemplates = async () => {
  if (!projectId.value) return
  const res = await getPerfTemplates({ projectId: projectId.value })
  if (res.code === 0) templates.value = res.data || []
  const mres = await getPerfMetrics({ projectId: projectId.value })
  if (mres.code === 0) metrics.value = mres.data || []
}

const users = ref([])
const parseIds = (s) => { try { return JSON.parse(s || '[]') } catch { return [] } }
const saveBinding = async (e, v) => {
  const res = await updatePerfEvaluator({ id: e.ID, refIds: JSON.stringify(v || []) })
  if (res.code === 0) ElMessage.success('绑定已保存')
}
const typeText = { role: '按角色', project_all: '全项目互评', self: '本人自评', data_z1: '总部/Z1' }
const projectPositions = computed(() => [...new Set(templates.value.map((t) => t.positionName || t.position).filter(Boolean))])
const saveSuperior = async (e, v) => {
  const res = await updatePerfEvaluator({ id: e.ID, note: v })
  if (res.code === 0) {
    e.note = v
    ElMessage.success('上级岗位已保存')
  }
}
const doAutoBind = async () => {
  const res = await autoBindPerfEvaluators()
  if (res.code === 0) {
    ElMessage.success(`自动绑定完成：新绑定 ${res.data.bound} 条，跳过 ${res.data.skipped} 条`)
    if (currentTemplateId.value) await openDetail({ ID: currentTemplateId.value })
  }
}
const currentTemplateId = ref(null)

const doRemind = async (row) => {
  try {
    await ElMessageBox.confirm(`提醒「${row.positionName}」岗位人员查看最新评分标准？他们会在仪表盘「岗位评分标准」里看到更新提示。`, '提醒本岗位', { type: 'warning' })
  } catch { return }
  const res = await createPerfTemplateReminder({ templateId: row.ID })
  if (res.code === 0) ElMessage.success('已提醒')
}

const itemFormVisible = ref(false)
const itemForm = ref({})
const openItemForm = (row) => {
  if (row && row.ID) {
    itemForm.value = { ...row }
  } else {
    itemForm.value = {
      templateId: currentTemplateId.value, module: '', name: '', maxScore: 0, standard: '',
      scoreMode: 'single', metricId: 0, anonymous: false, evidenceRequired: false,
      tierConfig: '', maxEvaluators: 0, sort: detailItems.value.length + 1
    }
  }
  itemFormVisible.value = true
}
const refreshDetail = async () => {
  if (currentTemplateId.value) await openDetail({ ID: currentTemplateId.value })
}
const saveItem = async () => {
  const payload = { ...itemForm.value }
  delete payload.evaluators
  delete payload.CreatedAt
  delete payload.UpdatedAt
  delete payload.DeletedAt
  const res = payload.ID ? await updatePerfTemplateItem(payload) : await createPerfTemplateItem(payload)
  if (res.code === 0) {
    ElMessage.success('已保存')
    itemFormVisible.value = false
    await refreshDetail()
  }
}
const doDeleteItem = async (row) => {
  try {
    await ElMessageBox.confirm(`确认删除题目「${row.name}」？已被考核周期使用过的题目不能删除。`, '删除题目', { type: 'warning' })
  } catch { return }
  const res = await deletePerfTemplateItem({ id: row.ID })
  if (res.code === 0) {
    ElMessage.success('已删除')
    await refreshDetail()
  }
}

const openDetail = async (row) => {
  currentTemplateId.value = row.ID
  const ures = await getPerfUsers()
  if (ures.code === 0) users.value = ures.data || []
  const res = await getPerfTemplate({ id: row.ID })
  if (res.code === 0) {
    detailItems.value = res.data.items || []
    detailTitle.value = `岗位模板明细 - ${res.data.positionName}`
    drawerVisible.value = true
  }
}

onMounted(async () => {
  const res = await getPerfProjects()
  if (res.code === 0) {
    projects.value = res.data || []
    if (projects.value.length) {
      projectId.value = projects.value[0].ID
      await loadTemplates()
    }
  }
})
</script>
