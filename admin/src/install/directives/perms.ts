/**
 * v-perms 操作权限处理,数组同时满足才会显示
 * 指令用法：
 *  <el-button v-perms="['admin:auth:menu:edit']">编辑</el-button>
 * 函数用法：
 *  import { hasPerms } from '@/install/directives/perms'
 *  <el-button v-if="hasPerms(['admin:auth:menu:edit'])">编辑</el-button>
 */
import type { Directive, DirectiveBinding } from 'vue'
import useUserStore from '@/stores/modules/user'

const ALL_PERMISSION = '*' // 具有所有权限

/**
 * 函数式判断权限：拥有所有权限(*)或同时满足传入的所有权限
 * @param value 权限标识数组
 */
export function hasPerms(value: string[]): boolean {
    if (!Array.isArray(value) || value.length === 0) {
        return true
    }
    const permissions = useUserStore().perms
    if (permissions.includes(ALL_PERMISSION)) {
        return true
    }
    // 需满足所有条件
    return value.every((item) => permissions.includes(item))
}

function update(el: HTMLElement, binding: DirectiveBinding<string[]>) {
    const { value } = binding
    if (!Array.isArray(value)) {
        throw new Error(`like v-perms="['auth:menu:edit']"`)
    }
    if (!hasPerms(value) && el.parentNode) {
        el.parentNode.removeChild(el)
    }
}

export const vPerms: Directive<HTMLElement, string[]> = {
    mounted: update,
    updated: update
}
export default vPerms
