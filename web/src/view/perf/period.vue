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
        <el-table-column align="left" label="月份" prop="yearMonth" width="100" />
        <el-table-column align="left" label="名称" prop="name" min-width="200" />
        <el-table-column align="left" label="项目" width="160">
          <template #default="scope">{{ projectName(scope.row.projectId) }}</template>
        </el-table-column>
        <el-table-column align="left" label="状态" width="110">
          <template #default="scope">{{ statusText(scope.row.status) }}</template>
        </el-table-column>
        <el-table-column align="left" label="操作" width="120">
          <template #default="scope">
            <el-button type="primary" link icon="edit" @click="openEdit(scope.row)">编辑</el-button>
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
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import { getPerfProjects, getPerfPeriods, createPerfPeriod, updatePerfPeriod } from '@/api/perf'

defineOptions({ name: 'PerfPeriod' })

const projects = ref([])
const periods = ref([])
const projectId = ref(null)
const dialogVisible = ref(false)
const form = ref({ ID: 0, projectId: null, yearMonth: '', name: '', status: 0 })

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

onMounted(async () => {
  const res = await getPerfProjects()
  if (res.code === 0) projects.value = res.data || []
  await loadPeriods()
})
</script>
