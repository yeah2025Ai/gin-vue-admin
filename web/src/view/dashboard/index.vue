<template>
  <div class="h-full gva-container2 overflow-auto bg-slate-50/60 dark:bg-slate-900">
    <div class="space-y-4 p-4 lg:p-6">
      <section
        class="relative overflow-hidden rounded-xl border border-slate-200/80 bg-white px-5 py-6 shadow-sm dark:border-slate-700 dark:bg-slate-800"
      >
        <p class="text-xs tracking-[0.2em] text-slate-500 dark:text-slate-400">DASHBOARD</p>
        <h1 class="mt-2 text-xl font-semibold text-slate-900 dark:text-slate-100 lg:text-2xl">
          欢迎回来，{{ nickName }}
        </h1>
        <p class="mt-2 text-sm text-slate-600 dark:text-slate-300">
          {{ today }} · 人事绩效考核系统
        </p>
      </section>

      <section
        class="rounded-xl border border-slate-200/80 bg-white px-5 py-5 shadow-sm dark:border-slate-700 dark:bg-slate-800"
      >
        <h2 class="mb-3 text-sm font-medium text-slate-700 dark:text-slate-200">快捷功能</h2>
        <div class="grid grid-cols-2 gap-3 sm:grid-cols-3 xl:grid-cols-4">
          <button
            v-for="item in visibleShortcuts"
            :key="item.name"
            type="button"
            class="group flex items-center gap-3 rounded-lg border border-slate-200 bg-white p-3 text-left transition hover:border-[var(--el-color-primary)] hover:shadow-sm dark:border-slate-700 dark:bg-slate-800"
            @click="go(item)"
          >
            <span
              class="flex h-9 w-9 shrink-0 items-center justify-center rounded-md bg-slate-100 text-slate-700 transition-colors group-hover:bg-[var(--el-color-primary)] group-hover:text-white dark:bg-slate-700 dark:text-slate-200"
            >
              <el-icon><component :is="item.icon" /></el-icon>
            </span>
            <span class="min-w-0">
              <span class="block truncate text-sm text-slate-800 dark:text-slate-100">{{ item.title }}</span>
              <span class="block truncate text-xs text-slate-400">{{ item.desc }}</span>
            </span>
          </button>
        </div>
        <p v-if="!visibleShortcuts.length" class="text-sm text-slate-400">暂无可用入口</p>
      </section>

      <section
        class="rounded-xl border border-slate-200/80 bg-white px-5 py-5 shadow-sm dark:border-slate-700 dark:bg-slate-800"
      >
        <h2 class="mb-1 text-sm font-medium text-slate-700 dark:text-slate-200">岗位评分标准</h2>
        <p class="mb-3 text-xs text-slate-400">开始评分前先预览各岗位的打分项目；人事更新标准并发出提醒后，对应岗位会带「已更新提醒」标记</p>
        <div v-for="g in standardGroups" :key="g.projectId" class="mb-4">
          <p class="mb-2 text-xs font-medium tracking-wide text-slate-500 dark:text-slate-400">{{ g.projectName }}</p>
          <el-collapse v-model="openStandards">
            <el-collapse-item v-for="t in g.templates" :key="t.templateId" :name="t.templateId">
              <template #title>
                <span class="text-sm text-slate-800 dark:text-slate-100">{{ t.positionName }}</span>
                <span class="ml-2 text-xs text-slate-400">满分 {{ t.totalScore }} 分 · {{ t.items.length }} 项</span>
                <el-tag v-if="t.isMine" type="success" size="small" class="ml-2">我的岗位</el-tag>
                <el-tag v-if="t.remindedAt" type="warning" size="small" class="ml-2">已更新提醒 · {{ fmtTime(t.remindedAt) }}</el-tag>
              </template>
              <div v-for="(it, idx) in t.items" :key="idx" class="border-b border-slate-100 py-2 last:border-0 dark:border-slate-700">
                <div class="text-sm text-slate-700 dark:text-slate-200">
                  {{ it.module }} - {{ it.name }}
                  <span class="text-xs text-slate-400">（{{ it.maxScore }} 分 · {{ modeText(it.scoreMode) }}）</span>
                  <el-tag v-if="it.anonymous" type="warning" size="small" class="ml-1">匿名</el-tag>
                  <el-tag v-if="it.evidenceRequired" type="danger" size="small" class="ml-1">扣分须凭据</el-tag>
                </div>
                <div class="mt-1 whitespace-pre-wrap text-xs leading-5 text-slate-500 dark:text-slate-400">{{ it.standard }}</div>
              </div>
            </el-collapse-item>
          </el-collapse>
        </div>
        <p v-if="!standardGroups.length" class="text-sm text-slate-400">暂无评分标准</p>
      </section>
    </div>
  </div>
</template>

<script setup>
  import { computed, ref, onMounted } from 'vue'
  import { useRouter } from 'vue-router'
  import { Tickets, Calendar, Document, User, Avatar, Menu as MenuIcon } from '@element-plus/icons-vue'
  import { useUserStore } from '@/pinia/modules/user'
  import { getPerfStandards } from '@/api/perf'

  const router = useRouter()
  const userStore = useUserStore()

  const nickName = computed(() => userStore.userInfo?.nickName || '')
  const today = computed(() => {
    const d = new Date()
    const week = ['日', '一', '二', '三', '四', '五', '六'][d.getDay()]
    return `${d.getFullYear()}年${d.getMonth() + 1}月${d.getDate()}日 星期${week}`
  })

  // 快捷入口写死在前端（GVA 不支持后台配置），按当前账号实际拥有的路由过滤显示
  const shortcuts = [
    { name: 'perfMyTasks', title: '我的待评', desc: '去给同事打分', icon: Tickets },
    { name: 'perfPeriod', title: '考核周期', desc: '周期与名单管理', icon: Calendar },
    { name: 'perfTemplate', title: '绩效模板', desc: '岗位考核模板', icon: Document },
    { name: 'user', title: '用户管理', desc: '账号与角色分配', icon: User },
    { name: 'authority', title: '角色管理', desc: '角色与权限', icon: Avatar },
    { name: 'menu', title: '菜单管理', desc: '菜单配置', icon: MenuIcon }
  ]
  const visibleShortcuts = computed(() =>
    shortcuts.filter((s) => router.hasRoute(s.name))
  )

  const go = (item) => {
    router.push({ name: item.name })
  }

  // 岗位评分标准：全部岗位可预览，我的岗位默认展开并置顶标记
  const standardGroups = ref([])
  const openStandards = ref([])
  const modeText = (m) => ({ data_tier: '数据档位', single: '单人评分', multi_avg: '多人平均', self: '员工自评', hq: '总部核评' }[m] || m)
  const fmtTime = (s) => {
    if (!s) return ''
    const d = new Date(s)
    const p = (n) => String(n).padStart(2, '0')
    return `${p(d.getMonth() + 1)}-${p(d.getDate())} ${p(d.getHours())}:${p(d.getMinutes())}`
  }
  onMounted(async () => {
    const res = await getPerfStandards()
    if (res.code !== 0 || !Array.isArray(res.data)) return
    const groups = []
    const byProject = {}
    for (const t of res.data) {
      if (!byProject[t.projectId]) {
        byProject[t.projectId] = { projectId: t.projectId, projectName: t.projectName, templates: [] }
        groups.push(byProject[t.projectId])
      }
      byProject[t.projectId].templates.push(t)
      if (t.isMine) openStandards.value.push(t.templateId)
    }
    standardGroups.value = groups
  })
</script>
