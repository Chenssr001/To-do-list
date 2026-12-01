import { useEffect, useState } from 'react'

// 这个页面用到的接口，全部来自 ../api/memos.js。
// 它现在既不知道 URL 怎么拼，也不知道请求怎么发 —— 只知道「有几件事可做」。
import { fetchMemos, createMemo, updateMemo, deleteMemo } from '../api/memos.js'

// ---------- 组件 ----------
// 这个文件现在只负责「待办清单这一个屏幕」。
// 它不再知道：应用要不要显示别的页面、用户是从哪进来的。

// onLogout 是父组件给的：它知道怎么作废票、怎么切页面。
// 清单页只负责"按下按钮"和"失败时说话"。
export default function TodoPage({ onLogout }) {
  const [text, setText] = useState('') // 输入框里正在打的字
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

  // 写操作的统一流程：先发请求，成功后再拉一次全量。
  // 返回 true / false，调用方靠它决定「要不要清输入框」。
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

  async function handleKeyDown(event) {
    if (event.key !== 'Enter') return

    const title = text.trim()
    if (!title) return

    // 只有真存进去了才清空输入框，失败时保留用户打的字
    const ok = await run(() => createMemo(title))
    if (ok) setText('')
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
    // 先拍快照，再照着名单删。
    // 边循环边看 items 是不行的 —— 删的过程中 items 会被刷新换掉。
    const done = items.filter((item) => item.done)

    return run(async () => {
      for (const item of done) {
        await deleteMemo(item.id)
      }
    })
  }

  // 点"退出登录"。
  //
  // 注意这里只是把动作转交给父组件，自己不碰认证状态 ——
  // 清单页不知道"退出"之后会去哪个页面，也不该知道。
  // 它唯一负责的是：失败的时候别装作成功了。
  async function handleLogoutClick() {
    try {
      await onLogout()
    } catch (err) {
      // 到这一步说明票还在，用户仍然是登录状态。
      // 所以不要清界面、不要假装退出，如实报一句。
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

        {/* 始终渲染，理由和登录页一样：
            提示一出现卡片就变高，而卡片是垂直居中的，
            于是整个清单会上下跳一下。
            让它永远占住一行，高度就稳了。 */}
        <p className="message message-reserved">{notice}</p>

        <input
          className="field"
          type="text"
          value={text}
          onChange={(event) => setText(event.target.value)}
          onKeyDown={handleKeyDown}
          placeholder="输入待办事项，按回车添加"
        />

        <ul className="todo-list">
          {items.length === 0 && (
            <li className="todo-item is-empty">还没有待办事项</li>
          )}

          {items.map((item) => (
            <li
              key={item.id}
              className={`todo-item${item.done ? ' is-done' : ''}`}
            >
              <input
                className="todo-check"
                type="checkbox"
                checked={item.done}
                onChange={() => toggle(item)}
              />
              <span className="todo-item-text">{item.title}</span>

              {/* type="button" 是防御性的：以后这段放进 <form> 里，
                  不加的话按钮会变成「提交」，顺手把页面刷了 */}
              <button
                type="button"
                className="btn btn-icon"
                onClick={() => remove(item.id)}
                aria-label="删除这条待办"
              >
                ×
              </button>
            </li>
          ))}
        </ul>

        {/* 一条都没有时，统计没有意义，整块不渲染 */}
        {items.length > 0 && (
          <div className="panel-summary">
            <span>
              共 {items.length} 项，未完成 {left} 项
            </span>
            <button type="button" className="btn btn-text" onClick={clearDone}>
              清除已完成
            </button>
          </div>
        )}
      </div>
    </div>
  )
}
