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

      {/* type="button"，防止直接触发提交 */}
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
