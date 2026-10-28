<template>
    <div class="ad-item-popup">
        <popup
            ref="popupRef"
            :title="`素材管理${position ? ' - ' + position.name : ''}`"
            width="80%"
            :confirm-button-text="false"
            :cancel-button-text="false"
            @close="handleClose"
        >
            <div class="mb-3">
                <el-button
                    v-perms="['admin:ad:position:item:add']"
                    type="primary"
                    @click="handleAdd"
                >
                    <template #icon>
                        <icon name="el-icon-Plus" />
                    </template>
                    新增素材
                </el-button>
            </div>
            <vxe-table
                ref="tableRef"
                :data="pager.lists"
                v-loading="pager.loading"
                :row-config="{ keyField: 'id', drag: true }"
                :row-drag-config="rowDragConfig"
                :border="'inner'"
                show-overflow="title"
                @row-dragend="rowDragend"
            >
                <vxe-column title="图片" :min-width="76">
                    <template #default="{ row }">
                        <span v-if="isText" class="text-info">纯文字</span>
                        <el-image
                            v-else-if="row.image"
                            class="w-12 h-12"
                            :src="row.image"
                            :preview-src-list="[row.image]"
                            preview-teleported
                            fit="cover"
                        />
                        <span v-else class="text-info">未设置</span>
                    </template>
                </vxe-column>
                <vxe-column title="标题" field="title" min-width="120" />
                <vxe-column title="跳转地址" field="link" min-width="130" />

                <vxe-column title="生效时间" min-width="250">
                    <template #default="{ row }">{{ rangeText(row) }}</template>
                </vxe-column>
                <vxe-column title="曝光/点击" min-width="100">
                    <template #default="{ row }">
                        {{ row.view_count ?? 0 }} / {{ row.click_count ?? 0 }}
                    </template>
                </vxe-column>
                <vxe-column title="状态" width="70">
                    <template #default="{ row }">
                        <el-tag :type="row.status == 1 ? 'success' : 'info'">
                            {{ row.status == 1 ? '启用' : '停用' }}
                        </el-tag>
                    </template>
                </vxe-column>
                <vxe-column title="排序" width="60" drag-sort />
                <vxe-column title="操作" width="100" fixed="right">
                    <template #default="{ row }">
                        <el-button
                            v-perms="['admin:ad:position:item:edit']"
                            type="primary"
                            link
                            @click="handleEdit(row)"
                        >
                            编辑
                        </el-button>
                        <el-button
                            v-perms="['admin:ad:position:item:del']"
                            type="danger"
                            link
                            @click="handleDel(row)"
                        >
                            删除
                        </el-button>
                    </template>
                </vxe-column>
            </vxe-table>
            <div class="flex justify-end mt-4">
                <pagination v-model="pager" @change="getLists" />
            </div>
        </popup>
        <item-edit-popup
            v-if="showEdit"
            ref="editRef"
            :position="position"
            @success="getLists"
            @close="showEdit = false"
        />
    </div>
</template>
<script lang="ts" setup>
import { ref, computed, reactive, shallowRef, nextTick } from 'vue'
import {
    adItemLists,
    adItemDel,
    adItemSort,
    type type_ad_item_list,
    type type_ad_item_resp
} from '@/api/ad/item'
import type { type_ad_position_resp } from '@/api/ad/position'
import Popup from '@/components/popup/index.vue'
import ItemEditPopup from './item_edit.vue'
import { usePaging } from '@/hooks/usePaging'
import feedback from '@/utils/feedback'

const props = defineProps<{
    position?: type_ad_position_resp | null
}>()
const emit = defineEmits(['close'])
const popupRef = shallowRef<InstanceType<typeof Popup>>()
const editRef = shallowRef<InstanceType<typeof ItemEditPopup>>()
const tableRef = ref<any>()
const showEdit = ref(false)

// 行拖拽配置：同广告位下自由拖拽排序
const rowDragConfig = reactive({
    showGuidesStatus: true,
    showIcon: true
})

// 拖拽结束：按拖拽后的当前页新顺序提取 id 并持久化
const rowDragend = async () => {
    const $table = tableRef.value
    if (!$table) return
    const { fullData } = $table.getTableData()
    const ids = (fullData as type_ad_item_resp[]).map((item) => item.id)
    try {
        await adItemSort({ ids })
        feedback.msgSuccess('排序已保存')
    } finally {
        getLists()
    }
}

// position_id 由所属广告位固定（主从结构，素材不跨位复用）
const queryParams = reactive<type_ad_item_list>({ position_id: '' })

const { pager, getLists, resetPage } = usePaging({
    fetchFun: adItemLists,
    params: queryParams
})

// 纯文字广告位（广告位展示类型为 text）：素材以标题展示，图片列标记为纯文字
const isText = computed(() => props.position?.type === 'text')

const sizeText = computed(() => {
    const w = props.position?.width ?? 0
    const h = props.position?.height ?? 0
    return w > 0 && h > 0 ? `${w} × ${h}` : ''
})

const rangeText = (row: type_ad_item_resp) => {
    if (!row.start_time && !row.end_time) return '不限'
    return `${row.start_time || '不限'} ~ ${row.end_time || '不限'}`
}

const handleAdd = async () => {
    showEdit.value = true
    await nextTick()
    editRef.value?.open('add')
}

const handleEdit = async (row: type_ad_item_resp) => {
    showEdit.value = true
    await nextTick()
    editRef.value?.open('edit')
    editRef.value?.getDetail(row)
}

const handleDel = async (row: type_ad_item_resp) => {
    try {
        await feedback.confirm(`确定删除素材「${row.title}」？`)
        await adItemDel({ id: row.id })
        feedback.msgSuccess('删除成功')
        getLists()
    } catch (error) {
        console.error('素材删除失败:', error)
    }
}

const open = () => {
    queryParams.position_id = props.position?.id || ''
    popupRef.value?.open()
    resetPage()
}
const handleClose = () => emit('close')

defineExpose({ open })
</script>
