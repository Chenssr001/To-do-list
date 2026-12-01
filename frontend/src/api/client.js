// 请求层：整个前端「发 HTTP 请求」的唯一入口。
//
// 它不属于任何页面。它是专门被别的文件 import 的 ——
// 所以这里改一次，所有页面一起受益。下一轮加登录时，401 的判断只在这一处写。

export async function request(url, options) {
  let res

  try {
    res = await fetch(url, options)
  } catch {
    // 第一种失败：网络层就没通。后端没启动、断网、端口被拦，都走这里。
    throw new Error('连不上后端，确认 go run 还在跑')
  }

  if (!res.ok) {
    // 第二种失败：服务器回应了，但这次操作不成功（400 / 404 / 500 ...）。
    // 后端会把原因放在 {"error": "..."} 里，尽量把它读出来。
    let message = 'HTTP ' + res.status
    try {
      const body = await res.json()
      if (body && body.error) message = body.error
    } catch {
      // 响应体不是 JSON（比如网关返回了一张 HTML 错误页），保留状态码
    }
    throw new Error(message)
  }

  // 204 是「成功但没有正文」（删除成功就是这样），硬解析 JSON 会报错
  return res.status === 204 ? null : res.json()
}
