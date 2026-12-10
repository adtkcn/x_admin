import { defineStore } from 'pinia'
import { pick } from 'lodash-es'
import defaultSetting from '@/config/setting'
import cache from '@/utils/cache'
import { isObject } from '@/utils/util'
import { SETTING_KEY } from '@/enums/cacheEnums'
const storageSetting = cache.get<Record<string, any>>(SETTING_KEY)

export const useSettingStore = defineStore('setting', {
    state: () => {
        const state = {
            showDrawer: false,
            ...defaultSetting
        }
        if (storageSetting && isObject(storageSetting)) {
            Object.assign(state, pick(storageSetting, Object.keys(defaultSetting)))
        }
        return state
    },
    actions: {
        resetTheme() {
            this.$patch(defaultSetting)
        }
    }
})

export default useSettingStore
