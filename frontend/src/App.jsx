import { useEffect, useState } from 'react'

import TodoPage from './pages/TodoPage.jsx'
import AuthPage from './pages/AuthPage.jsx'
import { getMe, logout } from './api/auth.js'

// 认证状态，三种互斥：checking / guest / authed
//
// 初始值必须是 checking，不能是 guest。
// 因为「还没问」和「问完确认没登录」是两件事：
// 写 guest 的话，有票的人一刷新会先看到登录页，再被弹回清单 —— 闪一下。
//
// useEffect 在第一次渲染之后才跑，所以初始值画出来的那一帧，
// 是用户真的能看见的。它只能"猜"，不能"等一下再说"。
export default function App() {
  const [status, setStatus] = useState('checking')

  // 登录 / 注册怎么切，不归 App 管了 —— view 搬进了 AuthPage。
  // 那是"未登录时"的内部细节，App 只需要知道登没登。

  useEffect(() => {
    getMe()
      .then(() => setStatus('authed'))
      .catch(() => setStatus('guest'))
  }, [])

  // 退出登录。
  //
  // 顺序很重要：先等后端确认（await logout()），再改前端状态。
  // 反过来写（先 setStatus('guest')，再发请求）就是"乐观更新"——
  // 请求要是失败了，界面已经退回登录页，但票还在 Cookie 里，
  // 用户刷新一下又「自动登录」了，解释不清。
  //
  // 这里故意不 catch：失败就让异常往上抛，交给点按钮的那个页面去显示。
  // App 不负责展示错误，它只负责状态。
  async function handleLogout() {
    await logout()
    setStatus('guest')
  }

  if (status === 'authed') return <TodoPage onLogout={handleLogout} />

  if (status === 'guest') {
    // 登录 / 注册之间的切换，AuthPage 自己管。
    // App 只交代一件事：成功之后把 status 改成 authed。
    return <AuthPage onSuccess={() => setStatus('authed')} />
  }

  // 只剩 checking 一种可能，不用再写 if
  return (
    <div className="app-shell">
      <div className="panel">
        <h1 className="panel-title">请稍等</h1>
        <p className="message">正在检查登录状态…</p>
      </div>
    </div>
  )
}
