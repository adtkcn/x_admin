// src/types/vue-directives.d.ts

import { vLoading } from 'element-plus'
import { vPerms } from '@/install/directives/perms'
import { vCopy } from '@/install/directives/copy'

declare module 'vue' {
    export interface GlobalDirectives {
        // 关键点：指令名需要以 'v' 为前缀，并转换为驼峰命名
        // 如果指令注册为 'perms'，这里就是 'vPerms'
        vPerms: typeof vPerms
        vCopy: typeof vCopy
        vLoading: typeof vLoading
    }
}

export {}
