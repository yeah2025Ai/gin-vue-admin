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
    </div>
  </div>
</template>

<script setup>
  import { computed } from 'vue'
  import { useRouter } from 'vue-router'
  import { Tickets, Calendar, Document, User, Avatar, Menu as MenuIcon } from '@element-plus/icons-vue'
  import { useUserStore } from '@/pinia/modules/user'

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
</script>
