import { useEffect } from 'react'
import { useNavigate } from 'react-router-dom'
import { motion } from 'framer-motion'
import { useAuthStore } from '../store/authStore'
import { useAppStore } from '../store/appStore'
import NavBar from '../components/NavBar'
import BottomNav from '../components/BottomNav'

export interface BackendMatch {
  id: number
  user1_id: number
  user2_id: number
  created_at: string
  other_user_id: number
  other_user_name: string
}

const AVATAR_GRADIENTS = [
  'from-rose-500 to-violet-500',
  'from-violet-500 to-cyan-400',
  'from-amber-500 to-rose-500',
  'from-emerald-500 to-violet-500',
]

function getAvatarGradient(seed: string): string {
  const idx = seed.charCodeAt(0) % AVATAR_GRADIENTS.length
  return AVATAR_GRADIENTS[idx]
}

export default function MatchesPage() {
  const navigate = useNavigate()
  const { userId } = useAuthStore()
  const { matches, setMatches } = useAppStore()

  useEffect(() => {
    if (!userId) return
    async function fetchMatches() {
      try {
        const res = await fetch(`/api/v1/matches?user_id=${userId}`)
        if (res.ok) {
          const data: BackendMatch[] = await res.json()
          setMatches(data.map((m) => ({
            id: String(m.id),
            name: m.other_user_name,
            avatarSeed: String(m.other_user_id),
            unreadCount: 0,
          })))
        }
      } catch {
        // ignore
      }
    }
    fetchMatches()
  }, [userId, setMatches])

  return (
    <div className="min-h-screen bg-bg-base flex flex-col">
      <NavBar />

      <main className="flex-1 pt-16 pb-24 px-4">
        <motion.h1
          className="text-2xl font-black text-text-primary mb-6"
          initial={{ opacity: 0, y: -10 }}
          animate={{ opacity: 1, y: 0 }}
          transition={{ duration: 0.3 }}
        >
          Matches
        </motion.h1>

        {matches.length === 0 ? (
          <motion.div
            className="text-center mt-20"
            initial={{ opacity: 0 }}
            animate={{ opacity: 1 }}
          >
            <div className="text-5xl mb-4">💜</div>
            <p className="text-text-secondary font-medium">Aún no hay matches</p>
            <p className="text-text-muted text-sm mt-1">Seguí swipeando 🚀</p>
          </motion.div>
        ) : (
          <div className="space-y-2">
            {matches.map((match, index) => (
              <motion.button
                key={match.id}
                onClick={() => navigate(`/chat/${match.id}`)}
                className="w-full flex items-center gap-4 p-4 bg-bg-card rounded-2xl border border-border-subtle hover:border-rose-500/30 transition-colors"
                initial={{ opacity: 0, y: 10 }}
                animate={{ opacity: 1, y: 0 }}
                transition={{
                  duration: 0.2,
                  delay: index * 0.05,
                }}
              >
                {/* Avatar with gradient */}
                <div
                  className={`w-12 h-12 rounded-full bg-gradient-to-br ${getAvatarGradient(
                    match.avatarSeed
                  )} flex items-center justify-center text-white font-bold text-lg flex-shrink-0`}
                >
                  {match.name.charAt(0).toUpperCase()}
                </div>

                {/* Text */}
                <div className="flex-1 min-w-0 text-left">
                  <p className="font-semibold text-text-primary text-sm">{match.name}</p>
                  {match.lastMessage && (
                    <p className="text-text-muted text-xs truncate mt-0.5">
                      {match.lastMessage}
                    </p>
                  )}
                </div>

                {/* Unread badge */}
                {match.unreadCount > 0 ? (
                  <span className="w-5 h-5 bg-rose-500 rounded-full flex items-center justify-center text-white text-xs font-bold flex-shrink-0">
                    {match.unreadCount > 9 ? '9+' : match.unreadCount}
                  </span>
                ) : (
                  <div className="w-5 h-5 flex-shrink-0" />
                )}
              </motion.button>
            ))}
          </div>
        )}
      </main>

      <BottomNav />
    </div>
  )
}
