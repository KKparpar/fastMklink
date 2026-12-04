export type ThemeMode = 'day' | 'night' | 'custom' | 'file'

export interface Palette {
  bg: string
  surface: string
  text: string
  accent: string
}

export interface ThemeState {
  mode: ThemeMode
  palette: Palette
  /** 导入 CSS 的文件名（仅展示用，内容快照在 %APPDATA%\fastMklink\theme.css） */
  cssName?: string
  /** 导入时的原文件路径，「重新加载」时从该路径重新读取 */
  cssSource?: string
}

export const DAY_PALETTE: Palette = {
  bg: '#f4f7fb',
  surface: '#ffffff',
  text: '#1e293b',
  accent: '#2563eb',
}

export const NIGHT_PALETTE: Palette = {
  bg: '#0f172a',
  surface: '#172033',
  text: '#e2e8f0',
  accent: '#60a5fa',
}

const STORAGE_KEY = 'fastmklink:theme'
const KEYS: (keyof Palette)[] = ['bg', 'surface', 'text', 'accent']

export function defaultTheme(): ThemeState {
  return { mode: 'day', palette: { ...DAY_PALETTE } }
}

export function loadTheme(): ThemeState {
  try {
    const raw = localStorage.getItem(STORAGE_KEY)
    if (!raw) return defaultTheme()
    const parsed = JSON.parse(raw) as Partial<ThemeState>
    const mode = parsed.mode
    if (mode !== 'day' && mode !== 'night' && mode !== 'custom' && mode !== 'file') return defaultTheme()
    const palette = { ...DAY_PALETTE }
    for (const key of KEYS) {
      const value = parsed.palette?.[key]
      if (typeof value === 'string' && /^#[0-9a-f]{6}$/i.test(value.trim())) {
        palette[key] = value.trim().toLowerCase()
      }
    }
    return { mode, palette }
  } catch {
    return defaultTheme()
  }
}

export function saveTheme(state: ThemeState) {
  try {
    localStorage.setItem(STORAGE_KEY, JSON.stringify(state))
  } catch {
    // localStorage 不可用时忽略
  }
}

function normalizeHex(color: string): string {
  const value = color.trim().replace(/^#/, '')
  if (/^[0-9a-f]{3}$/i.test(value)) {
    return '#' + value.split('').map((char) => char + char).join('').toLowerCase()
  }
  if (/^[0-9a-f]{6}$/i.test(value)) return '#' + value.toLowerCase()
  return '#000000'
}

function toRgb(color: string): [number, number, number] {
  const hex = normalizeHex(color).slice(1)
  return [
    parseInt(hex.slice(0, 2), 16),
    parseInt(hex.slice(2, 4), 16),
    parseInt(hex.slice(4, 6), 16),
  ]
}

function toHex(r: number, g: number, b: number): string {
  const part = (value: number) => Math.max(0, Math.min(255, Math.round(value))).toString(16).padStart(2, '0')
  return '#' + part(r) + part(g) + part(b)
}

/** 在 colorA 中混入 weight 比例的 colorB。 */
function mix(colorA: string, colorB: string, weight: number): string {
  const a = toRgb(colorA)
  const b = toRgb(colorB)
  return toHex(
    a[0] * (1 - weight) + b[0] * weight,
    a[1] * (1 - weight) + b[1] * weight,
    a[2] * (1 - weight) + b[2] * weight,
  )
}

function isDark(color: string): boolean {
  const [r, g, b] = toRgb(color)
  return (r * 299 + g * 587 + b * 114) / 1000 < 128
}

const CUSTOM_VARS = [
  '--color-base-100', '--color-base-200', '--color-base-300', '--color-base-content',
  '--color-primary', '--color-primary-content',
  '--color-secondary', '--color-secondary-content',
  '--color-accent', '--color-accent-content',
  '--color-neutral', '--color-neutral-content',
  '--color-info', '--color-info-content',
  '--color-success', '--color-success-content',
  '--color-warning', '--color-warning-content',
  '--color-error', '--color-error-content',
  '--color-scheme',
] as const

/**
 * 应用配色。白天/黑夜直接切换 daisyUI 主题（样式已在 style.css 定制），
 * 自定义模式把 4 个基础颜色展开成 daisyUI 语义色变量写入根节点，
 * file 模式（导入 CSS）借用 custom 主题的回退值，由注入的样式表覆盖，
 * 因此要清掉内联变量——内联优先级高于样式表，不清会压住用户 CSS。
 */
export function applyTheme(mode: ThemeMode, palette: Palette) {
  const root = document.documentElement

  if (mode !== 'custom') {
    // file 模式挂在 custom 主题上，借它的完整回退值，由注入的用户 CSS 覆盖
    const themeName = mode === 'day' ? 'light' : mode === 'night' ? 'dark' : 'custom'
    root.setAttribute('data-theme', themeName)
    for (const name of CUSTOM_VARS) root.style.removeProperty(name)
    return
  }

  root.setAttribute('data-theme', 'custom')
  const dark = isDark(palette.bg)
  const white = '#ffffff'
  const ink = '#0b1220'
  const vars: Record<string, string> = {
    '--color-base-100': palette.bg,
    '--color-base-200': palette.surface,
    '--color-base-300': mix(palette.surface, palette.text, 0.16),
    '--color-base-content': palette.text,
    '--color-primary': palette.accent,
    '--color-primary-content': isDark(palette.accent) ? white : mix(palette.accent, ink, 0.86),
    '--color-secondary': mix(palette.accent, dark ? '#2dd4bf' : '#0f766e', 0.6),
    '--color-secondary-content': dark ? ink : white,
    '--color-accent': mix(palette.accent, dark ? '#a78bfa' : '#7c3aed', 0.55),
    '--color-accent-content': dark ? ink : white,
    '--color-neutral': mix(palette.text, palette.surface, 0.25),
    '--color-neutral-content': dark ? palette.bg : white,
    '--color-info': dark ? '#38bdf8' : '#0284c7',
    '--color-info-content': dark ? ink : white,
    '--color-success': dark ? '#34d399' : '#059669',
    '--color-success-content': dark ? ink : white,
    '--color-warning': dark ? '#fbbf24' : '#d97706',
    '--color-warning-content': dark ? ink : white,
    '--color-error': dark ? '#f87171' : '#dc2626',
    '--color-error-content': dark ? ink : white,
    '--color-scheme': dark ? 'dark' : 'light',
  }
  for (const [name, value] of Object.entries(vars)) root.style.setProperty(name, value)
}
