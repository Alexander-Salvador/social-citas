import { Link } from 'react-router-dom'
import { useAuthStore } from '../store/authStore'

interface NavBarProps {
  showLogo?: boolean
}

export default function NavBar({ showLogo = true }: NavBarProps) {
  const { userId } = useAuthStore()

  return (
    <header className="fixed top-0 left-0 right-0 z-40 bg-bg-base/95 backdrop-blur-sm border-b border-border-subtle">
      <div className="flex items-center justify-between h-14 px-4 max-w-lg mx-auto">
        {showLogo ? (
          <Link to="/" className="flex items-center gap-2">
            <span className="text-rose-500 text-xl">♥</span>
            <span className="font-black text-text-primary tracking-tight text-lg">
              Social Citas
            </span>
          </Link>
        ) : (
          <div />
        )}

        <div className="flex items-center gap-3">
          {userId && (
            <Link
              to="/profile"
              className="w-8 h-8 rounded-full bg-gradient-to-br from-rose-500 to-violet-500 flex items-center justify-center text-white text-sm font-bold"
            >
              ♠
            </Link>
          )}
        </div>
      </div>
    </header>
  )
}
