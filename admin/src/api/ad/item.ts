import request from '@/utils/request'
import type { Pages } from '@/utils/request'

// ===================== 广告素材（广告位子表） =====================
export type type_ad_item_list = {
    position_id: string
    title?: string
    status?: number | string
    pageNo?: number
    pageSize?: number
}
export type type_ad_item_resp = {
    id: string
    position_id: string
    title: string
    image: string
    link: string
    sort: number | null
    start_time: string | null
    end_time: string | null
    status: number | null
    view_count: number | null
    click_count: number | null
    create_time: string
    update_time: string
}
export type type_ad_item_edit = {
    id?: string
    position_id: string
    title: string
    image: string
    link: string
    sort: number
    start_time: string
    end_time: string
    status: number
}
export function adItemLists(params: type_ad_item_list) {
    return request.get<Pages<type_ad_item_resp>>({ url: '/ad/position/item/list', params })
}
export function adItemDetail(params: { id: string }) {
    return request.get<type_ad_item_resp>({ url: '/ad/position/item/detail', params })
}
export function adItemAdd(data: type_ad_item_edit) {
    return request.post({ url: '/ad/position/item/add', data })
}
export function adItemEdit(data: type_ad_item_edit) {
    return request.post({ url: '/ad/position/item/edit', data })
}
export function adItemDel(data: { id: string }) {
    return request.post({ url: '/ad/position/item/del', data })
}
export function adItemSort(data: { ids: string[] }) {
    return request.post({ url: '/ad/position/item/sort', data })
}
