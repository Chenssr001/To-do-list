import { useEffect, useState } from 'react'

import { fetchMemos, createMemo, updateMemo, deleteMemo } from '../api/memos.js'
import TodoItem from './todo-item.jsx'
import TodoForm from './todo-form.jsx'
import TodoFooter from './todo-footer.jsx'

// ---------- 组件 ----------
// 这个文件现在只负责「待办清单这一个屏幕」。

// onLogout 是父组件给的：它知道怎么作废票、怎么切页面。清单页只负责"按下按钮"和"失败时说话"。
export default function TodoPage({ onLogout }) {
  const [items, setItems] = useState([]) // 待办清单，由后端提供
  const [notice, setNotice] = useState('') // 出错时的提示

  // 派生值：不另开一个 state 存「未完成几条」，每次渲染现算。
  const left = items.filter((item) => !item.done).length

  // 页面打开时，问后端要清单（这是「读」）。
  useEffect(() => {
    fetchMemos()
      .then(setItems)
      .catch((err) => setNotice('清单加载失败：' + err.message))
  }, [])

  // 写操作的统一流程：先发请求，成功后再拉一次全量。返回 true / false，调用方靠它决定「要不要清输入框」。
  async function run(action) {
    try {
      await action()
      setItems(await fetchMemos()) // 以服务端为准，界面永远等于数据库
      setNotice('')
      return true
    } catch (err) {
      // 直接用错误自己带的原因，不再统一糊一句「确认后端在运行」
      setNotice(err.message)
      return false
    }
  }

  function handleCreate(title) {
    return run(() => createMemo(title))
  }

  // 勾选：接后端。PUT 是整体替换，所以 title 必须原样带回去
  function toggle(item) {
    return run(() =>
      updateMemo(item.id, { title: item.title, done: !item.done }),
    )
  }

  // 删一条：接后端，成功后再拉全量
  function remove(id) {
    return run(() => deleteMemo(id))
  }

  // 清除已完成：没有「批量删除」接口，只能对每一条发一次 DELETE
  function clearDone() {
    // 先拍快照，再照着名单删。边循环边看 items 是不行的 —— 删的过程中 items 会被刷新换掉。
    const done = items.filter((item) => item.done)

    return run(async () => {
      for (const item of done) {
        await deleteMemo(item.id)
      }
    })
  }

  // 点"退出登录"。
  // 只是把动作转交给父组件，自己不碰认证状态
  async function handleLogoutClick() {
    try {
      await onLogout()
    } catch (err) {
      // 到这一步，说明票还在，用户仍然是登录状态。
      setNotice('退出失败：' + err.message)
    }
  }

  return (
    <div className="app-shell">
      <div className="panel">
        {/* 标题和退出按钮排成一行：左边标题，右边按钮。
            用一个容器包起来，是为了让 flex 有东西可以管 ——
            直接把 h1 和 button 都塞进 .panel 里是不行的，
            .panel 里还有列表、输入框，它们都该是竖着排的。 */}
        <div className="panel-head">
          <h1 className="panel-title">待办清单</h1>
          <button
            type="button"
            className="btn btn-text"
            onClick={handleLogoutClick}
          >
            退出登录
          </button>
        </div>

        {/* 始终渲染，预留一部分空间 */}
        <p className="message message-reserved">{notice}</p>

        <TodoForm onSubmit={handleCreate} />

        <ul className="todo-list">
          {items.length === 0 && (
            <li className="todo-item is-empty">还没有待办事项</li>
          )}

          {items.map((item) => (
            <TodoItem
              key={item.id}
              item={item}
              onToggle={toggle}
              onRemove={remove}
            />
          ))}
        </ul>

        <TodoFooter
          total={items.length}
          left={left}
          onClearDone={clearDone}
        />
      </div>
    </div>
  )
}
