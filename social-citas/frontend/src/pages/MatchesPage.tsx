import { useEffect } from 'react'
import { useNavigate } from 'react-router-dom'
import { useAuthStore } from '../store/authStore'
import { useAppStore } from '../store/appStore'
import NavBar from '../components/NavBar'

export default function MatchesPage() {
  const navigate = useNavigate()
  const { token } = useAuthStore()
  const { matches, setCandidates } = useAppStore()

  useEffect(() => {
    async function fetchMatches() {
      try {
        const res = await fetch('http://localhost:8080/api/v1/matches', {
          headers: { Authorization: `Bearer ${token}` },
        })
        if (res.ok) {
          const data = await res.json()
          setCandidates(data.matches || [])
        }
      } catch {
        // ignore
      }
    }
    fetchMatches()
  }, [token, setCandidates])

  return (
    <div className="min-h-screen bg-gray-50 flex flex-col">
      <header className="bg-white shadow-sm px-4 py-3">
        <h1 className="text-xl font-bold text-gray-900">Tus Matches</h1>
      </header>

      <main className="flex-1 p-4">
        {matches.length === 0 ? (
          <div className="text-center text-gray-400 mt-20">
            <p className="text-4xl mb-4">💜</p>
            <p>Todavía no tenés matches</p>
            <p className="text-sm mt-1">Seguí descubriendo personas</p>
          </div>
        ) : (
          <div className="grid grid-cols-2 gap-3">
            {matches.map((match) => (
              <button
                key={match.id}
                onClick={() => navigate(`/chat/${match.id}`)}
                className="bg-white rounded-2xl p-4 shadow-sm flex flex-col items-center hover:shadow-md transition-shadow"
              >
                <div className="w-16 h-16 rounded-full bg-gradient-to-br from-pink-400 to-rose-500 flex items-center justify-center text-white text-xl font-bold mb-2">
                  {match.name.charAt(0).toUpperCase()}
                </div>
                <p className="font-medium text-gray-900 text-sm">{match.name}</p>
                {match.lastMessage && (
                  <p className="text-xs text-gray-400 mt-1 truncate w-full text-center">
                    {match.lastMessage}
                  </p>
                )}
                {match.unreadCount > 0 && (
                  <span className="mt-1 bg-rose-500 text-white text-xs rounded-full px-2 py-0.5">
                    {match.unreadCount}
                  </span>
                )}
              </button>
            ))}
          </div>
        )}
      </main>

      <NavBar />
    </div>
  )
}
