<template>
    <el-dialog v-model="visible" title="C端调用说明" draggable width="760px" append-to-body>
        <div class="access-example">
            <div class="access-example__desc">
                C端（H5/App）通过广告位<code>编码</code>拉取在投素材，接口位于
                <code>/api/web/ad/*</code
                >，<strong>无需登录鉴权</strong>；仅返回状态为启用、且处于生效时间窗口内的素材，按排序值降序返回。
                下列示例请将 <code>&lt;接口域名&gt;</code> 换成实际 API 域名、<code
                    >&lt;广告位编码&gt;</code
                >
                换为列表中的“编码”列值。
            </div>
            <div v-for="ex in apiExamples" :key="ex.title" class="access-example__block">
                <div class="access-example__head">
                    <span class="access-example__title">{{ ex.title }}</span>
                    <el-button v-copy="ex.text" link type="primary" size="small">
                        <template #icon><icon name="el-icon-CopyDocument" /></template>
                        复制
                    </el-button>
                </div>
                <pre class="access-example__code">{{ ex.text }}</pre>
            </div>
            <div class="access-example__desc" style="margin-top: 12px">
                注意：<code>items</code> 中的素材
                <code>id</code>
                用于曝光/点击上报；上报不做去重，每调用一次即累加一次计数（同时累加至所属广告位）。展示类型（<code>type</code>）与建议宽高（<code>width</code>/<code>height</code>）取自广告位本身。
            </div>
        </div>
    </el-dialog>
</template>
<script lang="ts" setup>
import { ref, computed } from 'vue'

defineOptions({ name: 'AdApiDocDialog' })

const visible = ref(false)

// C端调用示例（面向 H5/App，接口无需登录鉴权）
const apiExamples = computed(() => {
    const base = 'http://<接口域名>'
    return [
        {
            title: '① 拉取广告位在投素材（GET）',
            text: [
                `curl -X GET "${base}/api/web/ad/position/<广告位编码>"`,
                '',
                '// 响应体 data 示例：',
                '// {',
                '//   "code": "home_banner",',
                '//   "name": "首页顶部横幅",',
                '//   "type": "banner",',
                '//   "width": 750,',
                '//   "height": 280,',
                '//   "items": [',
                '//     { "id": "素材ID", "title": "标题(纯文字类型取此字段)", "image": "图片URL", "link": "跳转地址" }',
                '//   ]',
                '// }'
            ].join('\n')
        },
        {
            title: '② 素材曝光上报（POST）',
            text: [
                `curl -X POST "${base}/api/web/ad/expose" \\`,
                '  -H "Content-Type: application/json" \\',
                '  -d \'{"id":"<素材ID>"}\''
            ].join('\n')
        },
        {
            title: '③ 素材点击上报（POST）',
            text: [
                `curl -X POST "${base}/api/web/ad/click" \\`,
                '  -H "Content-Type: application/json" \\',
                '  -d \'{"id":"<素材ID>"}\''
            ].join('\n')
        }
    ]
})

const open = () => {
    visible.value = true
}

defineExpose({ open })
</script>
<style lang="scss" scoped>
.access-example {
    line-height: 1.6;
    &__desc {
        margin-bottom: 10px;
        font-size: 12px;
        color: var(--el-text-color-secondary);
        code {
            padding: 1px 4px;
            font-size: 12px;
            color: var(--el-color-primary);
            background: var(--el-fill-color-light);
            border-radius: 3px;
        }
    }
    &__block + &__block {
        margin-top: 10px;
    }
    &__head {
        display: flex;
        align-items: center;
        justify-content: space-between;
        margin-bottom: 4px;
    }
    &__title {
        font-size: 13px;
        font-weight: 500;
    }
    &__code {
        margin: 0;
        padding: 10px 12px;
        font-family: Consolas, Monaco, monospace;
        font-size: 12px;
        line-height: 1.5;
        white-space: pre;
        overflow-x: auto;
        background: var(--el-fill-color-light);
        border-radius: 6px;
    }
}
</style>
