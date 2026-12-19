<template>
    <div class="login flex flex-col">
        <div class="flex-1 flex items-center justify-center">
            <div class="login-card flex rounded-md">
                <div class="flex-1 h-full hidden md:inline-block">
                    <ImageContain :src="config.webBackdrop" :width="400" height="100%" />
                </div>
                <div
                    class="login-form bg-body flex flex-col justify-center px-10 py-10 md:w-[400px] w-[375px] flex-none mx-auto"
                >
                    <div class="text-center text-3xl font-medium mb-8">
                        {{ config.webName }}
                    </div>

                    <el-form ref="formRef" :model="formData" :rules="rules" autoComplete="off">
                        <el-form-item prop="email">
                            <el-input
                                v-model.trim="formData.email"
                                type="text"
                                autocomplete="off"
                                placeholder="请输入邮箱"
                                tabindex="0"
                            >
                                <template #prepend>
                                    <icon name="el-icon-User" />
                                </template>
                            </el-input>
                        </el-form-item>
                        <input
                            v-model.trim="formData.email"
                            type="text"
                            name="email-hide"
                            class="hide-input"
                        />
                        <input v-model="formData.password" type="password" class="hide-input" />
                        <el-form-item prop="password">
                            <el-input
                                v-model="formData.password"
                                tabindex="0"
                                show-password
                                placeholder="请输入密码"
                                @keyup.enter="handleLoginClick"
                            >
                                <template #prepend>
                                    <icon name="el-icon-Lock" />
                                </template>
                            </el-input>
                        </el-form-item>
                    </el-form>

                    <div
                        class="mt-1 mb-3 text-gray-400 cursor-pointer select-none"
                        @click="handleFillTestAccount"
                    >
                        测试账号：x@qq.com / 123456
                    </div>
                    <el-button
                        type="primary"
                        tabindex="0"
                        :loading="isLock"
                        @click="handleLoginClick"
                    >
                        登录
                    </el-button>

                    <div class="mt-3 text-right">
                        <el-button link type="primary" @click="goForgotPwd">忘记密码？</el-button>
                    </div>

                    <Verify
                        mode="pop"
                        :captcha-type="captchaType"
                        :imgSize="{ width: 400, height: 200 }"
                        ref="verifyRef"
                        @success="handleCaptchaSuccess"
                    ></Verify>
                </div>
            </div>
        </div>
        <layout-footer />
    </div>
</template>

<script lang="ts" setup>
import type { FormInstance } from 'element-plus'
import { computed, defineAsyncComponent, reactive, ref, useTemplateRef } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { PageEnum } from '@/enums/pageEnum'
import { useLockFn } from '@/hooks/useLockFn'
import LayoutFooter from '@/layout/components/footer.vue'
import useAppStore from '@/stores/modules/app'
import useUserStore from '@/stores/modules/user'
import { encryptPassword } from '@/utils/util'

defineOptions({
    name: 'AccountLogin'
})

const Verify = defineAsyncComponent(() => import('@/components/verify/Verify.vue'))
const ImageContain = defineAsyncComponent(() => import('@/components/image-contain/index.vue'))

const formRef = useTemplateRef<FormInstance>('formRef')
const verifyRef = useTemplateRef<InstanceType<typeof Verify>>('verifyRef')
const appStore = useAppStore()
const userStore = useUserStore()
const route = useRoute()
const router = useRouter()
const config = computed(() => appStore.config)

const formData = reactive({
    email: '',
    password: ''
})

type CaptchaType = 'blockPuzzle' | 'clickWord'
const captchaType = ref<CaptchaType>('blockPuzzle')
const randomCaptchaType = () => {
    captchaType.value = Math.random() < 0.5 ? 'blockPuzzle' : 'clickWord'
}

const rules = {
    email: [{ required: true, message: '请输入邮箱', trigger: ['blur'] }],
    password: [{ required: true, message: '请输入密码', trigger: ['blur'] }]
}

// 点击登录：先校验表单，通过后随机验证码类型再弹出
const handleLoginClick = async () => {
    await formRef.value?.validate()
    randomCaptchaType()
    verifyRef.value?.show()
}

// 验证码通过后执行登录
const handleCaptchaSuccess = (captcha: Record<string, any>) => {
    lockLogin(captcha)
}

// 登录处理
const handleLogin = async (captcha: Record<string, any>) => {
    await userStore.login({
        email: formData.email,
        password: encryptPassword(formData.password),
        ...captcha
    })

    const path = typeof route.query.redirect === 'string' ? route.query.redirect : PageEnum.INDEX
    router.push(path)
}
const { isLock, lockFn: lockLogin } = useLockFn(handleLogin)

// 点击测试账号：一键填入邮箱和密码
const handleFillTestAccount = () => {
    formData.email = 'x@qq.com'
    formData.password = '123456'
}

const goForgotPwd = () => {
    router.push(PageEnum.FORGOT_PASSWORD)
}
</script>

<style lang="scss" scoped>
.login {
    background-color: var(--el-bg-color-page);
    background-repeat: no-repeat;
    background-size: cover;
    height: 100vh;
    // background-image: url(./images/login_bg.png);

    .login-card {
        height: 400px;
    }
}

.hide-input {
    position: absolute;
    height: 0;
    width: 0;
    line-height: 0;
    border: 0;
    opacity: 0;
    overflow: hidden;
}
</style>
