// 待办清单的接口。每个函数对应后端一个地址。
//
// 这一层只做「拼请求」—— URL 叫什么、用什么方法、要不要发 JSON，
// 这些知识集中在这一个文件里。具体怎么发（状态码、错误解析），交给 client.js。
//
// 依赖方向是一条直线，没有回头路：
//   TodoPage.jsx  →  api/memos.js  →  api/client.js
// 每个箭头只指向「更底层」的东西，所以不会出现循环引用。

import { request } from './client.js'

export function fetchMemos() {
  return request('/api/memos')
}

export function createMemo(title) {
  return request('/api/memos', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ title }),
  })
}

export function updateMemo(id, input) {
  return request('/api/memos/' + id, {
    method: 'PUT',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(input),
  })
}

export function deleteMemo(id) {
  // DELETE 不需要请求体：删哪一条，路径里已经说清楚了
  return request('/api/memos/' + id, { method: 'DELETE' })
}
