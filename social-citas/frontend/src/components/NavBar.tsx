import { Link, useLocation } from 'react-router-dom'

const NAV_ITEMS = [
  { path: '/app', label: 'Descubrir', icon: '♦' },
  { path: '/matches', label: 'Matches', icon: '♥' },
  { path: '/profile', label: 'Perfil', icon: '♠' },
]

export default function NavBar() {
  const location = useLocation()

  return (
    <nav className="bg-white border-t px-4 py-2 flex justify-around">
      {NAV_ITEMS.map((item) => {
        const active = location.pathname === item.path
        return (
          <Link
            key={item.path}
            to={item.path}
            className={`flex flex-col items-center py-1 px-4 rounded-xl transition-colors ${
              active ? 'text-rose-500' : 'text-gray-400'
            }`}
          >
            <span className="text-xl">{item.icon}</span>
            <span className="text-xs mt-0.5 font-medium">{item.label}</span>
          </Link>
        )
      })}
    </nav>
  )
}
