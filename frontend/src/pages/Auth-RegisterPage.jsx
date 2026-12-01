import { useState } from 'react'

import { register, login } from '../api/auth.js'
import PasswordField from '../components/PasswordField.jsx'

// 注册子组件。
//
// 外层的居中和白卡片由 AuthPage 提供，这里只管自己的三个输入框和按钮。
//
// 流程是一件事，背后是两个请求：
//   1. POST /api/auth/register  → 建账号（失败可能是用户名被占、密码太短）
//   2. POST /api/auth/login     → 拿票（注册接口不发票，只能自己补一次）
// 两趟都成功，才调用 onSuccess()。
//
// 为什么要分两个 try：这两步的失败原因完全不同。
// 第一步失败 = 账号没建成；第二步失败 = 账号建成了但没登上。
// 合成一个 try 的话，第二种情况会显示"注册失败"，而用户其实已经注册好了。

export default function AuthRegisterPage({ onSuccess, onSwitch }) {
  const [username, setUsername] = useState('')
  const [password, setPassword] = useState('')
  const [confirm, setConfirm] = useState('')
  const [message, setMessage] = useState('')

  async function handleSubmit(event) {
    event.preventDefault()

    // 本地校验：两次密码对不上，连请求都不用发
    if (password !== confirm) {
      setMessage('两次输入的密码不一致')
      return
    }

    setMessage('正在注册…')

    // 第一趟：建账号
    try {
      await register(username, password)
    } catch (err) {
      setMessage('注册失败：' + err.message)
      return
    }

    // 第二趟：拿票。用户不知道走了两趟，对他来说就是"点了一下注册"。
    setMessage('注册成功，正在登录…')
    try {
      await login(username, password)
      onSuccess()
    } catch (err) {
      // 账号已经有了，只是这次没登上。要如实说，别让他以为没注册成功。
      setMessage('账号已创建，但自动登录失败：' + err.message + '。请手动登录。')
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

        <PasswordField
          value={password}
          onChange={(event) => setPassword(event.target.value)}
          placeholder="请输入您的密码（至少 8 位）"
        />

        <PasswordField
          value={confirm}
          onChange={(event) => setConfirm(event.target.value)}
          placeholder="请再次确认密码"
        />

        <button type="submit" className="btn btn-primary">
          注册
        </button>
      </form>

      {/* 始终渲染，理由和登录子组件一样：占住一行，卡片高度不跳 */}
      <p className="message message-reserved">{message}</p>

      {/* 这个按钮在 <form> 外面，不会被当成"提交" */}
      <button
        type="button"
        className="btn btn-text btn-block"
        onClick={onSwitch}
      >
        已经有账号了？去登录
      </button>
    </>
  )
}
