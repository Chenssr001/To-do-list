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
    // 给这个错误「盖个章」：挂一个自定义属性 isOffline。
    // 上层靠这个标记判断，不靠错误文案 —— 以后改文案也不会失效。
    const err = new Error('服务器坏掉了，请待修复')
    err.isOffline = true
    throw err
  }

  if (!res.ok) {
    // 502 / 504：代理转达的「上游没起来」。
    // 开发时浏览器连的是 Vite（5173），Vite 再转给后端（8080）。
    // 后端没启动，Vite 连不上，就固定回一个 502 —— 所以浏览器这边
    // fetch 是成功的，上面那个 catch 根本不会执行。要在这里补一刀。
    if (res.status === 502 || res.status === 504) {
      const err = new Error('服务器坏掉了，请待修复')
      err.isOffline = true
      throw err
    }

    // 第二种失败：服务器回应了，但这次操作不成功（400 / 401 / 409 /  ...）。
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
