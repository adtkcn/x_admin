<!-- 登录日志 -->
<template>
    <div class="login-log">
        <el-card class="border-none!" shadow="never">
            <el-form
                class="ls-form mb-[-16px]"
                :model="formData"
                inline
                label-width="80px"
                label-position="left"
            >
                <el-form-item label="管理员" class="w-[300px]">
                    <el-input
                        placeholder="请输入"
                        v-model="formData.email"
                        clearable
                        @keyup.enter="resetPage"
                    />
                </el-form-item>

                <el-form-item label="执行状态" class="w-[300px]">
                    <el-select
                        v-model="formData.status"
                        placeholder="请选择"
                        :empty-values="[null, undefined]"
                    >
                        <el-option
                            v-for="(item, index) in statusOptions"
                            :key="index"
                            :label="item.label"
                            :value="item.value"
                        />
                    </el-select>
                </el-form-item>

                <el-form-item label="登录时间" class="w-[370px]">
                    <daterange-picker
                        v-model:startTime="formData.start_time"
                        v-model:endTime="formData.end_time"
                    />
                </el-form-item>

                <el-form-item>
                    <el-button type="primary" @click="resetPage">查询</el-button>
                    <el-button @click="resetParams">重置</el-button>
                </el-form-item>
            </el-form>
        </el-card>

        <el-card class="border-none! mt-4" shadow="never" v-loading="pager.loading">
            <div style="height: calc(100vh - 330px)">
                <vxe-table
                    :data="pager.lists"
                    height="100%"
                    :row-config="{ keyField: 'id' }"
                    :border="'inner'"
                >
                    <vxe-column title="序号" min-width="60">
                        <template #default="{ rowIndex }">{{ handleIndex(rowIndex) }}</template>
                    </vxe-column>
                    <vxe-column title="管理员" field="email" min-width="160" />
                    <vxe-column title="来源IP" field="ip" min-width="160" />
                    <vxe-column title="操作系统" field="os" min-width="120" />
                    <vxe-column title="浏览器" field="browser" min-width="120" />
                    <vxe-column title="执行状态" field="status" min-width="100">
                        <template #default="{ row }">
                            <el-tag v-if="row.status === 1" type="success">成功</el-tag>
                            <el-tag v-else-if="row.status === 2" type="danger">失败</el-tag>
                            <span v-else>-</span>
                        </template>
                    </vxe-column>
                    <vxe-column title="登录时间" field="create_time" width="170" />
                </vxe-table>
            </div>
            <div class="flex mt-4 justify-end">
                <pagination v-model="pager" @change="getLists" />
            </div>
        </el-card>
    </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { systemLoginLogLists, type type_system_login_log_resp } from '@/api/setting/system'
import { usePaging } from '@/hooks/usePaging'
defineOptions({
    name: 'login-log'
})
// 查询表单
const formData = ref({
    email: '',
    status: undefined as number | undefined,
    start_time: '',
    end_time: ''
})

// 执行状态（全部用 undefined，请求层会忽略该参数）
const statusOptions = ref<Array<any>>([
    {
        label: '全部',
        value: undefined
    },
    {
        label: '成功',
        value: 1
    },
    {
        label: '失败',
        value: 2
    }
])

const { pager, getLists, resetParams, resetPage, handleIndex } =
    usePaging<type_system_login_log_resp>({
        fetchFun: systemLoginLogLists,
        params: formData.value
    })

getLists()
</script>

<style lang="scss" scoped></style>
