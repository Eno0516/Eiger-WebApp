import { useParams, Outlet, NavLink } from 'react-router-dom'

// /admin/circles/:id の別タブレイアウト。
// サイドバーでメンバー管理・イベント管理などを切り替える。
export function CircleDetailLayout() {
  const { id: circleId } = useParams<{ id: string }>()

  const navLinkStyle = ({ isActive }: { isActive: boolean }) => ({
    display: 'block',
    padding: '0.5rem 0.75rem',
    borderRadius: '0.375rem',
    color: isActive ? '#fff' : '#94a3b8',
    background: isActive ? '#334155' : 'transparent',
    textDecoration: 'none',
    fontSize: '0.875rem',
  })

  return (
    <div style={{ display: 'flex', minHeight: '100vh' }}>
      <nav style={{ width: '240px', background: '#1e293b', color: '#fff', padding: '1.5rem 1rem', flexShrink: 0 }}>
        <p style={{ margin: '0 0 1rem', fontSize: '0.75rem', fontWeight: 600, textTransform: 'uppercase', color: '#94a3b8', letterSpacing: '0.05em' }}>
          Circle {circleId}
        </p>
        <ul style={{ listStyle: 'none', padding: 0, margin: 0, display: 'flex', flexDirection: 'column', gap: '0.25rem' }}>
          <li>
            <NavLink to={`/admin/circles/${circleId}/members`} style={navLinkStyle}>
              メンバー管理
            </NavLink>
          </li>
          <li>
            <NavLink to={`/admin/circles/${circleId}/events`} style={navLinkStyle}>
              イベント管理
            </NavLink>
          </li>
        </ul>
      </nav>
      <main style={{ flex: 1, padding: '2rem' }}>
        <Outlet />
      </main>
    </div>
  )
}
