import { useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { useAuthStore } from '../store/authStore'
import NavBar from '../components/NavBar'

type Mode = 'normal' | 'anon'

export default function ProfilePage() {
  const navigate = useNavigate()
  const { token, logout } = useAuthStore()
  const [mode, setMode] = useState<Mode>('normal')
  const [trustScore, setTrustScore] = useState(87)
  const [aka, setAka] = useState('Elena')

  function handleLogout() {
    logout()
    navigate('/')
  }

  return (
    <div className="min-h-screen bg-gray-50 flex flex-col">
      <header className="bg-white shadow-sm px-4 py-3">
        <h1 className="text-lg font-semibold text-gray-900">Mi Perfil</h1>
      </header>

      <main className="flex-1 p-6 space-y-6">
        <div className="flex flex-col items-center">
          <div className="w-24 h-24 rounded-full bg-gradient-to-br from-pink-400 to-rose-500 flex items-center justify-center text-white text-3xl font-bold mb-4">
            {aka.charAt(0).toUpperCase()}
          </div>
          <h2 className="text-2xl font-bold text-gray-900">{aka}</h2>
          <p className="text-gray-400 text-sm">@{aka.toLowerCase().replace(/\s/g, '_')}</p>
        </div>

        <div className="bg-white rounded-2xl p-4 shadow-sm space-y-4">
          <div>
            <label className="text-sm text-gray-500">AKA (seudónimo visible)</label>
            <input
              type="text"
              value={aka}
              onChange={(e) => setAka(e.target.value)}
              className="w-full mt-1 px-3 py-2 border border-gray-200 rounded-xl focus:outline-none focus:ring-2 focus:ring-rose-400"
            />
          </div>

          <div>
            <label className="text-sm text-gray-500">Modo de cita</label>
            <div className="flex gap-2 mt-1">
              {(['normal', 'anon'] as Mode[]).map((m) => (
                <button
                  key={m}
                  onClick={() => setMode(m)}
                  className={`flex-1 py-2 rounded-xl text-sm font-medium transition-colors ${
                    mode === m
                      ? 'bg-rose-500 text-white'
                      : 'bg-gray-100 text-gray-600'
                  }`}
                >
                  {m === 'normal' ? 'Normal' : 'Anónimo 🔒'}
                </button>
              ))}
            </div>
            <p className="text-xs text-gray-400 mt-1">
              {mode === 'anon'
                ? 'Tu identidad se revela solo cuando ambos hacen match.'
                : 'Perfil visible con tu información habitual.'}
            </p>
          </div>

          <div className="flex items-center justify-between">
            <div>
              <p className="text-sm text-gray-500">Trust Score</p>
              <p className="text-2xl font-bold text-rose-500">{trustScore}/100</p>
            </div>
            <div className="w-24 h-2 bg-gray-200 rounded-full overflow-hidden">
              <div
                className="h-full bg-gradient-to-r from-rose-400 to-rose-600 rounded-full transition-all"
                style={{ width: `${trustScore}%` }}
              />
            </div>
          </div>
        </div>

        <button
          onClick={handleLogout}
          className="w-full bg-gray-100 text-gray-600 font-medium py-3 rounded-xl hover:bg-gray-200 transition-colors"
        >
          Cerrar sesión
        </button>
      </main>

      <NavBar />
    </div>
  )
}
