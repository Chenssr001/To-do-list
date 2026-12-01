import { useState } from 'react'

import { login } from '../api/auth.js'

// 登录页。
//
// 提交后发给后端：后端验密码、发票（Set-Cookie），浏览器自己把票存起来。
// 成功之后调用 onSuccess()，由父组件决定切到哪个页面。
// 这个页面到此为止，它不知道怎么显示清单。

// onSuccess 是父组件传进来的一件"待办事项"：一个函数。
// 登录页不关心这个函数会做什么 —— 它只负责在合适的时机调用。
// onSwitch 同理：点了"去注册"就按住它，别问它会切到哪。
export default function LoginPage({ onSuccess, onSwitch }) {
  const [username, setUsername] = useState('')
  const [password, setPassword] = useState('')
  const [message, setMessage] = useState('')

  // 提交变成了 async 函数：里面要 await 一个网络请求。
  async function handleSubmit(event) {
    // 仍然要先拦掉表单的默认行为（否则整页刷新，下面这些 state 全丢）
    event.preventDefault()

    setMessage('正在登录…')

    try {
      // await 的意思是「等这个 Promise 有结果再往下走」。
      // 在这期间，下面的代码一行都不执行。
      await login(username, password)

      // 走到这里说明后端回了 200，票也已经被浏览器存好了（Set-Cookie）。
      // 剩下的"切到哪个页面"不归登录页管，交给父组件。
      onSuccess()
    } catch (err) {
      // 密码错、用户不存在，后端都回同一句「用户名或密码错误」
      setMessage('登录失败：' + err.message)
    }
  }

  return (
    <div className="app-shell">
      <div className="panel">
        <h1 className="panel-title">登录</h1>

        {/* onSubmit 挂在 form 上：点按钮和按回车走同一条路 */}
        <form className="auth-form" onSubmit={handleSubmit}>
          <input
            className="field"
            type="text"
            value={username}
            onChange={(event) => setUsername(event.target.value)}
            placeholder="请输入您的用户名"
          />

          <input
            className="field"
            type="password"
            value={password}
            onChange={(event) => setPassword(event.target.value)}
            placeholder="请输入您的密码"
          />

          <button type="submit" className="btn btn-primary">
            登录
          </button>
        </form>

        {/* 始终渲染，哪怕没有内容 —— 它必须占住那一行的位置。
            写成 {message && <p>} 的话，元素时有时无，卡片就会跟着变高变矮；
            而卡片是垂直居中的，一变高整个表单就上下跳一下。 */}
        <p className="message message-reserved">{message}</p>

        <button
          type="button"
          className="btn btn-text btn-block"
          onClick={onSwitch}
        >
          还没有账号？去注册
        </button>
      </div>
    </div>
  )
}
