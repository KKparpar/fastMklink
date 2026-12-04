<script setup lang="ts">
import { basename, typeLabel, useMklink } from '../composables/useMklink'

const emit = defineEmits<{
  (e: 'goto-create'): void
}>()

const { history, reuse, reveal, removeHistoryItem, clearHistory } = useMklink()

async function onReuse(entry: (typeof history.value)[number]) {
  await reuse(entry)
  emit('goto-create')
}
</script>

<template>
  <section class="flex flex-col gap-4">
    <div class="flex items-center justify-between gap-3">
      <h2 class="text-base font-semibold leading-tight">历史记录</h2>
      <button v-if="history.length" class="btn btn-ghost btn-sm text-error" @click="clearHistory">清空</button>
    </div>

    <ul v-if="history.length" class="list rounded-box border border-base-300 text-sm">
      <li v-for="entry in history" :key="entry.ID" class="list-row hover:bg-base-200">
        <span :class="entry.Success ? 'text-success' : 'text-error'" class="text-base leading-none">
          {{ entry.Success ? '●' : '○' }}
        </span>
        <div class="list-col-grow cursor-pointer" @click="onReuse(entry)">
          <div class="flex flex-wrap items-center gap-2">
            <strong class="truncate">{{ basename(entry.Link) }}</strong>
            <span class="badge badge-neutral badge-sm font-normal">{{ typeLabel(entry.Type) }}</span>
          </div>
          <small class="block truncate opacity-60" :title="`${entry.Target} → ${entry.Link}`">
            {{ entry.Target }} <span class="opacity-70">→</span> {{ entry.Link }}
          </small>
        </div>
        <span class="text-xs whitespace-nowrap opacity-50">{{ entry.CreatedAt }}</span>
        <div class="flex-none">
          <div class="join">
            <button class="btn btn-ghost btn-xs join-item" @click="reveal(entry.Link)">定位</button>
            <button class="btn btn-ghost btn-xs join-item" @click="removeHistoryItem(entry.ID)">删除</button>
          </div>
        </div>
      </li>
    </ul>
    <div v-else class="flex flex-col items-center gap-3 py-16 text-center">
      <svg class="h-10 w-10 opacity-30" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round"><path d="M3 12a9 9 0 1 0 3-6.7L3 8"/><path d="M3 3v5h5"/><path d="M12 8v4l3 3"/></svg>
      <p class="text-sm opacity-50">还没有创建记录，去「创建链接」页面试试吧</p>
      <button class="btn btn-primary btn-soft btn-sm" @click="emit('goto-create')">开始创建</button>
    </div>
  </section>
</template>
