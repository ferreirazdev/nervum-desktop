import {Outlet} from 'react-router-dom'

/** Layout sem chrome, usado em páginas públicas (login, registro, landing). */
export function AppLayout() {
  return (
    <div className="h-full">
      <Outlet />
    </div>
  )
}
