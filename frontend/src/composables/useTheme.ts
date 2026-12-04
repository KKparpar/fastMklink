import { reactive, ref } from 'vue'
import {
  DAY_PALETTE,
  NIGHT_PALETTE,
  applyTheme,
  loadTheme,
  saveTheme,
  type Palette,
  type ThemeMode,
} from '../theme'
import { MklinkService } from '../../bindings/changeme'

export interface ColorField {
  key: keyof Palette
  label: string
  hint: string
}

export const colorFields: ColorField[] = [
  { key: 'bg', label: '背景', hint: '页面底色' },
  { key: 'surface', label: '面板', hint: '卡片与输入框' },
  { key: 'text', label: '文字', hint: '正文与标题' },
  { key: 'accent', label: '强调色', hint: '按钮与高亮' },
]

// 模块级单例：主题状态跨组件共享
const themeMode = ref<ThemeMode>('day')
const palette = reactive<Palette>({ ...DAY_PALETTE })

// 导入的配色 CSS：内容 + 文件名/原路径（展示与重新加载用）。快照存于 %APPDATA%\fastMklink\theme.css
const cssFileName = ref('')
const cssInjected = ref(false)
let cssText = ''
let cssSource = ''

function saveCurrentTheme() {
  saveTheme({
    mode: themeMode.value,
    palette: { ...palette },
    cssName: cssFileName.value || undefined,
    cssSource: cssSource || undefined,
  })
}

function syncWindowBackground() {
  if (themeMode.value === 'file') return // 底色由用户 CSS 决定，无法解析为 hex，跳过同步
  MklinkService.SetWindowBackground(palette.bg).catch(() => {
    // 原生窗口背景色同步失败不影响页面配色
  })
}

/** 把 CSS 注入/清空 <style id="imported-css">（内容不含 JS，注入安全）。仅在 file 模式注入，切走即清除。 */
function applyCustomCSS() {
  cssInjected.value = themeMode.value === 'file' && Boolean(cssText)
  const existing = document.getElementById('imported-css')
  if (!cssInjected.value) {
    existing?.remove()
    return
  }
  let el = existing as HTMLStyleElement | null
  if (!el) {
    el = document.createElement('style')
    el.id = 'imported-css'
    document.head.appendChild(el)
  }
  el.textContent = cssText
}

function applyCurrentTheme() {
  applyTheme(themeMode.value, palette)
  applyCustomCSS()
  saveCurrentTheme()
  syncWindowBackground()
}

/** 在 App 挂载时调用一次：恢复已保存的主题（含已导入的 CSS 快照）并同步窗口背景。 */
async function initTheme() {
  const saved = loadTheme()
  themeMode.value = saved.mode
  Object.assign(palette, saved.palette)
  cssFileName.value = saved.cssName ?? ''
  cssSource = saved.cssSource ?? ''
  if (cssFileName.value || saved.mode === 'file') {
    // 只要导入过就恢复快照内容，供「已停用 → 点击启用」使用
    let content = ''
    try {
      content = (await MklinkService.ReadThemeCSS()) ?? ''
    } catch {
      content = ''
    }
    cssText = content
    if (!content && saved.mode === 'file') {
      // 快照丢失且当前正使用 file 模式时退回自定义模式（保留调色板）
      themeMode.value = 'custom'
      cssFileName.value = ''
      cssSource = ''
    }
  }
  applyTheme(themeMode.value, palette)
  applyCustomCSS()
  syncWindowBackground()
}

/** 弹出文件对话框选择 .css 并导入为快照，成功后切到 file 模式。返回错误信息，成功返回空串。 */
async function importCSSFile(): Promise<string> {
  const source = await MklinkService.PickCSSFile()
  if (!source) return '' // 用户取消
  try {
    const content = await MklinkService.ImportThemeCSS(source)
    if (!content) return '导入失败：无法读取文件内容'
    cssText = content
    cssFileName.value = source.replace(/^.*[\\/]/, '')
    cssSource = source
    themeMode.value = 'file'
    applyCurrentTheme()
    return ''
  } catch (e) {
    return String(e instanceof Error ? e.message : e)
  }
}

/** 从原文件路径重新读取并覆盖快照；原文件已移动/删除时回退为读快照。返回错误信息，成功返回空串。 */
async function reloadCSS(): Promise<string> {
  if (!cssSource) return '尚未导入 CSS 文件'
  try {
    const content = await MklinkService.ImportThemeCSS(cssSource)
    if (content) {
      cssText = content
      applyCurrentTheme()
      return ''
    }
  } catch {
    // 原文件已移动/删除等，回退到 AppDATA 快照
  }
  try {
    const snapshot = (await MklinkService.ReadThemeCSS()) ?? ''
    if (!snapshot) return '原文件与快照均不可用，请重新导入'
    cssText = snapshot
    applyCurrentTheme()
    return ''
  } catch (e) {
    return String(e instanceof Error ? e.message : e)
  }
}

/** 移除导入的 CSS：删快照、清注入、回到自定义模式（沿用当前调色板）。 */
function removeCSS() {
  cssText = ''
  cssFileName.value = ''
  cssSource = ''
  cssInjected.value = false
  themeMode.value = 'custom'
  MklinkService.RemoveThemeCSS().catch(() => {
    // 快照删除失败不阻塞前端恢复内置配色
  })
  applyCurrentTheme()
}

/** 重新启用已导入但被切走的 CSS（内容仍在内存/快照中，无需重新选文件）。 */
function enableCSS() {
  if (!cssText || themeMode.value === 'file') return
  themeMode.value = 'file'
  applyCurrentTheme()
}

function selectPreset(mode: 'day' | 'night') {
  themeMode.value = mode
  Object.assign(palette, mode === 'day' ? DAY_PALETTE : NIGHT_PALETTE)
  applyCurrentTheme()
}

/** 进入自定义模式：保留当前调色板作为编辑起点。 */
function selectCustom() {
  themeMode.value = 'custom'
  applyCurrentTheme()
}

function setColor(key: keyof Palette, event: Event) {
  palette[key] = (event.target as HTMLInputElement).value
  themeMode.value = 'custom'
  applyCurrentTheme()
}

export function useTheme() {
  return {
    themeMode,
    palette,
    cssFileName,
    cssInjected,
    colorFields,
    initTheme,
    applyCurrentTheme,
    selectPreset,
    selectCustom,
    setColor,
    importCSSFile,
    reloadCSS,
    removeCSS,
    enableCSS,
  }
}
