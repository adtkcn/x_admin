<template>
    <div class="svg-icon-container">
        <ElIcon v-if="isElIcon" :size="size" :color="color">
            <component :is="name" style="width: 1em; height: 1em"></component>
        </ElIcon>
        <component
            v-else-if="isLocalIcon && localIconComponent"
            :is="localIconComponent"
            class="local-icon"
            :style="localIconStyle"
        />
    </div>
</template>
<script lang="ts">
import { computed, defineComponent } from 'vue'
import type { CSSProperties } from 'vue'
import { addUnit } from '@/utils/util'
import { EL_ICON_PREFIX, LOCAL_ICON_PREFIX, localIcons } from './index'
export default defineComponent({
    name: 'Icon',
    props: {
        name: {
            type: String,
            required: true
        },
        size: {
            type: [String, Number],
            default: '14px'
        },
        color: {
            type: String,
            default: 'inherit'
        }
    },
    setup(props) {
        const isLocalIcon = computed(() => {
            return props.name.indexOf(LOCAL_ICON_PREFIX) === 0
        })

        const isElIcon = computed(() => {
            return props.name.indexOf(EL_ICON_PREFIX) === 0
        })

        const localIconComponent = computed(() => {
            return isLocalIcon.value ? localIcons[props.name] : undefined
        })

        const localIconStyle = computed<CSSProperties>(() => {
            return {
                fontSize: addUnit(props.size),
                color: props.color
            }
        })

        return {
            isElIcon,
            isLocalIcon,
            localIconComponent,
            localIconStyle
        }
    }
})
</script>
<style>
.svg-icon-container {
    display: inline-block;
    line-height: 1;
}
</style>
