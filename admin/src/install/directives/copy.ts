/**
 *
 * 指令用法：
 * <div v-copy="复制的文本"></div>
 */
import type { Directive, DirectiveBinding } from 'vue'
import feedback from '@/utils/feedback'
import useClipboard from 'vue-clipboard3'
const clipboard = 'data-clipboard-text'

function mounted(el: HTMLElement, binding: DirectiveBinding<string>) {
    el.setAttribute(clipboard, binding.value)
    const { toClipboard } = useClipboard()

    el.onclick = () => {
        toClipboard(el.getAttribute(clipboard)!)
            .then(() => {
                feedback.msgSuccess('复制成功')
            })
            .catch(() => {
                feedback.msgError('复制失败')
            })
    }
}
export const vCopy: Directive<HTMLElement, string> = {
    mounted: mounted,
    updated: (el: HTMLElement, binding: DirectiveBinding<string>) => {
        el.setAttribute(clipboard, binding.value)
    }
}
export default vCopy
