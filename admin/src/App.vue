<script setup lang="ts">
import { onMounted, watch } from 'vue'

import { RouterView } from 'vue-router'

import { useWindowSize, useThrottleFn } from '@vueuse/core'
// import zhCn from "element-plus/lib/locale/lang/zh-cn";
import zhCn from 'element-plus/es/locale/lang/zh-cn.mjs'
import useAppStore from './stores/modules/app'
import useSettingStore from './stores/modules/setting'
import { ScreenEnum } from './enums/appEnums'
import { applyTheme } from './utils/theme'
import { isDark } from './hooks/useTheme'
const appStore = useAppStore()
const settingStore = useSettingStore()
const elConfig = {
    zIndex: 3000,
    locale: zhCn
}
watch(
    [() => settingStore.theme, isDark],
    ([color, dark]) => applyTheme(color, dark),
    { immediate: true }
)

onMounted(async () => {
    // 获取配置
    const data: any = await appStore.getConfig()
    // 设置网站logo
    let favicon: HTMLLinkElement = document.querySelector('link[rel="icon"]')!
    if (favicon) {
        favicon.href = data.webFavicon
        return
    }
    favicon = document.createElement('link')
    favicon.rel = 'icon'
    favicon.href = data.webFavicon
    document.head.appendChild(favicon)
})

const { width } = useWindowSize()
watch(
    width,
    useThrottleFn((value) => {
        if (value > ScreenEnum.SM) {
            appStore.setMobile(false)
            appStore.toggleCollapsed(false)
        } else {
            appStore.setMobile(true)
            appStore.toggleCollapsed(true)
        }
        if (value < ScreenEnum.MD) {
            appStore.toggleCollapsed(true)
        }
    }),
    {
        immediate: true
    }
)
</script>

<template>
    <el-config-provider
        :locale="elConfig.locale"
        :z-index="elConfig.zIndex"
        :empty-values="[null, undefined]"
    >
        <router-view />
    </el-config-provider>
</template>

<style></style>
