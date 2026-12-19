<template>
    <div class="edit-popup">
        <Popup
            ref="popupRef"
            :title="popupTitle"
            :async="true"
            width="560px"
            @confirm="handleSubmit"
            @close="handleClose"
        >
            <el-form ref="formRef" :model="formData" label-width="110px" :rules="formRules">
                <el-form-item label="广告位编码" prop="code">
                    <el-input
                        v-model="formData.code"
                        placeholder="如 home_banner，C端按此编码取数"
                        clearable
                        :maxlength="64"
                    />
                </el-form-item>
                <el-form-item label="广告位名称" prop="name">
                    <el-input v-model="formData.name" placeholder="请输入广告位名称" clearable />
                </el-form-item>
                <el-form-item label="展示类型" prop="type">
                    <el-select v-model="formData.type" placeholder="请选择展示类型">
                        <el-option
                            v-for="item in dictData.ad_type"
                            :key="item.value"
                            :label="item.name"
                            :value="item.value"
                            :disabled="!item.status"
                        />
                    </el-select>
                    <div class="form-tips">类型由广告位统一管理，其下素材跟随该形态展示</div>
                </el-form-item>
                <el-form-item label="建议宽度" prop="width">
                    <div>
                        <el-input-number
                            v-model="formData.width"
                            :min="0"
                            :max="9999"
                            :value-on-clear="0"
                        />
                        <div class="form-tips">
                            单位 px，0 或留空表示不限（仅作渲染参考，不校验图片实际尺寸）
                        </div>
                    </div>
                </el-form-item>
                <el-form-item label="建议高度" prop="height">
                    <div>
                        <el-input-number
                            v-model="formData.height"
                            :min="0"
                            :max="9999"
                            :value-on-clear="0"
                        />
                        <div class="form-tips">单位 px，0 或留空表示不限</div>
                    </div>
                </el-form-item>
                <el-form-item label="备注" prop="remark">
                    <el-input
                        v-model="formData.remark"
                        placeholder="请输入备注"
                        type="textarea"
                        :autosize="{ minRows: 3, maxRows: 5 }"
                        maxlength="512"
                        show-word-limit
                    />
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
import type { PropType } from 'vue'
import type { FormInstance } from 'element-plus'
import {
    adPositionAdd,
    adPositionEdit,
    adPositionDetail,
    type type_ad_position_edit,
    type type_ad_position_resp
} from '@/api/ad/position'
import Popup from '@/components/popup/index.vue'
import feedback from '@/utils/feedback'
import { useReactiveWithReset } from '@/hooks/useReactiveWithReset'

defineProps({
    dictData: {
        type: Object as PropType<Record<string, any[]>>,
        default: () => ({})
    }
})
const emit = defineEmits(['success', 'close'])
const formRef = shallowRef<FormInstance>()
const popupRef = shallowRef<InstanceType<typeof Popup>>()
const mode = ref('add')
const popupTitle = computed(() => (mode.value == 'edit' ? '编辑广告位' : '新增广告位'))

const {
    state: formData,
    reset,
    setState
} = useReactiveWithReset<type_ad_position_edit>({
    id: '',
    code: '',
    name: '',
    type: '',
    width: 0,
    height: 0,
    remark: '',
    status: 1
})

const formRules = {
    code: [{ required: true, message: '请输入广告位编码', trigger: ['blur'] }],
    name: [{ required: true, message: '请输入广告位名称', trigger: ['blur'] }],
    type: [{ required: true, message: '请选择展示类型', trigger: ['change'] }]
}

const handleSubmit = async () => {
    try {
        await formRef.value?.validate()
        mode.value == 'edit' ? await adPositionEdit(formData) : await adPositionAdd(formData)
        feedback.msgSuccess('操作成功')
        popupRef.value?.close()
        emit('success')
    } catch (error) {
        console.error('广告位保存失败:', error)
    }
}

const open = (type = 'add') => {
    mode.value = type
    if (type == 'add') reset()
    popupRef.value?.open()
}

const getDetail = async (row: type_ad_position_resp) => {
    try {
        const data = await adPositionDetail({ id: row.id })
        setState({
            id: data.id,
            code: data.code,
            name: data.name,
            type: data.type,
            width: data.width ?? 0,
            height: data.height ?? 0,
            remark: data.remark,
            status: data.status ?? 1
        })
    } catch (error) {
        console.error('广告位详情获取失败:', error)
    }
}

const handleClose = () => emit('close')

defineExpose({ open, setFormData: setState, getDetail })
</script>
