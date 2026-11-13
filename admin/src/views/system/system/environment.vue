<!-- 系统环境 -->
<template>
    <div class="system-environment" v-loading="loading">
        <div class="env-switch">
            <el-tabs v-model="activeIp" type="card" class="env-switch__tabs">
                <el-tab-pane v-for="ip in ips" :key="ip" :label="ip" :name="ip"></el-tab-pane>
            </el-tabs>
        </div>

        <div class="lg:flex">
            <el-card class="border-none! flex-1 mb-4 lg:mr-4" shadow="never">
                <div>CPU</div>
                <div class="mt-4">
                    <div class="h-[160px]">
                        <echart-component
                            :option="gaugeOption(info.cpu.usage || 0)"
                            :autoresize="true"
                        />
                    </div>
                    <div class="mt-2 text-center text-sm">核心数：{{ info.cpu.cpu_num }}</div>
                </div>
            </el-card>
            <el-card class="border-none! flex-1 mb-4 lg:mr-4" shadow="never">
                <div>内存</div>
                <div class="mt-4">
                    <div class="h-[160px]">
                        <echart-component
                            :option="gaugeOption(info.mem.usage || 0)"
                            :autoresize="true"
                        />
                    </div>
                    <div class="mt-2 text-center text-sm">
                        {{ info.mem.used }} GB / {{ info.mem.total }} GB
                    </div>
                </div>
            </el-card>
            <el-card class="border-none! flex-1 mb-4" shadow="never">
                <div>硬盘状态</div>
                <div class="mt-4">
                    <div class="h-[160px]">
                        <echart-component
                            :option="gaugeOption(info.disk.usage || 0)"
                            :autoresize="true"
                        />
                    </div>
                    <div class="mt-2 text-center text-sm">
                        {{ info.disk.used }} / {{ info.disk.total }}
                    </div>
                    <div
                        class="text-center text-xs text-tx-regular truncate"
                        :title="info.disk.dirName"
                    >
                        {{ info.disk.dirName }}
                    </div>
                </div>
            </el-card>
        </div>
        <el-card class="border-none!" shadow="never">
            <div>服务器信息</div>
            <div class="mt-4">
                <vxe-table :data="[info.sys]" :row-config="{ keyField: 'computerName' }" border>
                    <vxe-column field="computerName" title="服务器名称" min-width="150" />
                    <!-- <vxe-column field="computerIp" title="服务器IP" min-width="120" /> -->
                    <vxe-column field="osName" title="操作系统" min-width="100" />
                    <vxe-column field="osArch" title="系统架构" min-width="100" />
                    <vxe-column field="userDir" title="项目路径" min-width="250" />
                </vxe-table>
            </div>
        </el-card>

        <el-card shadow="never" class="border-none! mt-4">
            <div>go环境信息</div>
            <div class="mt-4">
                <vxe-table :data="[info.go]" :row-config="{ keyField: 'name' }" border>
                    <vxe-column field="name" title="go名称" min-width="120" />
                    <vxe-column field="startTime" title="启动时间" min-width="120" />
                    <!-- <vxe-column field="home" title="安装路径" min-width="120" /> -->
                    <vxe-column field="inputArgs" title="运行参数" min-width="120" />
                    <vxe-column field="version" title="go版本" min-width="120" />
                    <vxe-column field="runTime" title="运行时长" min-width="120" />
                </vxe-table>
            </div>
        </el-card>
    </div>
</template>

<script lang="ts" setup>
import { ref, onBeforeUnmount, computed } from 'vue'
import { systemInfo } from '@/api/setting/system'
defineOptions({
    name: 'environment'
})
const loading = ref(true)
const result = ref<Record<string, any>>({})
const ips = computed(() => {
    return Object.keys(result.value)
})
const activeIp = ref<string>('')
const info = computed(() => {
    if (result.value && activeIp.value && result.value[activeIp.value]) {
        return result.value[activeIp.value]
    }
    return {
        cpu: {} as any,
        disk: {} as any,
        go: {},
        mem: {} as any,
        sys: {}
    }
})

// 生成仪表盘配置（百分比 0-100）
const gaugeOption = (value: number, color = '#1976D2') => ({
    series: [
        {
            type: 'gauge',
            min: 0,
            max: 100,
            radius: '95%',
            progress: { show: true, width: 12, itemStyle: { color } },
            axisLine: { lineStyle: { width: 12, color: [[1, '#ebeef5']] } },
            axisTick: { show: false },
            splitLine: { length: 8, lineStyle: { width: 1, color: '#dcdfe6' } },
            axisLabel: { distance: 12, fontSize: 9, color: '#909399' },
            pointer: { width: 4, itemStyle: { color } },
            anchor: { show: true, size: 10, itemStyle: { color } },
            detail: {
                valueAnimation: true,
                formatter: '{value}%',
                fontSize: 15,
                color: '#303133',
                offsetCenter: [0, '72%']
            },
            data: [{ value: value || 0 }]
        }
    ]
})

const getSystemInfo = async () => {
    try {
        // loading.value = true
        const data = await systemInfo()
        result.value = data || {}
        if (activeIp.value == '' && ips.value.length > 0) {
            activeIp.value = ips.value[0]
        }
        loading.value = false
    } catch (error) {
        console.error('系统环境信息获取失败:', error)
        loading.value = false
    }
}

getSystemInfo()
const timer = setInterval(() => {
    getSystemInfo()
}, 2000)
onBeforeUnmount(() => {
    clearInterval(timer)
})
</script>

<style lang="scss" scoped>
.env-switch {
    background-color: var(--el-bg-color);
    margin-bottom: 15px;
}
</style>
