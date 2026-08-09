import { Link } from 'react-router-dom'

export default function LandingPage() {
  return (
    <div className="min-h-screen bg-gradient-to-br from-pink-400 via-rose-400 to-red-500 flex flex-col items-center justify-center p-6">
      <div className="text-center max-w-md">
        <h1 className="text-5xl font-bold text-white mb-4">Social Citas</h1>
        <p className="text-white/90 text-lg mb-10">
          Descubrí personas cerca de vos. Sin preconceptos, sin perfiles expuestos.
          Solo vos y la conexión real.
        </p>
        <div className="space-y-4">
          <Link
            to="/register"
            className="block w-full bg-white text-rose-600 font-semibold py-4 rounded-2xl shadow-lg hover:bg-rose-50 transition-colors"
          >
            Crear cuenta
          </Link>
          <Link
            to="/login"
            className="block w-full bg-rose-600/80 text-white font-semibold py-4 rounded-2xl shadow-lg hover:bg-rose-600 transition-colors border-2 border-white/30"
          >
            Ya tengo cuenta
          </Link>
        </div>
        <p className="mt-8 text-white/70 text-sm">
          Blind dates. Conexiones reales.
        </p>
      </div>
    </div>
  )
}
