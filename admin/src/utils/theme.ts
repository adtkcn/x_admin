import { colord, extend } from 'colord'
import mixPlugin from 'colord/plugins/mix'

extend([mixPlugin])

/** 混色规则：target 为混入的目标色，amount 为混入比例 */
type MixRule = { target: string; amount: number }

/** 亮色模式下各档位颜色的派生规则 */
const LIGHT_COLOR_RULES: Record<string, MixRule> = {
    'dark-2': { target: '#000', amount: 0.2 },
    'light-3': { target: '#fff', amount: 0.3 },
    'light-5': { target: '#fff', amount: 0.5 },
    'light-7': { target: '#fff', amount: 0.7 },
    'light-8': { target: '#fff', amount: 0.8 },
    'light-9': { target: '#fff', amount: 0.9 }
}

/** 暗色模式下各档位颜色的派生规则 */
const DARK_COLOR_RULES: Record<string, MixRule> = {
    'light-3': { target: '#000', amount: 0.2 },
    'light-5': { target: '#000', amount: 0.3 },
    'light-7': { target: '#000', amount: 0.5 },
    'light-8': { target: '#000', amount: 0.6 },
    'light-9': { target: '#000', amount: 0.7 },
    'dark-2': { target: '#fff', amount: 0.2 }
}

/** 主题样式节点的 id，重复调用 setTheme 时复用该节点 */
const THEME_STYLE_ID = 'theme-vars'

/** 主题色配置：key 为 Element Plus 颜色类型，value 为基础色 */
type ThemeColorOptions = Record<string, string>
/** CSS 变量名到变量值的映射 */
type CssVars = Record<string, string>

/**
 * @description 生成某个颜色类型对应的 Element Plus CSS 变量（值已解析为可用的颜色）
 * @param color 基础色，如 #409EFF
 * @param colorType 颜色类型，如 primary、success、warning、danger、error、info
 * @param isDark 是否使用暗色模式的派生规则
 */
export const generateVars = (color: string, colorType = 'primary', isDark = false): CssVars => {
    const rules = isDark ? DARK_COLOR_RULES : LIGHT_COLOR_RULES
    const vars: CssVars = {
        [`--el-color-${colorType}`]: color
    }
    for (const [level, { target, amount }] of Object.entries(rules)) {
        let colorStr = colord(color).mix(target, amount, 'rgb').toRgbString()
        vars[`--el-color-${colorType}-${level}`] = colorStr
    }
    return vars
}

/**
 * @description 设置单个 CSS 变量
 * @param key CSS 变量名，如 --color-primary
 * @param value 变量值，如 #f40
 * @param target 目标元素，默认为 document.documentElement
 * @example
 * setCssVar('--color-primary', '#f40')
 * setCssVar('--color-primary', '#f40', someElement)
 */
export const setCssVar = (
    key: string,
    value: string,
    target: HTMLElement = document.documentElement
): void => {
    target.style.setProperty(key, value)
}

/** 将 CSS 变量序列化为 :root 规则 */
const buildThemeCss = (vars: CssVars): string => {
    const declarations = Object.entries(vars)
        .map(([name, value]) => `${name}:${value};`)
        .join('')
    return `:root{${declarations}}`
}

/**
 * @description 设置 Element Plus 主题色，生成的变量统一写入 id 为 theme-vars 的 style 节点
 * @param colorOptions 颜色类型到基础色的映射，如 { primary: '#409EFF', success: '#67C23A' }
 * @param isDark 是否使用暗色模式的派生规则
 * @example
 * setTheme({ primary: '#409EFF', success: '#67C23A' })
 * setTheme({ primary: '#409EFF' }, true)
 */
export const setTheme = (colorOptions: ThemeColorOptions, isDark = false): void => {
    const themeVars: CssVars = {}
    for (const [colorType, color] of Object.entries(colorOptions)) {
        Object.assign(themeVars, generateVars(color, colorType, isDark))
    }

    let style = document.getElementById(THEME_STYLE_ID)
    if (!style) {
        style = document.createElement('style')
        style.id = THEME_STYLE_ID
        document.head.append(style)
    }
    style.textContent = buildThemeCss(themeVars)
}
