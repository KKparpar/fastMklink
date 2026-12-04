<script setup lang="ts">
import { onMounted, onUnmounted, ref, watch } from 'vue'
import { MklinkService } from '../../bindings/changeme'
import { linkTypes, useMklink } from '../composables/useMklink'

const {
  sources,
  manualPath,
  targetDir,
  linkName,
  linkType,
  results,
  busy,
  successCount,
  previewCommand,
  conflictOpen,
  conflictName,
  pickFiles,
  pickFolders,
  addManualPath,
  removeSource,
  pickTargetDir,
  setLinkType,
  createLinks,
  reveal,
  copyCommand,
  cancelConflict,
  retryConflict,
} = useMklink()

// 名称冲突对话框（daisyUI modal + dialog 元素）
const conflictDialog = ref<HTMLDialogElement | null>(null)
const suggestedName = ref('')
watch(conflictOpen, async (open) => {
  if (open) {
    // 打开时预取一个不冲突的新名称供用户预览
    suggestedName.value = ''
    conflictDialog.value?.showModal()
    try {
      suggestedName.value = await MklinkService.SuggestUniqueName(targetDir.value, conflictName.value)
    } catch {
      suggestedName.value = ''
    }
  } else {
    conflictDialog.value?.close()
  }
})

// 复制按钮文案状态（仅本页使用，保持组件内局部）
const copied = ref(false)
let copyTimer: ReturnType<typeof setTimeout>

async function onCopyCommand() {
  await copyCommand()
  if (!previewCommand.value) return
  copied.value = true
  clearTimeout(copyTimer)
  copyTimer = setTimeout(() => (copied.value = false), 1500)
}

async function onCreate() {
  await createLinks()
}

function onKeydown(event: KeyboardEvent) {
  if ((event.ctrlKey || event.metaKey) && event.key === 'Enter') {
    event.preventDefault()
    onCreate()
  }
}

onMounted(() => window.addEventListener('keydown', onKeydown))
onUnmounted(() => window.removeEventListener('keydown', onKeydown))
</script>

