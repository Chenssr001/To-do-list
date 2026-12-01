import { useState } from 'react'

import { login } from '../api/auth.js'
import PasswordField from '../components/PasswordField.jsx'

// 登录子组件。
//
// 它不再是「一个页面」：居中和白卡片由 AuthPage 提供。
// 它只负责自己这一块 —— 两个输入框、一个按钮、一行提示、一个切换按钮。
//
// <>...</> 是 Fragment（片段）：需要一个函数返回多个并列元素、
// 又不想为此多套一层 div 时用它。

export default function AuthLoginPage({ onSuccess, onSwitch }) {
  const [username, setUsername] = useState('')
  const [password, setPassword] = useState('')
  const [message, setMessage] = useState('')

  async function handleSubmit(event) {
    event.preventDefault()
    setMessage('正在登录…')

    try {
      await login(username, password)
      onSuccess()
    } catch (err) {
      setMessage('登录失败：' + err.message)
    }
  }

  return (
    <>
      <form className="auth-form" onSubmit={handleSubmit}>
        <input
          className="field"
          type="text"
          value={username}
          onChange={(event) => setUsername(event.target.value)}
          placeholder="请输入您的用户名"
        />

        {/* 一行就是一个带眼睛的密码框，眼睛自己管自己 */}
        <PasswordField
          value={password}
          onChange={(event) => setPassword(event.target.value)}
          placeholder="请输入您的密码"
        />

        <button type="submit" className="btn btn-primary">
          登录
        </button>
      </form>

      {/* 始终渲染，哪怕没内容：它得占住那一行，否则卡片高度会跳 */}
      <p className="message message-reserved">{message}</p>

      {/* 在 <form> 外面，所以不会被当成"提交" */}
      <button
        type="button"
        className="btn btn-text btn-block"
        onClick={onSwitch}
      >
        还没有账号？去注册
      </button>
    </>
  )
}
