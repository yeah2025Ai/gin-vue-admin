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
        <el-table-column align="left" label="操作" width="140">
          <template #default="scope">
            <el-button type="primary" link icon="view" @click="openDetail(scope.row)">查看明细</el-button>
          </template>
        </el-table-column>
      </el-table>
    </div>

    <el-drawer v-model="drawerVisible" :title="detailTitle" size="62%">
      <div style="margin-bottom: 12px">
        <el-button type="primary" size="small" @click="doAutoBind">按备注自动绑定评分人</el-button>
        <span style="margin-left: 8px; color: #909399">备注里写了姓名的（如韩总/孙总）会自动匹配同名昵称账号；也可以在每项里手动改绑</span>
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
              <div>{{ e.note || e.type }}</div>
              <el-select v-if="e.type === 'users' || e.type === 'cross_users'" :model-value="parseIds(e.refIds)" multiple filterable size="small" placeholder="绑定账号" style="width: 210px" @change="(v) => saveBinding(e, v)">
                <el-option v-for="u in users" :key="u.ID" :label="u.nickName || u.username" :value="u.ID" />
              </el-select>
              <el-tag v-else size="small" type="info">{{ e.type }}</el-tag>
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
      </el-table>
      <div style="margin-top: 10px; color: #606266">满分合计：{{ totalScore }} 分</div>
    </el-drawer>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { getPerfProjects, getPerfTemplates, getPerfTemplate, getPerfMetrics, getPerfUsers, updatePerfEvaluator, autoBindPerfEvaluators } from '@/api/perf'
import { ElMessage } from 'element-plus'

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
const doAutoBind = async () => {
  const res = await autoBindPerfEvaluators()
  if (res.code === 0) {
    ElMessage.success(`自动绑定完成：新绑定 ${res.data.bound} 条，跳过 ${res.data.skipped} 条`)
    if (currentTemplateId.value) await openDetail({ ID: currentTemplateId.value })
  }
}
const currentTemplateId = ref(null)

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
