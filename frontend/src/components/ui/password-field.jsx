import { useState } from 'react'

// 密码输入框：一个输入框 + 右侧的小眼睛。
//
// 它的内部状态只有一个：现在明不明文。
// 外面完全不需要知道这件事 —— 登录页只知道「我有个密码框，值变了告诉我」。
//
// 三个 props（从外面传进来的东西）：
//   value       当前的值
//   onChange    值变了要调用的函数
//   placeholder 没输入时显示的灰字

export default function PasswordField({ value, onChange, placeholder }) {
  // 注意这个 state 的位置：它在组件**内部**。
  // 所以页面上有几个 <PasswordField />，就有几份 visible，互不干扰。
  const [visible, setVisible] = useState(false)

  return (
    <div className="field-wrap">
      <input
        className="field"
        type={visible ? 'text' : 'password'}
        value={value}
        onChange={onChange}
        placeholder={placeholder}
      />

      <button
        type="button"
        className="btn field-eye"
        onClick={() => setVisible(!visible)}
        aria-label={visible ? '隐藏密码' : '显示密码'}
        title={visible ? '隐藏密码' : '显示密码'}
      >
        {visible ? '🙈' : '👁'}
      </button>
    </div>
  )
}
