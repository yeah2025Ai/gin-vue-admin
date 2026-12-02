<template>
  <div>
    <div class="gva-table-box">
      <div class="gva-btn-list">
        <span>待评 {{ pendingList.length }} 项 · 已评 {{ doneList.length }} 项</span>
        <el-button type="primary" link icon="refresh" style="margin-left: 8px" @click="load">刷新</el-button>
      </div>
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

    <el-dialog v-model="dialogVisible" title="评分" width="560px">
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
        <el-form-item label="凭据/备注">
          <el-input v-model="scoreForm.comment" type="textarea" :rows="3" placeholder="扣分时填写事实凭据" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" @click="submit">提交</el-button>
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

const openScore = (row) => {
  current.value = row
  scoreForm.value = { score: row.myScore ?? 0, comment: row.myComment || '' }
  dialogVisible.value = true
}

const submit = async () => {
  const res = await submitPerfScore({ assignmentId: current.value.ID, score: scoreForm.value.score, comment: scoreForm.value.comment })
  if (res.code === 0) {
    ElMessage.success('提交成功')
    dialogVisible.value = false
    await load()
  }
}

onMounted(load)
</script>
