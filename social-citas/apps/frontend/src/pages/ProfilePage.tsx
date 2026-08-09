import { useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { motion } from 'framer-motion'
import { useAuthStore } from '../store/authStore'
import NavBar from '../components/NavBar'
import BottomNav from '../components/BottomNav'

type Mode = 'normal' | 'anon'

export default function ProfilePage() {
  const navigate = useNavigate()
  const { logout } = useAuthStore()
  const [mode, setMode] = useState<Mode>('normal')
  const [trustScore, _setTrustScore] = useState(87)
  const [aka, setAka] = useState('Usuario')

  function handleLogout() {
    logout()
    navigate('/')
  }

  return (
    <div className="min-h-screen bg-bg-base flex flex-col">
      <NavBar />

      <main className="flex-1 pt-16 pb-24 px-4">
        {/* Profile header */}
        <motion.div
          className="flex flex-col items-center pt-6 mb-6"
          initial={{ opacity: 0, y: -10 }}
          animate={{ opacity: 1, y: 0 }}
          transition={{ duration: 0.3 }}
        >
          <div className="relative">
            <div className="w-28 h-28 rounded-full bg-gradient-to-br from-rose-500 to-violet-500 flex items-center justify-center text-white text-4xl font-black ring-4 ring-bg-base">
              {aka.charAt(0).toUpperCase()}
            </div>
            {/* Online indicator */}
            <div className="absolute bottom-1 right-1 w-4 h-4 bg-emerald-500 rounded-full border-2 border-bg-base" />
          </div>
          <h2 className="text-2xl font-black text-text-primary mt-3">{aka}</h2>
          <p className="text-text-muted text-sm">@{aka.toLowerCase().replace(/\s/g, '_')}</p>
        </motion.div>

        {/* Card */}
        <motion.div
          className="bg-bg-card rounded-3xl p-5 border border-border-subtle space-y-5"
          initial={{ opacity: 0, y: 10 }}
          animate={{ opacity: 1, y: 0 }}
          transition={{ duration: 0.3, delay: 0.1 }}
        >
          {/* AKA */}
          <div>
            <label className="text-sm text-text-secondary font-medium">AKA (seudónimo visible)</label>
            <input
              type="text"
              value={aka}
              onChange={(e) => setAka(e.target.value)}
              className="w-full mt-1.5 h-11 px-4 bg-bg-base border border-border-subtle rounded-2xl text-text-primary placeholder-text-muted focus:outline-none focus:ring-2 focus:ring-rose-500/30 focus:border-rose-500 transition-all text-sm"
            />
          </div>

          {/* Mode toggle */}
          <div>
            <label className="text-sm text-text-secondary font-medium">Modo de cita</label>
            <div className="flex gap-2 mt-1.5">
              {(['normal', 'anon'] as Mode[]).map((m) => (
                <motion.button
                  key={m}
                  onClick={() => setMode(m)}
                  className={`flex-1 py-2.5 rounded-2xl text-sm font-semibold transition-colors ${
                    mode === m
                      ? m === 'anon'
                        ? 'bg-violet-500 text-white'
                        : 'bg-emerald-500 text-white'
                      : 'bg-bg-base text-text-muted border border-border-subtle'
                  }`}
                  whileTap={{ scale: 0.97 }}
                >
                  {m === 'normal' ? 'Normal' : 'Anónimo 🔒'}
                </motion.button>
              ))}
            </div>
            <p className="text-xs text-text-muted mt-1.5">
              {mode === 'anon'
                ? 'Tu identidad se revela solo cuando ambos hacen match.'
                : 'Perfil visible con tu información habitual.'}
            </p>
          </div>

          {/* Trust score */}
          <div className="flex items-center justify-between">
            <div>
              <p className="text-sm text-text-secondary">Trust Score</p>
              <p className="text-2xl font-black text-text-primary">{trustScore}<span className="text-text-muted text-base font-medium">/100</span></p>
            </div>
            <div className="w-28 h-2 bg-bg-base rounded-full overflow-hidden">
              <motion.div
                className="h-full bg-gradient-to-r from-rose-500 to-violet-500 rounded-full"
                initial={{ width: '0%' }}
                animate={{ width: `${trustScore}%` }}
                transition={{ duration: 0.6, ease: 'easeOut', delay: 0.3 }}
              />
            </div>
          </div>
        </motion.div>

        {/* Logout */}
        <motion.button
          onClick={handleLogout}
          className="w-full mt-4 py-3.5 bg-bg-card text-red-400 font-medium rounded-2xl border border-border-subtle hover:border-red-500/30 transition-colors"
          initial={{ opacity: 0 }}
          animate={{ opacity: 1 }}
          transition={{ delay: 0.2 }}
          whileTap={{ scale: 0.98 }}
        >
          Cerrar sesión
        </motion.button>
      </main>

      <BottomNav />
    </div>
  )
}
