// 居中卡片：撑满屏幕、内容居中、一张白卡片。

export default function CenteredCard({ children }) {
  return (
    <div className="app-shell">
      <div className="panel">{children}</div>
    </div>
  )
}
