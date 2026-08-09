import { Outlet } from 'react-router-dom'
import NavBar from './NavBar'
import BottomNav from './BottomNav'

export default function AppLayout() {
  return (
    <div className="min-h-screen bg-bg-base flex flex-col">
      <NavBar />
      <main className="flex-1 pt-14 pb-20">
        <Outlet />
      </main>
      <BottomNav />
    </div>
  )
}
