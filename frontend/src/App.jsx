import { useEffect, useState } from 'react'

import TodoPage from './pages/TodoPage.jsx'
import LoginPage from './pages/LoginPage.jsx'
import RegisterPage from './pages/RegisterPage.jsx'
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

  // 只有 guest 的时候才用得上：现在给用户看登录页，还是注册页。
  // 它是"状态里的状态"，但比 status 低一级 —— 登录了就不存在这个问题。
  const [view, setView] = useState('login') // login | register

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
    setView('login') // 下次回到 guest 时，落在登录页
    setStatus('guest')
  }

  if (status === 'authed') return <TodoPage onLogout={handleLogout} />

  if (status === 'guest') {
    if (view === 'register') {
      return (
        <RegisterPage
          onSuccess={() => {
            // 顺手把 view 复位：以后加了"退出登录"，回到 guest 时
            // 应该看到登录页，而不是还停在注册页。
            setView('login')
            setStatus('authed')
          }}
          onSwitch={() => setView('login')}
        />
      )
    }

    // 把"成功后要做什么"打包成一个函数交给登录页。
    // 登录页只管调用它，不知道它背后会改哪个 state。
    return (
      <LoginPage
        onSuccess={() => setStatus('authed')}
        onSwitch={() => setView('register')}
      />
    )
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
