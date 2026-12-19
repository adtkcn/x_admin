<template>
    <div class="setting-drawer">
        <el-drawer
            v-model="showDrawer"
            append-to-body
            direction="rtl"
            size="250px"
            title="主题设置"
        >
            <div class="setting-item mb-5">
                <span class="text-tx-secondary">风格设置</span>
                <div class="flex mt-4 cursor-pointer">
                    <div
                        class="mr-4 flex relative text-primary"
                        v-for="item in sidebarThemeList"
                        :key="item.type"
                        @click="sidebarTheme = item.type"
                    >
                        <img :src="item.image" width="52" height="36" alt="主题预览" />
                        <icon
                            v-if="sidebarTheme == item.type"
                            class="icon-select"
                            name="el-icon-Select"
                        />
                    </div>
                </div>
            </div>
            <div class="setting-item mb-5 flex justify-between items-center">
                <span class="text-tx-secondary">主题颜色</span>
                <div>
                    <el-color-picker v-model="theme" :predefine="predefineColors" />
                </div>
            </div>
            <div class="setting-item mb-5 flex justify-between items-center">
                <span class="text-tx-secondary">开启黑暗模式</span>
                <div>
                    <el-switch v-model="darkMode" />
                </div>
            </div>
            <div class="setting-item mb-5 flex justify-between items-center">
                <span class="text-tx-secondary">开启多页签栏</span>
                <div>
                    <el-switch
                        v-model="openMultipleTabs"
                        :active-value="true"
                        :inactive-value="false"
                    />
                </div>
            </div>
            <div class="setting-item mb-5 flex justify-between items-center">
                <span class="text-tx-secondary">只展开一个一级菜单</span>
                <div>
                    <el-switch
                        v-model="isUniqueOpened"
                        :active-value="true"
                        :inactive-value="false"
                    />
                </div>
            </div>
            <div class="setting-item mb-5 flex justify-between items-center">
                <div class="text-tx-secondary flex-none mr-3">菜单栏宽度</div>
                <div>
                    <el-input-number v-model="sideWidth" :min="180" :max="250" />
                </div>
            </div>
            <div class="setting-item mb-5 flex justify-between items-center">
                <div class="text-tx-secondary flex-none mr-3">显示LOGO</div>
                <div>
                    <el-switch v-model="showLogo" :active-value="true" :inactive-value="false" />
                </div>
            </div>
            <div class="setting-item mb-5 flex justify-between items-center">
                <div class="text-tx-secondary flex-none mr-3">显示面包屑</div>
                <div>
                    <el-switch v-model="showCrumb" :active-value="true" :inactive-value="false" />
                </div>
            </div>
            <div class="setting-item mb-5 flex justify-between items-center">
                <el-button @click="resetTheme">重置主题</el-button>
            </div>
        </el-drawer>
    </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { storeToRefs } from 'pinia'
import useSettingStore from '@/stores/modules/setting'
import { isDark } from '@/hooks/useTheme'
import theme_light from '@/assets/images/theme_white.png'
import theme_dark from '@/assets/images/theme_black.png'

const settingStore = useSettingStore()
const {
    theme,
    sidebarTheme,
    showDrawer,
    openMultipleTabs,
    isUniqueOpened,
    sideWidth,
    showLogo,
    showCrumb
} = storeToRefs(settingStore)

const darkMode = computed({
    get: () => isDark.value,
    set: (value) => (isDark.value = value)
})

const predefineColors = ['#409EFF', '#28C76F', '#EA5455', '#FF9F43', '#01CFE8', '#4A5DFF']
const sidebarThemeList = [
    {
        type: 'dark',
        image: theme_dark
    },
    {
        type: 'light',
        image: theme_light
    }
]

const resetTheme = () => {
    isDark.value = false
    settingStore.resetTheme()
}
</script>

<style lang="scss" scoped>
.icon-select {
    position: absolute;
    left: 50%;
    top: 50%;

    transform: translate(-50%, -50%);
}
</style>
