<template>
    <div :style="{ width, height }">
        <video-player :poster="poster">
            <video-skin class="video-skin">
                <video ref="mediaRef" :src="src" preload="auto" playsinline></video>
            </video-skin>
        </video-player>
    </div>
</template>

<script setup lang="ts">
import '@videojs/html/video/player'
import '@videojs/html/video/skin'
import { useTemplateRef, watch } from 'vue'

const props = defineProps({
    src: {
        type: String,
        required: true
    },
    width: String,
    height: String,
    poster: String
})

const mediaRef = useTemplateRef<HTMLVideoElement>('mediaRef')

watch(
    () => props.src,
    (src) => {
        if (mediaRef.value) mediaRef.value.src = src
    }
)

const play = () => {
    mediaRef.value?.play()
}

const pause = () => {
    mediaRef.value?.pause()
}

defineExpose({
    play,
    pause
})
</script>

<style scoped>
.video-skin {
    display: block;
    width: 100%;
    height: 100%;
}
</style>
