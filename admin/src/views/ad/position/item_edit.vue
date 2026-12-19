<template>
    <div class="item-edit-popup">
        <Popup
            ref="popupRef"
            :title="popupTitle"
            :async="true"
            width="620px"
            @confirm="handleSubmit"
            @close="handleClose"
        >
            <el-form ref="formRef" :model="formData" label-width="110px" :rules="formRules">
                <el-form-item label="素材标题" prop="title">
                    <el-input
                        v-model="formData.title"
                        placeholder="请输入素材标题"
                        clearable
                        :maxlength="255"
                    />
                </el-form-item>
                <el-form-item v-if="!isText" label="素材图片" prop="image">
                    <div>
                        <div>
                            <material-picker v-model="formData.image" :limit="1" />
                        </div>
                        <div class="form-tips">{{ imageTips }}</div>
                    </div>
                </el-form-item>
                <el-form-item label="跳转地址" prop="link">
                    <el-input
                        v-model="formData.link"
                        placeholder="选填，C端点击素材后跳转的地址"
                        clearable
                        :maxlength="512"
                    />
                </el-form-item>
                <el-form-item label="生效时间" prop="timeRange">
                    <div>
                        <el-date-picker
                            v-model="timeRange"
                            type="datetimerange"
                            value-format="YYYY-MM-DD HH:mm:ss"
                            range-separator="至"
                            start-placeholder="开始时间"
                            end-placeholder="结束时间"
                            clearable
                        />
                        <div class="form-tips">
                            留空表示不限，仅启用中且处于生效期内的素材会被 C 端取到
                        </div>
                    </div>
                </el-form-item>
                <el-form-item label="排序" prop="sort">
                    <div>
                        <el-input-number v-model="formData.sort" :min="0" :max="9999" />
                        <div class="form-tips">数值越大越靠前展示</div>
                    </div>
                </el-form-item>
                <el-form-item label="效果预览">
                    <div>
                        <div class="preview-box">
                            <span v-if="isText" class="preview-text">{{
                                formData.title || '输入标题后可预览效果'
                            }}</span>
                            <template v-else>
                                <img
                                    v-if="formData.image"
                                    :src="formData.image"
                                    :style="previewStyle"
                                    alt="素材预览"
                                />
                                <span v-else class="preview-empty">上传图片后可预览效果</span>
                            </template>
                        </div>
                        <div class="form-tips">{{ previewTips }}</div>
                    </div>
                </el-form-item>
                <el-form-item label="状态" prop="status">
                    <el-switch v-model="formData.status" :active-value="1" :inactive-value="0" />
                </el-form-item>
            </el-form>
        </Popup>
    </div>
</template>

<script lang="ts" setup>
import { ref, computed, shallowRef } from 'vue'
import type { CSSProperties } from 'vue'
import type { FormInstance } from 'element-plus'
import {
    adItemAdd,
    adItemEdit,
    adItemDetail,
    type type_ad_item_edit,
    type type_ad_item_resp
} from '@/api/ad/item'
import type { type_ad_position_resp } from '@/api/ad/position'
import Popup from '@/components/popup/index.vue'
import feedback from '@/utils/feedback'
import { useReactiveWithReset } from '@/hooks/useReactiveWithReset'

const props = defineProps<{
    position?: type_ad_position_resp | null
}>()
const emit = defineEmits(['success', 'close'])
const formRef = shallowRef<FormInstance>()
const popupRef = shallowRef<InstanceType<typeof Popup>>()
const mode = ref('add')
const popupTitle = computed(() => (mode.value == 'edit' ? '编辑素材' : '新增素材'))

// position_id / start_time / end_time 由弹窗上下文与时间选择器单独拼装
const {
    state: formData,
    reset,
    setState
} = useReactiveWithReset<Omit<type_ad_item_edit, 'position_id' | 'start_time' | 'end_time'>>({
    id: '',
    title: '',
    image: '',
    link: '',
    sort: 0,
    status: 1
})

const timeRange = ref<string[] | null>(null)

// 纯文字广告位（广告位展示类型为 text）：素材直接以标题文字展示，无需图片
const isText = computed(() => props.position?.type === 'text')

const formRules = computed(() => ({
    title: [{ required: true, message: '请输入素材标题', trigger: ['blur'] }],
    image: isText.value ? [] : [{ required: true, message: '请上传素材图片', trigger: ['change'] }]
}))

// 广告位建议尺寸：仅用于等比缩放预览，不校验图片实际像素
const posSize = computed(() => {
    const w = props.position?.width ?? 0
    const h = props.position?.height ?? 0
    return w > 0 && h > 0 ? { w, h } : null
})

const previewStyle = computed<CSSProperties>(() => {
    const size = posSize.value
    if (!size) return { maxWidth: '320px' }
    const scale = Math.min(1, 320 / size.w)
    return {
        width: `${Math.round(size.w * scale)}px`,
        height: `${Math.round(size.h * scale)}px`,
        objectFit: 'cover'
    }
})

const imageTips = computed(() =>
    posSize.value
        ? `建议尺寸 ${posSize.value.w} × ${posSize.value.h} px，支持jpg，jpeg，png格式`
        : '支持jpg，jpeg，png格式（该广告位未设建议尺寸）'
)

const previewTips = computed(() => {
    if (isText.value) return '纯文字广告直接展示素材标题'
    return posSize.value
        ? `按广告位建议尺寸 ${posSize.value.w} × ${posSize.value.h} 等比缩放预览`
        : '广告位未设建议尺寸，按原图比例预览'
})

const handleSubmit = async () => {
    try {
        await formRef.value?.validate()
        const data: type_ad_item_edit = {
            ...formData,
            position_id: props.position?.id || '',
            start_time: timeRange.value?.[0] || '',
            end_time: timeRange.value?.[1] || ''
        }
        mode.value == 'edit' ? await adItemEdit(data) : await adItemAdd(data)
        feedback.msgSuccess('操作成功')
        popupRef.value?.close()
        emit('success')
    } catch (error) {
        console.error('素材保存失败:', error)
    }
}

const open = (type = 'add') => {
    mode.value = type
    if (type == 'add') {
        reset()
        timeRange.value = null
    }
    popupRef.value?.open()
}

const getDetail = async (row: type_ad_item_resp) => {
    try {
        const data = await adItemDetail({ id: row.id })
        setState({
            id: data.id,
            title: data.title,
            image: data.image,
            link: data.link,
            sort: data.sort ?? 0,
            status: data.status ?? 1
        })
        timeRange.value =
            data.start_time || data.end_time ? [data.start_time || '', data.end_time || ''] : null
    } catch (error) {
        console.error('素材详情获取失败:', error)
    }
}

const handleClose = () => emit('close')

defineExpose({ open, getDetail })
</script>

<style lang="scss" scoped>
.preview-box {
    display: flex;
    align-items: center;
    justify-content: center;
    min-height: 90px;
    padding: 8px;
    border: 1px dashed var(--el-border-color);
    border-radius: 4px;

    img {
        display: block;
    }
}

.preview-empty {
    font-size: 12px;
    color: var(--el-text-color-secondary);
}

.preview-text {
    font-size: 13px;
    line-height: 1.6;
    white-space: pre-wrap;
    word-break: break-all;
    color: var(--el-text-color-primary);
}
</style>
