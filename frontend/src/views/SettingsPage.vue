<script setup lang="ts">
import { ref } from 'vue'
import { useMklink } from '../composables/useMklink'
import { useTheme, colorFields } from '../composables/useTheme'

const { showNotice } = useMklink()
const {
  themeMode,
  palette,
  cssFileName,
  cssInjected,
  selectPreset,
  selectCustom,
  setColor,
  importCSSFile,
  reloadCSS,
  removeCSS,
  enableCSS,
} = useTheme()

// 预设按钮：白天/黑夜/自定义（file 模式不占用按钮，通过下方 CSS 区块管理）
const presets: { mode: 'day' | 'night' | 'custom'; label: string }[] = [
  { mode: 'day', label: '白天' },
  { mode: 'night', label: '黑夜' },
  { mode: 'custom', label: '自定义' },
]

function pickPreset(mode: 'day' | 'night' | 'custom') {
  if (mode === 'custom') selectCustom()
  else selectPreset(mode)
}

const importingCSS = ref(false)

async function onImportCSS() {
  if (importingCSS.value) return
  importingCSS.value = true
  try {
    const err = await importCSSFile()
    if (err) showNotice('导入 CSS 失败：' + err)
    else showNotice('已导入配色 CSS', 'success')
  } finally {
    importingCSS.value = false
  }
}

async function onReloadCSS() {
  if (importingCSS.value) return
  importingCSS.value = true
  try {
    const err = await reloadCSS()
    if (err) showNotice('重新加载失败：' + err)
    else showNotice('已重新加载配色 CSS', 'success')
  } finally {
    importingCSS.value = false
  }
}
</script>

<template>
  <section class="flex flex-col gap-4">
    <h2 class="text-base font-semibold leading-tight">配置</h2>

    <!-- 配色方案 -->
    <div class="divider my-0 opacity-60">
      <span class="text-xs font-semibold uppercase tracking-wide opacity-70">配色方案</span>
    </div>
    <p class="text-sm opacity-60">选择界面配色，修改后自动保存并立即生效。</p>
    <div class="join w-full max-w-sm">
      <button
        v-for="preset in presets"
        :key="preset.mode"
        class="btn btn-ghost btn-sm join-item flex-1"
        :class="{ 'btn-active': themeMode === preset.mode }"
        @click="pickPreset(preset.mode)"
      >
        {{ preset.label }}
      </button>
    </div>

    <!-- 自定义调色板：仅自定义模式展示 -->
    <div v-if="themeMode === 'custom'" class="flex max-w-lg flex-col gap-3 rounded-box border border-base-300 bg-base-200 p-4">
      <label v-for="field in colorFields" :key="field.key" class="flex items-center gap-3">
        <input
          type="color"
          class="h-8 w-11 flex-none cursor-pointer rounded border border-base-300 bg-transparent p-0.5"
          :value="palette[field.key]"
          @input="setColor(field.key, $event)"
        />
        <span class="flex min-w-0 flex-col">
          <span class="text-sm">{{ field.label }}</span>
          <code class="text-xs font-normal opacity-60">{{ palette[field.key] }}</code>
        </span>
        <span class="ml-auto text-xs opacity-50">{{ field.hint }}</span>
      </label>
      <p class="text-xs leading-snug opacity-50">4 种基础颜色会自动派生全部界面语义色；背景色会同步到窗口底色。</p>
    </div>

    <!-- 导入 CSS 配色文件 -->
    <div class="divider my-0 pt-2 opacity-60">
      <span class="text-xs font-semibold uppercase tracking-wide opacity-70">导入 CSS</span>
    </div>
    <p class="text-sm opacity-60">
      导入任意 <code class="kbd kbd-xs">.css</code> 文件覆盖界面配色（如自定义 daisyUI 语义色变量）。
      内容会复制为程序内部快照，原文件之后移动或删除不受影响。
    </p>
    <div class="flex max-w-lg flex-col gap-2">
      <button class="btn btn-primary btn-soft btn-sm w-40 gap-1.5" :disabled="importingCSS" @click="onImportCSS">
        <span v-if="importingCSS" class="loading loading-spinner loading-xs"></span>
        <svg v-else class="h-4 w-4" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round">
          <path d="M21 15v4a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2v-4"/><path d="M7 10l5 5 5-5"/><path d="M12 15V3"/>
        </svg>
        {{ importingCSS ? '导入中…' : themeMode === 'file' ? '更换 CSS' : '导入 CSS' }}
      </button>

      <div v-if="cssFileName" class="flex items-center gap-2 rounded-box border border-base-300 bg-base-200 px-3 py-2 text-sm">
        <button
          class="min-w-0 flex-1 truncate text-left"
          :class="cssInjected ? 'opacity-80' : 'cursor-pointer text-primary underline-offset-2 hover:underline'"
          :title="cssInjected ? cssFileName : '点击重新启用'"
          @click="!cssInjected && enableCSS()"
        >
          {{ cssFileName }}<span v-if="!cssInjected" class="text-xs">（已停用，点击启用）</span>
        </button>
        <span v-if="cssInjected" class="badge badge-primary badge-outline badge-sm flex-none">使用中</span>
        <div class="join flex-none">
          <button class="btn btn-ghost btn-xs join-item" title="从原文件重新读取并覆盖快照" @click="onReloadCSS">重新加载</button>
          <button class="btn btn-ghost btn-xs join-item text-error" title="移除 CSS，恢复内置配色" @click="removeCSS">移除</button>
        </div>
      </div>
    </div>
  </section>
</template>
