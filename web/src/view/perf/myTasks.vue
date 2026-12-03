<template>
  <div>
    <div class="gva-table-box">
      <div class="gva-btn-list task-toolbar">
        <span>待评 {{ pendingList.length }} 项 · 已评 {{ doneList.length }} 项</span>
        <el-button type="primary" link icon="refresh" style="margin-left: 8px" @click="load">刷新</el-button>
        <el-button type="success" style="margin-left: auto" @click="toggleMode">
          {{ viewMode === 'list' ? '一题一页' : '返回列表' }}
        </el-button>
      </div>

      <!-- 列表模式 -->
      <div v-if="viewMode === 'list'" class="task-table-wrap">
        <el-table :data="list" style="width: 100%" row-key="ID">
          <el-table-column align="left" label="周期" prop="periodName" width="170" />
          <el-table-column align="left" label="被评人" prop="evaluateeName" width="110" />
          <el-table-column align="left" label="指标" min-width="200">
            <template #default="scope">{{ scope.row.module }} - {{ scope.row.itemName }}</template>
          </el-table-column>
          <el-table-column align="left" label="满分" prop="maxScore" width="60" />
          <el-table-column align="left" label="评分标准" min-width="240">
            <template #default="scope"><span style="white-space: pre-wrap">{{ scope.row.standard }}</span></template>
          </el-table-column>
          <el-table-column align="left" label="状态" width="80">
            <template #default="scope">
              <el-tag :type="scope.row.status === 1 ? 'success' : 'warning'">{{ scope.row.status === 1 ? '已提交' : '待评' }}</el-tag>
            </template>
          </el-table-column>
          <el-table-column align="left" label="操作" width="110">
            <template #default="scope">
              <el-button type="primary" link @click="openScore(scope.row)">{{ scope.row.status === 1 ? '修改' : '评分' }}</el-button>
            </template>
          </el-table-column>
        </el-table>
      </div>

      <!-- 一题一页模式（移动端友好） -->
      <div v-else class="single-wrap">
        <template v-if="currentPending">
          <div class="single-progress">第 {{ singleIdx + 1 }} 题 / 共 {{ pendingList.length }} 题待评（已评 {{ doneList.length }} 项）</div>
          <el-progress :percentage="singlePercent" :stroke-width="8" style="margin: 8px 0 14px" />
          <div class="single-card">
            <div class="single-head"><b>{{ currentPending.periodName }}</b> · 被评人：{{ currentPending.evaluateeName }}</div>
            <div class="single-item">{{ currentPending.module }} - {{ currentPending.itemName }}（满分 {{ currentPending.maxScore }}）</div>
            <div class="single-standard">{{ currentPending.standard }}</div>
            <div style="margin-top: 8px">
              <el-tag v-if="currentPending.anonymous" type="warning" size="small">匿名评分：被评人看不到评分人</el-tag>
              <el-tag v-if="currentPending.evidenceRequired" type="danger" size="small" style="margin-left: 6px">扣分必须写事实凭据</el-tag>
            </div>
            <el-form label-position="top" style="margin-top: 12px">
              <el-form-item label="得分">
                <el-input-number v-model="singleForm.score" :step="0.5" :precision="1" :max="currentPending.maxScore > 0 ? currentPending.maxScore : 0" :min="currentPending.maxScore > 0 ? 0 : -50" size="large" style="width: 100%" />
              </el-form-item>
              <el-form-item label="凭据/备注（必填）">
                <el-input v-model="singleForm.comment" type="textarea" :rows="3" placeholder="扣分时填写事实凭据" />
              </el-form-item>
            </el-form>
            <el-button type="primary" size="large" style="width: 100%" :disabled="submitBlocked(singleForm, currentPending.maxScore)" @click="submitSingle">提交本题</el-button>
            <div v-if="scoreOutOfRange(singleForm, currentPending.maxScore)" style="margin-top: 6px; text-align: center; color: #f56c6c; font-size: 12px">{{ rangeHint(currentPending.maxScore) }}</div>
            <div v-else-if="isEmptyScore(singleForm)" style="margin-top: 6px; text-align: center; color: #909399; font-size: 12px">备注必填：写明评分依据后才能提交</div>
            <div class="single-nav">
              <el-button size="large" :disabled="singleIdx <= 0" @click="moveSingle(-1)">上一题</el-button>
              <el-button size="large" :disabled="singleIdx >= pendingList.length - 1" @click="moveSingle(1)">下一题</el-button>
            </div>
          </div>
        </template>
        <el-empty v-else description="待评题目已全部评完">
          <el-button type="primary" @click="viewMode = 'list'">返回列表查看</el-button>
        </el-empty>
      </div>
    </div>

    <el-dialog v-model="dialogVisible" title="评分" width="min(560px, 94vw)">
      <div style="margin-bottom: 10px">
        <div><b>{{ current.periodName }}</b> · 被评人：{{ current.evaluateeName }}</div>
        <div style="margin-top: 6px">{{ current.module }} - {{ current.itemName }}（满分 {{ current.maxScore }}）</div>
        <div style="margin-top: 6px; color: #606266; white-space: pre-wrap">{{ current.standard }}</div>
        <el-tag v-if="current.anonymous" type="warning" size="small" style="margin-top: 6px">匿名评分：被评人看不到评分人</el-tag>
        <el-tag v-if="current.evidenceRequired" type="danger" size="small" style="margin-left: 6px">扣分必须写事实凭据</el-tag>
      </div>
      <el-form label-width="70px">
        <el-form-item label="得分">
          <el-input-number v-model="scoreForm.score" :step="0.5" :precision="1" :max="current.maxScore > 0 ? current.maxScore : 0" :min="current.maxScore > 0 ? 0 : -50" style="width: 200px" />
        </el-form-item>
        <el-form-item label="凭据/备注（必填）">
          <el-input v-model="scoreForm.comment" type="textarea" :rows="3" placeholder="扣分时填写事实凭据" />
        </el-form-item>
      </el-form>
      <template #footer>
        <span v-if="scoreOutOfRange(scoreForm, current.maxScore)" style="float: left; color: #f56c6c; font-size: 12px; line-height: 32px">{{ rangeHint(current.maxScore) }}</span>
        <span v-else-if="isEmptyScore(scoreForm)" style="float: left; color: #909399; font-size: 12px; line-height: 32px">备注必填：写明评分依据后才能提交</span>
        <el-button @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" :disabled="submitBlocked(scoreForm, current.maxScore)" @click="submit">提交</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import { getMyAssignments, submitPerfScore } from '@/api/perf'

