import { useEffect, useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { motion } from 'framer-motion'
import { useAuthStore } from '../store/authStore'
import { useAppStore } from '../store/appStore'
import SwipeCard from '../components/SwipeCard'
import NavBar from '../components/NavBar'
import BottomNav from '../components/BottomNav'

const GRADIENTS = [
  'from-rose-500 to-violet-500',
  'from-violet-500 to-purple-500',
  'from-purple-500 to-cyan-400',
  'from-amber-500 to-rose-500',
  'from-emerald-500 to-cyan-400',
]

function getGradient(seed: string): string {
  const idx = seed.charCodeAt(0) % GRADIENTS.length
  return GRADIENTS[idx]
}

export interface BackendCandidate {
  id: number
  real_name: string
  bio: string
  photo_url: string
  gender: string
  birth_date: string
  trust_score: number
  mode: string
}

export default function DiscoveryPage() {
  const navigate = useNavigate()
  const { userId } = useAuthStore()
  const { candidates, swipes, currentIndex, setCandidates, addSwipe, addMatch, nextCandidate } = useAppStore()
  const [loading, setLoading] = useState(true)
  const [pendingSwipe, setPendingSwipe] = useState<'like' | 'nope' | null>(null)
  const [revealed, setRevealed] = useState(false)

  useEffect(() => {
    if (!userId) return
    async function fetchCandidates() {
      try {
        const res = await fetch(`/api/v1/discovery?user_id=${userId}`)
        if (res.ok) {
          const data: BackendCandidate[] = await res.json()
          setCandidates(data.map((c) => ({
            id: String(c.id),
            name: c.real_name,
            age: new Date().getFullYear() - new Date(c.birth_date).getFullYear(),
            bio: c.bio,
            avatarSeed: String(c.id),
          })))
        }
      } catch {
        // ignore
      } finally {
        setLoading(false)
      }
    }
    fetchCandidates()
  }, [userId, setCandidates])

  const current = candidates[currentIndex]

  async function handleSwipe(direction: 'like' | 'nope') {
    if (!current || !userId) return
    setPendingSwipe(direction)
    setRevealed(true)

    addSwipe(current.id, direction)

    try {
      const res = await fetch('/api/v1/swipes', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({
          swiper_id: Number(userId),
          target_id: Number(current.id),
          direction,
        }),
      })
      if (res.ok) {
        const data = await res.json()
        if (data.match_id) {
          addMatch({ id: String(data.match_id), name: current.name, avatarSeed: current.avatarSeed, unreadCount: 0 })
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
  const remainingCount = Math.max(0, candidates.length - swipedCount - currentIndex)

  return (
    <div className="min-h-screen bg-bg-base flex flex-col">
      <NavBar />

      <main className="flex-1 flex flex-col items-center justify-center px-4 pt-16 pb-24 relative">
        {loading ? (
          <motion.div
            className="text-center"
            initial={{ opacity: 0 }}
            animate={{ opacity: 1 }}
          >
            <p className="text-text-secondary">Buscando personas cerca tuyo...</p>
          </motion.div>
        ) : !current ? (
          <motion.div
            className="text-center"
            initial={{ opacity: 0, y: 10 }}
            animate={{ opacity: 1, y: 0 }}
          >
            <div className="text-5xl mb-4">🚀</div>
            <p className="text-text-secondary mb-2">¡Volve mañana!</p>
            <p className="text-text-muted text-sm mb-6">No hay más personas cerca.</p>
            <button
              onClick={() => navigate('/matches')}
              className="text-rose-500 font-medium text-sm hover:underline"
            >
              Ver tus matches
            </button>
          </motion.div>
        ) : (
          <motion.div
            className="w-full max-w-sm"
            initial={{ opacity: 0, y: 20 }}
            animate={{ opacity: 1, y: 0 }}
            transition={{ duration: 0.3 }}
          >
            <SwipeCard
              candidate={current}
              gradient={getGradient(current.avatarSeed)}
              revealed={revealed}
              pending={pendingSwipe}
              onSwipe={handleSwipe}
            />
          </motion.div>
        )}

        {/* Progress dots */}
        {candidates.length > 0 && (
          <div className="flex items-center justify-center gap-1.5 mt-6">
            {Array.from({ length: Math.min(5, candidates.length) }).map((_, i) => {
              const idx = currentIndex + i
              const isActive = i === 0
              const isSwiped = idx < currentIndex
              return (
                <div
                  key={i}
                  className={`h-1.5 rounded-full transition-all ${
                    isActive ? 'w-5 bg-rose-500' : isSwiped ? 'w-1.5 bg-rose-500/40' : 'w-1.5 bg-border-subtle'
                  }`}
                />
              )
            })}
          </div>
        )}

        {remainingCount > 0 && (
          <p className="text-text-muted text-xs mt-2">{remainingCount} restantes</p>
        )}
      </main>

      <BottomNav />
    </div>
  )
}
