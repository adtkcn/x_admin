<!-- 系统缓存 -->
<template>
    <div class="cache">
        <el-card class="border-none!" shadow="never">
            <div>
                <div class="mb-4 lg">基本信息</div>
                <el-row :gutter="20">
                    <el-col :xl="4" :lg="6" :md="8" :sm="12" class="info-item">
                        <div class="info-label">Redis版本</div>
                        <div class="info-value">{{ baseInfo.redis_version }}</div>
                    </el-col>
                    <el-col :xl="4" :lg="6" :md="8" :sm="12" class="info-item">
                        <div class="info-label">运行模式</div>
                        <div class="info-value">
                            {{
                                baseInfo.redis_mode == 'standalone'
                                    ? '单机'
                                    : baseInfo.redis_mode == 'sentinel'
                                      ? '哨兵'
                                      : '集群'
                            }}
                        </div>
                    </el-col>
                    <el-col :xl="4" :lg="6" :md="8" :sm="12" class="info-item">
                        <div class="info-label">端口</div>
                        <div class="info-value">{{ baseInfo.tcp_port }}</div>
                    </el-col>
                    <el-col :xl="4" :lg="6" :md="8" :sm="12" class="info-item">
                        <div class="info-label">客户端数</div>
                        <div class="info-value">{{ baseInfo.connected_clients }}</div>
                    </el-col>
                    <el-col :xl="4" :lg="6" :md="8" :sm="12" class="info-item">
                        <div class="info-label">运行时间(天)</div>
                        <div class="info-value">{{ baseInfo.uptime_in_days }}</div>
                    </el-col>
                    <el-col :xl="4" :lg="6" :md="8" :sm="12" class="info-item">
                        <div class="info-label">使用内存</div>
                        <div class="info-value">{{ baseInfo.used_memory_human }}</div>
                    </el-col>

                    <el-col :xl="4" :lg="6" :md="8" :sm="12" class="info-item">
                        <div class="info-label">内存配置</div>
                        <div class="info-value">{{ baseInfo.maxmemory_human }}</div>
                    </el-col>
                    <el-col :xl="4" :lg="6" :md="8" :sm="12" class="info-item">
                        <div class="info-label">AOF是否开启</div>
                        <div class="info-value">
                            {{ baseInfo.aof_enabled == 0 ? '开启' : '关闭' }}
                        </div>
                    </el-col>
                    <el-col :xl="4" :lg="6" :md="8" :sm="12" class="info-item">
                        <div class="info-label">RDB是否成功</div>
                        <div class="info-value">
                            {{ baseInfo.rdb_last_bgsave_status }}
                        </div>
                    </el-col>
                    <el-col :xl="4" :lg="6" :md="8" :sm="12" class="info-item">
                        <div class="info-label">RDB最后保存</div>
                        <div class="info-value">
                            {{ formatRdbTime(baseInfo.rdb_last_save_time) }}
                        </div>
                    </el-col>
                    <el-col :xl="4" :lg="6" :md="8" :sm="12" class="info-item">
                        <div class="info-label">Key数量</div>
                        <div class="info-value">{{ dbSize }}</div>
                    </el-col>
                    <el-col :xl="4" :lg="6" :md="8" :sm="12" class="info-item">
                        <div class="info-label">网络入/出口</div>
                        <div class="info-value">
                            {{ baseInfo.instantaneous_input_kbps }} KB/s /
                            {{ baseInfo.instantaneous_output_kbps }} KB/s
                        </div>
                    </el-col>
                </el-row>
            </div>
        </el-card>

        <div class="sm:flex">
            <!-- 命令统计 -->
            <el-card class="flex-1 border-none! mt-2" shadow="never">
                <div>
                    <div class="mb-5">命令统计</div>
                    <div class="flex items-center h-[270px]">
                        <echart-component
                            :option="chartOptions.commandChartOption"
                            :autoresize="true"
                        />
                    </div>
                </div>
            </el-card>
        </div>
    </div>
</template>

<script setup lang="ts">
import { systemCache } from '@/api/setting/system'
import type { type_info, type_commandStats, type_dbSize } from '@/api/setting/system'

import { reactive, ref, onMounted, onUnmounted } from 'vue'
// import { ElTable } from 'element-plus'
defineOptions({
    name: 'cache'
})
const baseInfo = ref<type_info>({})
const dbSize = ref<type_dbSize>(0)

const chartOptions = reactive({
    commandChartOption: {
        grid: {
            left: 10,
            right: 20,
            top: 30,
            bottom: 0,
            containLabel: true
        },
        tooltip: {
            trigger: 'axis',
            axisPointer: { type: 'shadow' }
        },
        xAxis: {
            type: 'category',
            data: [] as string[],
            axisLabel: { rotate: 30, interval: 0 }
        },
        yAxis: {
            type: 'value',
            max: 'dataMax'
        },
        series: [
            {
                type: 'bar',
                barWidth: '55%',
                itemStyle: {
                    color: '#1976D2',
                    borderRadius: [4, 4, 0, 0]
                },
                label: {
                    show: true,
                    position: 'top',
                    valueAnimation: true
                },
                data: [] as number[]
            }
        ],
        animationDuration: 0,
        animationDurationUpdate: 800,
        animationEasingUpdate: 'linear'
    }
})

// formatRdbTime 将 Redis INFO 返回的秒级时间戳转为可读时间，缺失返回 '-'
const formatRdbTime = (ts: string | number): string => {
    const sec = Number(ts)
    if (!sec) return '-'
    const d = new Date(sec * 1000)
    const pad = (n: number) => String(n).padStart(2, '0')
    return (
        `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())} ` +
        `${pad(d.getHours())}:${pad(d.getMinutes())}:${pad(d.getSeconds())}`
    )
}

const getSystemCache = async () => {
    try {
        const data = await systemCache()
        baseInfo.value = data.info
        dbSize.value = data.dbSize

        // 命令统计按调用次数排序（值相同时按命令名稳定排序），避免后端 map 随机顺序导致跳动
        const stats = [...data.commandStats].sort((a, b) => {
            const diff = Number(a.value) - Number(b.value)
            return diff !== 0 ? diff : a.name.localeCompare(b.name)
        })
        chartOptions.commandChartOption.xAxis.data = stats.map((s) => s.name)
        chartOptions.commandChartOption.series[0].data = stats.map((s) => Number(s.value))
    } catch (error) {
        console.error('系统缓存信息获取失败:', error)
    }
}

// 进入页面立即加载，并每 10 秒定时刷新缓存监控数据；组件卸载时清理定时器
let cacheTimer: number | undefined

onMounted(() => {
    getSystemCache()
    cacheTimer = window.setInterval(getSystemCache, 2000)
})

onUnmounted(() => {
    if (cacheTimer) window.clearInterval(cacheTimer)
})
</script>

<style scoped>
.el-table .el-table__cell {
    min-width: 120px;
}
.info-item {
    display: flex;
    padding: 12px 0;
    border-bottom: 1px solid #ebeef5;
}

.info-label {
    font-weight: 500;
    margin-bottom: 4px;
    /* color: #303133; */
    width: 110px;
}

.info-value {
    color: #949597;
}
</style>