defineOptions({ name: 'PerfMyTasks' })

const list = ref([])
const dialogVisible = ref(false)
const current = ref({})
const scoreForm = ref({ score: 0, comment: '' })

const pendingList = computed(() => list.value.filter((i) => i.status === 0))
const doneList = computed(() => list.value.filter((i) => i.status === 1))

const load = async () => {
  const res = await getMyAssignments()
  if (res.code === 0) list.value = res.data || []
}

// 备注必填：任何分值都必须写明评分依据，否则不可提交
const isEmptyScore = (f) => !(f.comment || '').trim()

// 超限拦截：得分超过满分（或扣分项打了正分/扣过 50）不可提交
const scoreOutOfRange = (f, maxScore) => {
  const s = f.score
  if (s === null || s === undefined || s === '') return false
  return maxScore > 0 ? (s < 0 || s > maxScore) : (s > 0 || s < -50)
}
const rangeHint = (maxScore) => (maxScore > 0 ? `得分不能超过满分 ${maxScore} 分` : '扣分项只能填 0 或负数（最多扣 50 分）')
const submitBlocked = (f, maxScore) => isEmptyScore(f) || scoreOutOfRange(f, maxScore)

const openScore = (row) => {
  current.value = row
  scoreForm.value = { score: row.myScore ?? 0, comment: row.myComment || '' }
  dialogVisible.value = true
}

const submit = async () => {
  if (scoreOutOfRange(scoreForm.value, current.value.maxScore)) {
    ElMessage.error(rangeHint(current.value.maxScore))
    return
  }
  const res = await submitPerfScore({ assignmentId: current.value.ID, score: scoreForm.value.score, comment: scoreForm.value.comment })
  if (res.code === 0) {
    ElMessage.success('提交成功')
    dialogVisible.value = false
    await load()
  }
}

// 一题一页模式
const viewMode = ref('list')
const singleIdx = ref(0)
const singleForm = ref({ score: 0, comment: '' })
const currentPending = computed(() => pendingList.value[singleIdx.value] || null)
const singlePercent = computed(() => {
  const total = pendingList.value.length + doneList.value.length
  return total ? Math.round((doneList.value.length / total) * 100) : 0
})
const fillSingleForm = () => {
  const it = currentPending.value
  singleForm.value = { score: it?.myScore ?? 0, comment: it?.myComment || '' }
}
const toggleMode = () => {
  viewMode.value = viewMode.value === 'list' ? 'single' : 'list'
  if (viewMode.value === 'single') {
    singleIdx.value = 0
    fillSingleForm()
  }
}
const moveSingle = (delta) => {
  const next = singleIdx.value + delta
  if (next < 0 || next >= pendingList.value.length) return
  singleIdx.value = next
  fillSingleForm()
}
const submitSingle = async () => {
  const it = currentPending.value
  if (!it) return
  if (scoreOutOfRange(singleForm.value, it.maxScore)) {
    ElMessage.error(rangeHint(it.maxScore))
    return
  }
  const res = await submitPerfScore({ assignmentId: it.ID, score: singleForm.value.score, comment: singleForm.value.comment })
  if (res.code === 0) {
    ElMessage.success('提交成功')
    await load()
    if (singleIdx.value >= pendingList.value.length) singleIdx.value = Math.max(0, pendingList.value.length - 1)
    fillSingleForm()
  }
}

onMounted(load)
</script>

<style scoped>
.task-toolbar { display: flex; align-items: center; flex-wrap: wrap; gap: 6px; }
.task-table-wrap { overflow-x: auto; }
.single-wrap { max-width: 720px; margin: 0 auto; }
.single-progress { font-size: 14px; color: #606266; }
.single-card { border: 1px solid #e4e7ed; border-radius: 8px; padding: 16px; }
.single-head { font-size: 15px; }
.single-item { margin-top: 8px; font-size: 16px; font-weight: 600; }
.single-standard { margin-top: 8px; color: #606266; white-space: pre-wrap; line-height: 1.6; }
.single-nav { display: flex; gap: 10px; margin-top: 12px; }
.single-nav .el-button { flex: 1; }
@media (max-width: 640px) {
  .single-card { padding: 12px; }
  .single-item { font-size: 15px; }
}
</style>
