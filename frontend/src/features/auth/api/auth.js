// 认证相关的接口。
//
// getMe    → 问「我现在是谁」
// login    → 交用户名密码，换一张票
// register → 创建新账号
// logout   → 让票作废，并让浏览器删掉 Cookie

import { request } from '../../../lib/api-client.js'

// getMe 问后端：我现在登录了吗？
//
// 登录了 → 返回 { id, username }，比如 { id: 1, username: "alice" }
// 没登录 → 后端回 401，request() 会抛错，错误信息是「请先登录」
export function getMe() {
  return request('/api/auth/me')
}

// login 把用户名密码交给后端。
//
// 成功 → 回 200，返回 { id, username }，同时响应头里带 Set-Cookie。
//        浏览器收到后自己把票存起来 —— 前端一行代码都不用写。
// 失败 → 回 401，request() 抛出「用户名或密码错误」。
//
// 注意：失败时后端故意不区分「用户不存在」和「密码不对」，
// 否则别人就能拿用户名列表一个个试，试出哪些账号真实存在。
export function login(username, password) {
  return request('/api/auth/login', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ username, password }),
  })
}

// register 创建一个新账号。
//
// 成功 → 回 201，返回 { id, username }。
// 失败 → 409「用户名已被占用」，或 400「密码至少 8 位」。
//
// 关键：这个响应里没有 Set-Cookie。后端注册完不发票，
// 所以想"注册完就是登录状态"，前端必须自己再调一次 login()。
export function register(username, password) {
  return request('/api/auth/register', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ username, password }),
  })
}

// logout 让当前这张票作废。
//
// 成功 → 204，没有正文。request() 对 204 直接返回 null，
//        所以这个函数的 Promise 结果是 null，不是对象 —— 正常，别去读它的字段。
// 失败 → 只有 500（数据库出错）这一种。
//        没登录也照样成功：后端那边是幂等的，不会回 401。
export function logout() {
  return request('/api/auth/logout', { method: 'POST' })
}
