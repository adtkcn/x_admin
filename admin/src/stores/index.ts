import { createPinia } from 'pinia'
import { omit } from 'lodash-es'
import cache from '@/utils/cache'
import { SETTING_KEY } from '@/enums/cacheEnums'

const store = createPinia()

// 统一持久化设置，组件不再逐个调用 setSetting
store.use(({ store }) => {
    if (store.$id !== 'setting') return
    store.$subscribe((_mutation, state) => {
        cache.set(SETTING_KEY, omit(state, ['showDrawer']))
    })
})

export default store
