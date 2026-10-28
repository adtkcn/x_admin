<template>
    <div class="ad-position-lists">
        <el-card class="border-none!" shadow="never">
            <el-form class="mb-[-16px]" :model="queryParams" :inline="true" label-width="90px">
                <el-form-item class="w-[280px]" label="编码/名称">
                    <el-input v-model="queryParams.keyword" clearable @keyup.enter="resetPage" />
                </el-form-item>
                <el-form-item class="w-[280px]" label="展示类型">
                    <el-select v-model="queryParams.type" clearable :empty-values="[null, undefined]">
                        <el-option label="全部" value="" />
                        <el-option
                            v-for="item in dictData.ad_type"
                            :key="item.value"
                            :label="item.name"
                            :value="item.value"
                        />
                    </el-select>
                </el-form-item>
                <el-form-item class="w-[280px]" label="状态">
                    <el-select
                        v-model="queryParams.status"
                        clearable
                        :empty-values="[null, undefined]"
                    >
                        <el-option label="全部" value="" />
                        <el-option label="启用" :value="1" />
                        <el-option label="停用" :value="0" />
                    </el-select>
                </el-form-item>
                <el-form-item>
                    <el-button type="primary" @click="resetPage">查询</el-button>
                    <el-button @click="resetParams">重置</el-button>
                </el-form-item>
            </el-form>
        </el-card>
        <el-card class="border-none! mt-4" shadow="never">
            <div>
                <el-button
                    v-perms="['admin:ad:position:add']"
                    type="primary"
                    @click="handleAdd"
                >
                    <template #icon>
                        <icon name="el-icon-Plus" />
                    </template>
                    新增广告位
                </el-button>
                <el-button link type="primary"  @click="apiDocRef?.open()">      
                    调用说明
                </el-button>
            </div>
            <vxe-table
                class="mt-4"
                v-loading="pager.loading"
                :data="pager.lists"
                :row-config="{ keyField: 'id' }"
                :border="'inner'"
                show-overflow="title"
            >
                <vxe-column title="编码" field="code" min-width="140" />
                <vxe-column title="名称" field="name" min-width="140" />
                <vxe-column title="展示类型" min-width="100">
                    <template #default="{ row }">
                        <dict-value :options="dictData.ad_type" :value="row.type" />
                    </template>
                </vxe-column>
                <vxe-column title="建议尺寸" min-width="110">
                    <template #default="{ row }">{{ sizeText(row) }}</template>
                </vxe-column>
                <vxe-column title="曝光/点击" min-width="120">
                    <template #default="{ row }">
                        {{ row.view_count ?? 0 }} / {{ row.click_count ?? 0 }}
                    </template>
                </vxe-column>
                <vxe-column title="状态" min-width="90">
                    <template #default="{ row }">
                        <el-tag :type="row.status == 1 ? 'success' : 'info'">
                            {{ row.status == 1 ? '启用' : '停用' }}
                        </el-tag>
                    </template>
                </vxe-column>
                <vxe-column title="备注" field="remark" min-width="140" />
                <vxe-column title="创建时间" field="create_time" min-width="170" />
                <vxe-column title="操作" width="220" fixed="right">
                    <template #default="{ row }">
                        <el-button
                            v-perms="['admin:ad:position:item:list']"
                            type="primary"
                            link
                            @click="handleItem(row)"
                        >
                            素材管理
                        </el-button>
                        <el-button
                            v-perms="['admin:ad:position:edit']"
                            type="primary"
                            link
                            @click="handleEdit(row)"
                        >
                            编辑
                        </el-button>
                        <el-button
                            v-perms="['admin:ad:position:del']"
                            type="danger"
                            link
                            @click="handleDelete(row)"
                        >
                            删除
                        </el-button>
                    </template>
                </vxe-column>
            </vxe-table>
            <div class="flex justify-end mt-4">
                <pagination v-model="pager" @change="getLists" />
            </div>
        </el-card>
        <edit-popup
            v-if="showEdit"
            ref="editRef"
            :dict-data="dictData"
            @success="getLists"
            @close="showEdit = false"
        />
        <item-popup
            v-if="showItem"
            ref="itemRef"
            :position="currentPosition"
            @close="showItem = false"
        />
        <api-doc ref="apiDocRef" />
    </div>
</template>
<script lang="ts" setup>
import { ref, shallowRef, reactive, nextTick } from 'vue'
import {
    adPositionLists,
    adPositionDel,
    type type_ad_position_list,
    type type_ad_position_resp
} from '@/api/ad/position'
import { usePaging } from '@/hooks/usePaging'
import { useDictData } from '@/hooks/useDictOptions'
import type { type_dict } from '@/hooks/useDictOptions'
import feedback from '@/utils/feedback'
import EditPopup from './edit.vue'
import ItemPopup from './item_popup.vue'
import ApiDoc from './components/api-doc.vue'

defineOptions({ name: 'adPosition' })

const editRef = shallowRef<InstanceType<typeof EditPopup>>()
const itemRef = shallowRef<InstanceType<typeof ItemPopup>>()
const apiDocRef = shallowRef<InstanceType<typeof ApiDoc>>()
const showEdit = ref(false)
const showItem = ref(false)
const currentPosition = ref<type_ad_position_resp | null>(null)

const queryParams = reactive<type_ad_position_list>({
    keyword: '',
    type: '',
    status: ''
})

const { dictData } = useDictData<{ ad_type: type_dict[] }>(['ad_type'])

const { pager, getLists, resetPage, resetParams } = usePaging({
    fetchFun: adPositionLists,
    params: queryParams
})

// 建议尺寸文案：未填（0/空）显示“不限”，仅供 C 端等比渲染参考
const sizeText = (row: type_ad_position_resp) => {
    const w = row.width ?? 0
    const h = row.height ?? 0
    return w > 0 && h > 0 ? `${w} × ${h}` : '不限'
}

const handleAdd = async () => {
    showEdit.value = true
    await nextTick()
    editRef.value?.open('add')
}

const handleEdit = async (row: type_ad_position_resp) => {
    showEdit.value = true
    await nextTick()
    editRef.value?.open('edit')
    editRef.value?.getDetail(row)
}

const handleItem = async (row: type_ad_position_resp) => {
    currentPosition.value = row
    showItem.value = true
    await nextTick()
    itemRef.value?.open()
}

const handleDelete = async (row: type_ad_position_resp) => {
    try {
        await feedback.confirm(`确定删除广告位「${row.name}」？`)
        await adPositionDel({ id: row.id })
        feedback.msgSuccess('删除成功')
        getLists()
    } catch (error) {
        console.error('广告位删除失败:', error)
    }
}

getLists()
</script>
