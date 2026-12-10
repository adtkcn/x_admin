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

/**
 * @author Jason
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

/**
 * @author Jason
 * @description 应用 Element Plus 主题色，只覆盖 primary 及其派生色，写入 documentElement
 * @param color 基础色，如 #4A5DFF
 * @param isDark 是否使用暗色模式的派生规则
 */
export const applyTheme = (color: string, isDark = false): void => {
    const rules = isDark ? DARK_COLOR_RULES : LIGHT_COLOR_RULES
    setCssVar('--el-color-primary', color)
    for (const [level, { target, amount }] of Object.entries(rules)) {
        setCssVar(
            `--el-color-primary-${level}`,
            colord(color).mix(target, amount, 'rgb').toRgbString()
        )
    }
}
