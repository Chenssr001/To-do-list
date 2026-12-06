export default function TodoFooter({ total, left, onClearDone }) {
  // 一条都没有时，统计没有意义，整块不渲染
  if (total === 0) return null

  return (
    <div className="panel-summary">
      <span>
        共 {total} 项，未完成 {left} 项
      </span>
      <button type="button" className="btn btn-text" onClick={onClearDone}>
        清除已完成
      </button>
    </div>
  )
}
