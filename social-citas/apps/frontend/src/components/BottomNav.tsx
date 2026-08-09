import { Link, useLocation } from 'react-router-dom'

const TABS = [
  { path: '/app', label: 'Descubrir', icon: '♦' },
  { path: '/matches', label: 'Matches', icon: '♥' },
  { path: '/chat/0', label: 'Chat', icon: '✉' },
  { path: '/profile', label: 'Perfil', icon: '♠' },
]

export default function BottomNav() {
  const location = useLocation()

  return (
    <nav className="fixed bottom-0 left-0 right-0 z-50 bg-bg-base border-t border-border-subtle pb-safe">
      <div className="flex justify-around items-center h-16 max-w-lg mx-auto">
        {TABS.map((tab) => {
          // Highlight Chat tab when inside /chat/:id
          const isChat = tab.path === '/chat/0' && location.pathname.startsWith('/chat/')
          const isActive = tab.path === '/app'
            ? location.pathname === '/app'
            : tab.path === '/matches'
            ? location.pathname === '/matches'
            : tab.path === '/profile'
            ? location.pathname === '/profile'
            : isChat

          return (
            <Link
              key={tab.path}
              to={tab.path}
              className={`flex flex-col items-center justify-center w-full py-2 transition-colors ${
                isActive ? 'text-rose-500' : 'text-text-muted'
              }`}
            >
              <span className="text-2xl">{tab.icon}</span>
              <span className="text-[10px] mt-0.5 font-medium">{tab.label}</span>
            </Link>
          )
        })}
      </div>
    </nav>
  )
}
