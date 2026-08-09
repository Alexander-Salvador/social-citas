import { useEffect, useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { useAuthStore } from '../store/authStore'
import { useAppStore, Candidate } from '../store/appStore'
import SwipeCard from '../components/SwipeCard'
import NavBar from '../components/NavBar'

const GRADIENTS = [
  'from-pink-400 to-rose-500',
  'from-purple-400 to-violet-500',
  'from-blue-400 to-cyan-500',
  'from-orange-400 to-red-500',
  'from-green-400 to-emerald-500',
]

function getGradient(seed: string): string {
  const idx = seed.charCodeAt(0) % GRADIENTS.length
  return GRADIENTS[idx]
}

export default function DiscoveryPage() {
  const navigate = useNavigate()
  const { token } = useAuthStore()
  const { candidates, swipes, currentIndex, setCandidates, addSwipe, addMatch, nextCandidate } = useAppStore()
  const [loading, setLoading] = useState(true)
  const [pendingSwipe, setPendingSwipe] = useState<'like' | 'nope' | null>(null)
  const [revealed, setRevealed] = useState(false)

  useEffect(() => {
    async function fetchCandidates() {
      try {
        const res = await fetch('http://localhost:8080/api/v1/discovery/candidates', {
          headers: { Authorization: `Bearer ${token}` },
        })
        if (res.ok) {
          const data = await res.json()
          setCandidates(data.candidates || [])
        }
      } catch {
        // ignore
      } finally {
        setLoading(false)
      }
    }
    fetchCandidates()
  }, [token, setCandidates])

  const current = candidates[currentIndex]

  async function handleSwipe(direction: 'like' | 'nope') {
    if (!current) return
    setPendingSwipe(direction)
    setRevealed(true)

    addSwipe(current.id, direction)

    try {
      const res = await fetch(`/api/v1/swipe/${current.id}/${direction}`, {
        method: 'POST',
        headers: { Authorization: `Bearer ${token}` },
      })
      if (res.ok) {
        const data = await res.json()
        if (data.matched) {
          addMatch({ id: current.id, name: current.name, avatarSeed: current.avatarSeed, unreadCount: 0 })
        }
      }
    } catch {
      // ignore
    }

    setTimeout(() => {
      setPendingSwipe(null)
      setRevealed(false)
      nextCandidate()
    }, 600)
  }

  const swipedCount = Object.keys(swipes).length
  const remainingCount = Math.max(0, (candidates.length - swipedCount - currentIndex))

  return (
    <div className="min-h-screen bg-gray-50 flex flex-col">
      <header className="bg-white shadow-sm px-4 py-3 flex items-center justify-between">
        <h1 className="text-xl font-bold text-rose-500">Social Citas</h1>
        <span className="text-sm text-gray-400">{remainingCount} restantes</span>
      </header>

      <main className="flex-1 flex flex-col items-center justify-center p-6 relative">
        {loading ? (
          <div className="text-gray-400">Buscando personas cerca tuyo...</div>
        ) : !current ? (
          <div className="text-center">
            <p className="text-gray-500 mb-4">No hay más personas por ahora</p>
            <button
              onClick={() => navigate('/matches')}
              className="text-rose-500 font-medium hover:underline"
            >
              Ver tus matches
            </button>
          </div>
        ) : (
          <div className="w-full max-w-sm">
            <SwipeCard
              candidate={current}
              gradient={getGradient(current.avatarSeed)}
              revealed={revealed}
              pending={pendingSwipe}
              onSwipe={handleSwipe}
            />
          </div>
        )}
      </main>

      <NavBar />
    </div>
  )
}