<template>
  <div class="flex flex-col gap-6">
    <!-- 步骤 1：源路径 -->
    <section class="flex flex-col gap-4">
      <h2 class="text-base font-semibold leading-tight">源路径</h2>

      <!-- 已选源：隐藏其它添加方式，只保留当前源条目 -->
      <ul v-if="sources.length" class="list rounded-box border border-base-300">
        <li v-for="item in sources" :key="item.path" class="list-row">
          <span class="text-lg leading-none">{{ item.isDir ? '📁' : '📄' }}</span>
          <div class="list-col-grow cursor-default" :title="item.path">
            <strong class="block truncate text-sm">{{ item.name }}</strong>
            <small class="block truncate text-xs opacity-60">{{ item.path }}</small>
          </div>
          <span class="badge badge-outline badge-sm font-normal">{{ item.isDir ? '文件夹' : '文件' }}</span>
          <button class="btn btn-ghost btn-sm" @click="removeSource()">更换</button>
        </li>
      </ul>

      <template v-else>
        <div class="flex flex-wrap gap-2">
          <button class="btn btn-outline btn-sm gap-1.5" @click="pickFiles">
            <svg class="h-4 w-4" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8"><path d="M14 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8z"/><path d="M14 2v6h6"/></svg>
            选择文件
          </button>
          <button class="btn btn-outline btn-sm gap-1.5" @click="pickFolders">
            <svg class="h-4 w-4" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8"><path d="M3 7a2 2 0 0 1 2-2h4l2 2h8a2 2 0 0 1 2 2v9a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2z"/></svg>
            选择文件夹
          </button>
        </div>

        <div
          data-file-drop-target
          class="flex flex-col items-center gap-1.5 rounded-box border-2 border-dashed border-base-300 px-4 py-6 text-center transition-colors hover:border-primary"
        >
          <svg class="h-6 w-6 opacity-50" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round">
            <path d="M12 16V4"/><path d="m7 9 5-5 5 5"/><path d="M4 16v2a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2v-2"/>
          </svg>
          <span class="text-sm opacity-70">把文件或文件夹从资源管理器拖到这里，也可以直接添加</span>
        </div>

        <div class="join w-full">
          <input
            v-model="manualPath"
            class="input input-bordered input-sm join-item w-full"
            type="text"
            placeholder="或者粘贴路径后回车"
            @keydown.enter.prevent="addManualPath"
          />
          <button class="btn btn-sm join-item" @click="addManualPath">添加路径</button>
        </div>
      </template>
    </section>

    <div class="divider my-0 py-0 text-base-content/30"></div>

    <!-- 步骤 2：链接设置 -->
    <section class="flex flex-col gap-4">
      <h2 class="text-base font-semibold leading-tight">链接设置</h2>

      <fieldset class="fieldset">
        <legend class="fieldset-legend">链接类型</legend>
        <div class="grid grid-cols-4 gap-2">
          <button
            v-for="item in linkTypes"
            :key="item.value"
            class="btn h-auto min-h-0 flex-col items-start gap-0.5 py-2.5 text-left"
            :class="linkType === item.value ? 'btn-primary btn-soft' : 'btn-ghost border border-base-300'"
            @click="setLinkType(item.value)"
          >
            <span class="text-sm font-semibold">{{ item.label }}</span>
            <span class="text-xs font-normal opacity-70">{{ item.hint }}</span>
            <kbd class="kbd kbd-xs mt-0.5">{{ item.flag }}</kbd>
          </button>
        </div>
      </fieldset>

      <fieldset class="fieldset">
        <legend class="fieldset-legend">链接存放目录</legend>
        <div class="join w-full">
          <input
            id="target-dir"
            v-model="targetDir"
            class="input input-bordered join-item w-full"
            type="text"
            placeholder="例如 D:\Links"
          />
          <button class="btn join-item" @click="pickTargetDir">浏览…</button>
          <button v-if="targetDir" class="btn btn-square join-item" title="在资源管理器中打开" @click="reveal(targetDir)">↗</button>
        </div>
      </fieldset>

      <fieldset class="fieldset">
        <legend class="fieldset-legend">链接名称</legend>
        <input
          id="link-name"
          v-model="linkName"
          class="input input-bordered w-full"
          type="text"
          :disabled="!sources.length"
          :placeholder="sources.length ? '默认与源名称相同' : '请先选择源路径'"
        />
      </fieldset>

      <div class="rounded-box bg-base-300/60 p-3">
        <div class="mb-1.5 flex items-center justify-between">
          <span class="text-xs font-semibold uppercase tracking-wide opacity-60">命令预览</span>
          <button class="btn btn-ghost btn-xs" @click="onCopyCommand">{{ copied ? '已复制' : '复制' }}</button>
        </div>
        <code class="block break-all font-mono text-xs">{{ previewCommand || '选择源路径后显示' }}</code>
      </div>
    </section>

    <!-- 操作区 -->
    <div class="flex flex-wrap items-center justify-end gap-3">
      <button class="btn btn-primary btn-soft gap-2" :disabled="busy" @click="onCreate">
        <template v-if="busy">
          <span class="loading loading-spinner loading-sm"></span>
          创建中…
        </template>
        <template v-else>
          创建链接
          <span class="inline-flex items-center gap-1 text-xs font-normal opacity-80">
            <kbd class="kbd kbd-xs">Ctrl</kbd>+<kbd class="kbd kbd-xs">Enter</kbd>
          </span>
        </template>
      </button>
    </div>

    <!-- 创建结果 -->
    <section v-if="results.length" class="flex flex-col gap-4">
      <div class="flex items-center gap-3">
        <span class="flex h-8 w-8 flex-none items-center justify-center rounded-full bg-success text-sm font-bold text-success-content">✓</span>
        <div>
          <h2 class="text-base font-semibold leading-tight">创建结果</h2>
          <p class="text-sm opacity-70">{{ successCount }} / {{ results.length }} 条成功</p>
        </div>
      </div>

      <div
        v-for="(result, index) in results"
        :key="index"
        class="alert max-w-none py-3"
        :class="result.Success ? 'alert-success' : 'alert-error'"
      >
        <div class="flex flex-col items-start gap-1">
          <span class="flex items-center gap-2 font-semibold">
            <span v-if="result.Success">✓</span>
            <span v-else>✕</span>
            {{ result.Message }}
          </span>
          <span class="break-all text-xs opacity-80">{{ result.Link }}</span>
          <code v-if="result.Command" class="break-all font-mono text-xs opacity-70">{{ result.Command }}</code>
          <p v-if="result.Output" class="whitespace-pre-wrap text-xs opacity-70">{{ result.Output }}</p>
        </div>
      </div>
    </section>

    <!-- 名称冲突对话框：停止创建，提供重试 / 取消 -->
    <dialog ref="conflictDialog" class="modal">
      <div class="modal-box">
        <h3 class="text-lg font-bold">链接名称冲突</h3>
        <p class="py-4 text-sm leading-relaxed">
          目录中已存在同名文件 <code class="break-all">{{ conflictName }}</code>，已停止创建。
          <template v-if="suggestedName && suggestedName !== conflictName">
            点击「重试」将改用新名称
            <code class="text-success">{{ suggestedName }}</code> 继续创建。
          </template>
        </p>
        <div class="modal-action">
          <button class="btn btn-ghost" @click="cancelConflict">取消</button>
          <button class="btn btn-primary btn-soft" @click="retryConflict(suggestedName)">重试</button>
        </div>
      </div>
      <div class="modal-backdrop">
        <button @click="cancelConflict">关闭</button>
      </div>
    </dialog>
  </div>
</template>
