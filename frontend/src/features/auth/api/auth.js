// 认证相关的接口。

import { request } from '../../../lib/api-client.js'

// getMe 询问后端：现在是否登录
//
// 登录了 → 返回 { id, username }，比如 { id: 1, username: "alice" }
// 没登录 → 后端回 401，request() 会抛错，错误信息是「请先登录」
export function getMe() {
  return request('/api/auth/me')
}

// login 把用户名密码交给后端。
export function login(username, password) {
  return request('/api/auth/login', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ username, password }),
  })
}

// register 创建一个新账号。
export function register(username, password) {
  return request('/api/auth/register', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ username, password }),
  })
}

// logout 让当前这张票作废。
export function logout() {
  return request('/api/auth/logout', { method: 'POST' })
}
