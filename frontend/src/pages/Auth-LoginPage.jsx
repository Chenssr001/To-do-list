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

export default function AuthLoginPage({ onSuccess, onSwitch, notice }) {
  const [username, setUsername] = useState('')
  const [password, setPassword] = useState('')

  // 初值取父组件传来的 notice：连不上后端时，一进页面就能看见那句话。
  // 注意 useState 的参数是「初始值」—— 只在挂载那一次读。
  // 之后父组件再改 notice，这里的 message 不会跟着变。
  const [message, setMessage] = useState(notice || '')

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
        {/* 下面两个输入框，onChange 里都做两件事：存值，顺手清掉旧提示。
            旧提示可能是「连不上后端」，也可能是上次的「登录失败」——
            用户已经在重新输入了，那条提示就成了噪音。 */}
        <input
          className="field"
          type="text"
          value={username}
          onChange={(event) => {
            setUsername(event.target.value)
            setMessage('')
          }}
          placeholder="请输入您的用户名"
        />

        {/* 一行就是一个带眼睛的密码框，眼睛自己管自己 */}
        <PasswordField
          value={password}
          onChange={(event) => {
            setPassword(event.target.value)
            setMessage('')
          }}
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
