import request from '@/utils/request'
import type { Pages } from '@/utils/request'

// ===================== 广告位 =====================
export type type_ad_position_list = {
    keyword?: string
    type?: string
    status?: number | string
    pageNo?: number
    pageSize?: number
}
export type type_ad_position_resp = {
    id: string
    code: string
    name: string
    type: string
    width: number | null
    height: number | null
    remark: string
    status: number | null
    view_count: number | null
    click_count: number | null
    create_time: string
    update_time: string
}
export type type_ad_position_edit = {
    id?: string
    code: string
    name: string
    type: string
    width: number | null
    height: number | null
    remark: string
    status: number
}
export function adPositionLists(params: type_ad_position_list) {
    return request.get<Pages<type_ad_position_resp>>({ url: '/ad/position/list', params })
}
export function adPositionAll() {
    return request.get<type_ad_position_resp[]>({ url: '/ad/position/all' })
}
export function adPositionDetail(params: { id: string }) {
    return request.get<type_ad_position_resp>({ url: '/ad/position/detail', params })
}
export function adPositionAdd(data: type_ad_position_edit) {
    return request.post({ url: '/ad/position/add', data })
}
export function adPositionEdit(data: type_ad_position_edit) {
    return request.post({ url: '/ad/position/edit', data })
}
export function adPositionDel(data: { id: string }) {
    return request.post({ url: '/ad/position/del', data })
}
