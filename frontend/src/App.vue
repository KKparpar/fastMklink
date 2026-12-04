<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref } from 'vue'
import { Events } from '@wailsio/runtime'
import { FilesDropped } from '../bindings/events'
import Sidebar from './components/Sidebar.vue'
import CreatePage from './views/CreatePage.vue'
import HistoryPage from './views/HistoryPage.vue'
import SettingsPage from './views/SettingsPage.vue'
import { useMklink } from './composables/useMklink'
import { useTheme } from './composables/useTheme'

type Page = 'create' | 'history' | 'settings'

const activePage = ref<Page>('create')

const {
  noticeText,
  noticeTone,
  noticeVisible,
  privilege,
  bannerDismissed,
  addPaths,
  restartAsAdmin,
  initMklink,
} = useMklink()
const { initTheme } = useTheme()

const noticeAlertClass = computed(() =>
  noticeTone.value === 'success'
    ? 'alert-success'
    : noticeTone.value === 'error'
      ? 'alert-error'
      : 'alert-warning',
)

// 权限横幅：自检完成且无符号链接权限、且未被用户关闭时显示
const privilegeBanner = computed(() => {
  const info = privilege.value
  if (!info || info.CanSymlink || bannerDismissed.value) return null
  if (!info.DevMode) {
    return '当前无法创建符号链接。建议开启 Windows「开发者模式」（设置 → 系统 → 对于高级用户），或以管理员身份重新运行本程序。目录联接（/J）和硬链接（/H）不受影响。'
  }
  return '开发者模式已开启，但当前目录可能拒绝创建符号链接（例如受保护位置或其他用户的目录）。可尝试以管理员身份重新运行，或改用目录联接（/J）。'
})

let unsubscribeDrop: (() => void) | undefined

onMounted(() => {
  initTheme()
  initMklink()
  // 拖放全局有效：不管当前在哪一页，拖入都会加到源列表
  unsubscribeDrop = Events.On(FilesDropped, (event) => {
    if (event.data?.length) {
      activePage.value = 'create'
      addPaths(event.data)
    }
  })
})

onUnmounted(() => {
  unsubscribeDrop?.()
})
</script>

<template>
  <div class="flex min-h-screen bg-base-100 text-base-content">
    <Sidebar :active-page="activePage" @navigate="activePage = $event" />

    <!-- 主内容区 -->
    <div class="flex min-w-0 flex-1 flex-col">
      <main class="mx-auto flex w-full flex-1 flex-col px-8 py-6">
        <!-- 权限提示横幅 -->
        <div v-if="privilegeBanner" role="alert" class="alert alert-warning alert-soft mb-6 items-start">
          <svg class="h-5 w-5 flex-none" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M10.29 3.86 1.82 18a2 2 0 0 0 1.71 3h16.94a2 2 0 0 0 1.71-3L13.71 3.86a2 2 0 0 0-3.42 0z"/><line x1="12" y1="9" x2="12" y2="13"/><line x1="12" y1="17" x2="12.01" y2="17"/></svg>
          <div class="flex flex-col gap-2">
            <span class="text-sm leading-relaxed">{{ privilegeBanner }}</span>
            <div class="flex flex-wrap gap-2">
              <button v-if="!privilege?.IsAdmin" class="btn btn-primary btn-soft btn-xs" @click="restartAsAdmin">以管理员身份重启</button>
              <button class="btn btn-ghost btn-xs" @click="bannerDismissed = true">本次不再提示</button>
            </div>
          </div>
        </div>

        <CreatePage v-if="activePage === 'create'" />
        <HistoryPage v-else-if="activePage === 'history'" @goto-create="activePage = 'create'" />
        <SettingsPage v-else />
      </main>

      <footer class="mx-auto w-full px-8 pb-6">
        <p class="text-center text-xs leading-relaxed opacity-50">
          符号链接需要管理员权限或 Windows 开发者模式；目录联接（/J）与硬链接（/H）通常无需提权。
        </p>
      </footer>
    </div>

    <!-- 通知 -->
    <div class="toast toast-end">
      <div v-if="noticeVisible" class="alert w-auto max-w-md text-sm" :class="noticeAlertClass" role="status" aria-live="polite">
        <span class="whitespace-pre-wrap">{{ noticeText }}</span>
      </div>
    </div>
  </div>
</template>
