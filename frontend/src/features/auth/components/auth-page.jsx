import { useState } from 'react'

import LoginForm from './login-form.jsx'
import RegisterForm from './register-form.jsx'

// 认证页容器：登录、注册两块内容都装进同一张卡片。

export default function AuthPage({ onSuccess, notice }) {
  // 只在这个容器里有效：login | register
  // 容器被卸载（比如登录成功切去清单）时，这个 state 跟着消失，
  // 下次回到未登录状态会重新从 'login' 开始 —— 不用手动复位。
  const [view, setView] = useState('login')

  return (
    <div className="app-shell">
      <div className="panel">
        <h1 className="panel-title">{view === 'register' ? '注册' : '登录'}</h1>

        {view === 'register' ? (
          <RegisterForm
            onSuccess={onSuccess}
            onSwitch={() => setView('login')}
          />
        ) : (
          <LoginForm
            onSuccess={onSuccess}
            onSwitch={() => setView('register')}
            notice={notice}
          />
        )}
      </div>
    </div>
  )
}
