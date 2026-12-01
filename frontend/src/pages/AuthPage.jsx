import { useState } from 'react'

import AuthLoginPage from './Auth-LoginPage.jsx'
import AuthRegisterPage from './Auth-RegisterPage.jsx'

// 认证页容器：登录、注册两块内容都装进同一张卡片。
//
// 现在它管三件事：
//   1. 外壳 —— 撑满屏幕、居中、白卡片
//   2. 标题 —— 跟着 view 变，只写这一份
//   3. 切换 —— view 这个 state 从 App 搬到了这里
//
// 为什么搬下来：登录 / 注册怎么切，是"未登录"时的内部细节。
// App 只需要知道用户登没登录，不需要知道现在停在哪个表单上。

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
          <AuthRegisterPage
            onSuccess={onSuccess}
            onSwitch={() => setView('login')}
          />
        ) : (
          <AuthLoginPage
            onSuccess={onSuccess}
            onSwitch={() => setView('register')}
            notice={notice}
          />
        )}
      </div>
    </div>
  )
}
