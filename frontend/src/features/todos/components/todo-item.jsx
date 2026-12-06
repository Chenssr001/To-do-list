export default function TodoItem({ item, onToggle, onRemove }) {
  return (
    <li className={`todo-item${item.done ? ' is-done' : ''}`}>
      <input
        className="todo-check"
        type="checkbox"
        checked={item.done}
        onChange={() => onToggle(item)}
      />
      <span className="todo-item-text">{item.title}</span>

      {/* type="button" 是防御性的：以后这段放进 <form> 里，
          不加的话按钮会变成「提交」，顺手把页面刷了 */}
      <button
        type="button"
        className="btn btn-icon"
        onClick={() => onRemove(item.id)}
        aria-label="删除这条待办"
      >
        ×
      </button>
    </li>
  )
}
