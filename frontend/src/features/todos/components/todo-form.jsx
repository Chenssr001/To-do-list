import { useState } from 'react'

export default function TodoForm({ onSubmit }) {
  const [text, setText] = useState('') // 输入框里正在打的字

  async function handleKeyDown(event) {
    if (event.key !== 'Enter') return

    const title = text.trim()
    if (!title) return

    // 只有真存进去了才清空输入框，失败时保留用户打的字
    const ok = await onSubmit(title)
    if (ok) setText('')
  }

  return (
    <input
      className="field"
      type="text"
      value={text}
      onChange={(event) => setText(event.target.value)}
      onKeyDown={handleKeyDown}
      placeholder="输入待办事项，按回车添加"
    />
  )
}
