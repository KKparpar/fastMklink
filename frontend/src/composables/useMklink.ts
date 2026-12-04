import { computed, ref } from 'vue'
import {
  MklinkService,
  type HistoryEntry,
  type LinkRequest,
  type LinkResult,
} from '../../bindings/changeme'

export type LinkType = 'file' | 'directory' | 'junction' | 'hard'
export type NoticeTone = 'warning' | 'error' | 'success'

export interface SourceItem {
  path: string
  name: string
  isDir: boolean
}

export const linkTypes: { value: LinkType; label: string; flag: string; hint: string }[] = [
  { value: 'file', label: '文件符号链接', flag: 'mklink', hint: '指向单个文件' },
  { value: 'directory', label: '目录符号链接', flag: '/D', hint: '指向文件夹' },
  { value: 'junction', label: '目录联接', flag: '/J', hint: '无需管理员权限' },
  { value: 'hard', label: '硬链接', flag: '/H', hint: '同一磁盘内的文件' },
]

export function basename(path: string): string {
  const parts = path.replace(/\//g, '\\').split('\\').filter(Boolean)
  return parts[parts.length - 1] || path
}

export function dirname(path: string): string {
  const normalized = path.replace(/\//g, '\\')
  const index = normalized.lastIndexOf('\\')
  return index > 0 ? normalized.slice(0, index) : ''
}

export function joinPath(dir: string, name: string): string {
  const cleanDir = dir.replace(/[\\/]+$/, '')
  return cleanDir ? `${cleanDir}\\${name}` : name
}

export function typeLabel(type: string): string {
  return linkTypes.find((item) => item.value === type)?.label || type
}

// 模块级单例：创建页与历史页共享同一份状态
const sources = ref<SourceItem[]>([])
const manualPath = ref('')
const targetDir = ref('')
const linkName = ref('')
const linkType = ref<LinkType>('file')
const results = ref<LinkResult[]>([])
const history = ref<HistoryEntry[]>([])
const busy = ref(false)

// 权限自检结果（null = 尚未完成）
const privilege = ref<{ CanSymlink: boolean; IsAdmin: boolean; DevMode: boolean } | null>(null)
const bannerDismissed = ref(false)

// 名称冲突弹窗（dialog 元素命令式控制，null = 无冲突数据）
const conflictOpen = ref(false)
const conflictName = ref('')

const noticeText = ref('')
const noticeTone = ref<NoticeTone>('warning')
const noticeVisible = ref(false)
let noticeTimer: ReturnType<typeof setTimeout>

const successCount = computed(() => results.value.filter((item) => item.Success).length)
const activeType = computed(() => linkTypes.find((item) => item.value === linkType.value)!)

const previewLink = computed(() => {
  if (!sources.value.length) return ''
  return joinPath(targetDir.value, linkName.value.trim() || sources.value[0].name)
})

const previewCommand = computed(() => {
  if (!sources.value.length) return ''
  const flag = activeType.value.flag
  return [flag === 'mklink' ? 'mklink' : `mklink ${flag}`, `"${previewLink.value}"`, `"${sources.value[0].path}"`].join(' ')
})

function showNotice(message: string, tone: NoticeTone = 'warning') {
  noticeText.value = message
  noticeTone.value = tone
  noticeVisible.value = true
  clearTimeout(noticeTimer)
  noticeTimer = setTimeout(() => (noticeVisible.value = false), 4000)
}

function rememberSettings() {
  try {
    localStorage.setItem('fastmklink:targetDir', targetDir.value)
    localStorage.setItem('fastmklink:linkType', linkType.value)
  } catch {
    // localStorage 不可用时忽略即可
  }
}

function restoreSettings() {
  try {
    targetDir.value = localStorage.getItem('fastmklink:targetDir') || ''
    const savedType = localStorage.getItem('fastmklink:linkType') as LinkType | null
    if (savedType && linkTypes.some((item) => item.value === savedType)) linkType.value = savedType
  } catch {
    // 忽略
  }
}

function adjustTypeForSource(item: SourceItem) {
  if (item.isDir && (linkType.value === 'file' || linkType.value === 'hard')) linkType.value = 'directory'
  if (!item.isDir && (linkType.value === 'directory' || linkType.value === 'junction')) linkType.value = 'file'
}

async function addPaths(paths: string[] | null) {
  // 一次只创建一个链接：只取第一个有效路径
  const candidates = (paths || []).map((path) => path.trim()).filter(Boolean)
  if (!candidates.length) return
  if (sources.value.length) {
    showNotice('一次只支持创建一条链接，请先移除当前源路径', 'warning')
    return
  }
  const info = await MklinkService.InspectPath(candidates[0])
  if (!info.Exists) {
    showNotice(`路径不存在：${candidates[0]}`, 'error')
    return
  }
  sources.value = [{ path: info.Path, name: info.Name, isDir: info.IsDir }]
  noticeVisible.value = false
  adjustTypeForSource(sources.value[0])
  if (!targetDir.value) targetDir.value = dirname(info.Path)
  if (!linkName.value) linkName.value = info.Name
  rememberSettings()
}

async function pickFiles() {
  const paths = await MklinkService.PickFiles(sources.value[0]?.path || targetDir.value, false)
  await addPaths(paths)
}

async function pickFolders() {
  const paths = await MklinkService.PickFolders(sources.value[0]?.path || targetDir.value, false)
  await addPaths(paths)
}

async function addManualPath() {
  const path = manualPath.value.trim()
  if (!path) return
  await addPaths([path])
  manualPath.value = ''
}

function removeSource() {
  sources.value = []
  linkName.value = ''
}

async function pickTargetDir() {
  const path = await MklinkService.PickTargetDirectory(targetDir.value || sources.value[0]?.path || '')
  if (path) {
    targetDir.value = path
    rememberSettings()
  }
}

function setLinkType(value: LinkType) {
  linkType.value = value
  rememberSettings()
}

async function createLinks() {
  if (!sources.value.length) {
    showNotice('请先选择要链接的文件或文件夹', 'error')
    return
  }
  if (!targetDir.value.trim()) {
    showNotice('请选择链接存放的目录', 'error')
    return
  }
  if (!linkName.value.trim()) {
    showNotice('请填写链接名称', 'error')
    return
  }

  busy.value = true
  noticeVisible.value = false
  try {
    const source = sources.value[0]
    const requests: LinkRequest[] = [
      {
        Target: source.path,
        Link: joinPath(targetDir.value, linkName.value.trim()),
        Type: linkType.value,
      },
    ]
    results.value = (await MklinkService.CreateBatch(requests)) || []
    const first = results.value[0]
    if (first?.Conflict) {
      // 名称冲突：停止创建（不记结果），弹窗提供重试（自动换名）/取消
      results.value = []
      conflictName.value = linkName.value.trim()
      conflictOpen.value = true
      return
    }
    await loadHistory()
    rememberSettings()
    const ok = successCount.value
    if (ok > 0) {
      showNotice('链接创建成功', 'success')
    } else {
      showNotice(first?.Message || '创建失败，请查看结果详情', 'error')
    }
  } catch (error) {
    showNotice(`创建失败：${error}`, 'error')
  } finally {
    busy.value = false
  }
}

function cancelConflict() {
  conflictOpen.value = false
  showNotice('已取消创建', 'warning')
}

async function retryConflict(preferredName?: string) {
  // 用不冲突的新名称填入表单，再走一次正常创建流程
  const newName = (preferredName || '').trim()
  if (newName) linkName.value = newName
  conflictOpen.value = false
  await createLinks()
}

async function loadHistory() {
  try {
    history.value = (await MklinkService.GetHistory()) || []
  } catch {
    // 历史记录读取失败不影响主流程
  }
}

async function reuse(entry: HistoryEntry) {
  const info = await MklinkService.InspectPath(entry.Target)
  sources.value = [
    {
      path: info.Exists ? info.Path : entry.Target,
      name: info.Name || basename(entry.Target),
      isDir: info.IsDir,
    },
  ]
  linkType.value = (entry.Type || 'file') as LinkType
  targetDir.value = dirname(entry.Link)
  linkName.value = basename(entry.Link)
  results.value = []
  noticeVisible.value = false
}

async function reveal(path: string) {
  try {
    await MklinkService.RevealPath(path)
  } catch (error) {
    showNotice(`无法定位：${error}`, 'error')
  }
}

async function removeHistoryItem(id: string) {
  await MklinkService.RemoveHistory(id)
  await loadHistory()
}

async function clearHistory() {
  if (!window.confirm('确定清空全部历史记录吗？')) return
  await MklinkService.ClearHistory()
  await loadHistory()
}

async function copyCommand() {
  if (!previewCommand.value) return
  try {
    await navigator.clipboard.writeText(previewCommand.value)
  } catch {
    const textarea = document.createElement('textarea')
    textarea.value = previewCommand.value
    document.body.appendChild(textarea)
    textarea.select()
    document.execCommand('copy')
    textarea.remove()
  }
}

/** 在 App 挂载时调用一次：恢复偏好、加载历史、自检符号链接权限。 */
function initMklink() {
  restoreSettings()
  loadHistory()
  checkPrivilege()
}

async function checkPrivilege() {
  try {
    privilege.value = await MklinkService.CheckPrivilege()
  } catch {
    // 自检失败不打扰用户
  }
}

async function restartAsAdmin() {
  try {
    await MklinkService.RestartAsAdmin()
  } catch (error) {
    showNotice(`重启失败：${error}`, 'error')
  }
}

export function useMklink() {
  return {
    // 状态
    sources,
    manualPath,
    targetDir,
    linkName,
    linkType,
    results,
    history,
    busy,
    noticeText,
    noticeTone,
    noticeVisible,
    privilege,
    bannerDismissed,
    conflictOpen,
    conflictName,
    // 派生
    successCount,
    previewLink,
    previewCommand,
    // 动作
    showNotice,
    pickFiles,
    pickFolders,
    addManualPath,
    addPaths,
    removeSource,
    pickTargetDir,
    setLinkType,
    createLinks,
    loadHistory,
    reuse,
    reveal,
    removeHistoryItem,
    clearHistory,
    copyCommand,
    checkPrivilege,
    restartAsAdmin,
    cancelConflict,
    retryConflict,
    initMklink,
  }
}
