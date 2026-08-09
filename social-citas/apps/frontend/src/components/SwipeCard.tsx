import { motion, useMotionValue, useTransform, PanInfo } from 'framer-motion'
import { Candidate } from '../store/appStore'

interface Props {
  candidate: Candidate
  gradient: string
  revealed: boolean
  pending: 'like' | 'nope' | null
  onSwipe: (direction: 'like' | 'nope') => void
}

const SWIPE_THRESHOLD = 80

export default function SwipeCard({ candidate, gradient, revealed, pending, onSwipe }: Props) {
  const x = useMotionValue(0)
  const rotate = useTransform(x, [-200, 0, 200], [-15, 0, 15])
  const likeOpacity = useTransform(x, [0, SWIPE_THRESHOLD], [0, 1])
  const nopeOpacity = useTransform(x, [-SWIPE_THRESHOLD, 0], [1, 0])

  function handleDragEnd(_: MouseEvent | TouchEvent | PointerEvent, info: PanInfo) {
    const velocityX = info.velocity.x
    const offsetX = info.offset.x

    // Fast swipe doesn't need to reach threshold
    if (Math.abs(velocityX) > 500 || offsetX > SWIPE_THRESHOLD) {
      onSwipe('like')
    } else if (Math.abs(velocityX) > 500 || offsetX < -SWIPE_THRESHOLD) {
      onSwipe('nope')
    }
  }

  const cardStyle = {
    x,
    rotate,
    cursor: 'grab',
  }

  const cardDragConstraints = {
    left: -500,
    right: 500,
  }

  return (
    <div className="relative select-none">
      {/* Stack — 2nd and 3rd cards (visual only) */}
      <div className="absolute inset-0 flex items-center justify-center pointer-events-none">
        <div
          className="w-full aspect-[3/4] rounded-3xl bg-bg-card border border-border-subtle"
          style={{ transform: 'scale(0.9) translateY(20px)', zIndex: 1 }}
        />
        <div
          className="absolute inset-0 flex items-center justify-center"
          style={{ transform: 'scale(0.95) translateY(10px)', zIndex: 2 }}
        >
          <div className="w-full aspect-[3/4] rounded-3xl bg-bg-card border border-border-subtle" />
        </div>
      </div>

      {/* Top card */}
      <motion.div
        className="relative z-10 w-full aspect-[3/4] rounded-3xl overflow-hidden bg-bg-card shadow-2xl"
        style={cardStyle}
        drag="x"
        dragConstraints={cardDragConstraints}
        dragElastic={0.9}
        onDragEnd={handleDragEnd}
        whileTap={{ cursor: 'grabbing' }}
        animate={pending ? { scale: 0.95, opacity: 0.8 } : { scale: 1, opacity: 1 }}
        transition={{ type: 'spring', stiffness: 300, damping: 30 }}
      >
        {/* Gradient background */}
        <div
          className={`absolute inset-0 bg-gradient-to-br ${gradient}`}
        />

        {/* Dark overlay at bottom */}
        <div className="absolute inset-0 bg-gradient-to-t from-black/80 via-black/20 to-transparent" />

        {/* Card content */}
        <div className="relative z-10 h-full flex flex-col justify-end p-6">
          {/* Mode badge — top right */}
          <div className="absolute top-4 right-4">
            <span className="bg-violet-500/80 text-white text-xs font-semibold px-3 py-1 rounded-full backdrop-blur-sm">
              Anónimo
            </span>
          </div>

          {/* Trust score badge — top left */}
          <div className="absolute top-4 left-4">
            <span className="bg-emerald-500/80 text-white text-xs font-semibold px-3 py-1 rounded-full backdrop-blur-sm">
              ★ 87
            </span>
          </div>

          {/* Like/Nope indicators */}
          <motion.div
            className="absolute top-6 left-6 border-4 border-rose-500 rounded-xl px-4 py-2"
            style={{ opacity: likeOpacity }}
          >
            <span className="font-black text-2xl text-rose-500">LIKE</span>
          </motion.div>

          <motion.div
            className="absolute top-6 right-6 border-4 border-red-500 rounded-xl px-4 py-2"
            style={{ opacity: nopeOpacity }}
          >
            <span className="font-black text-2xl text-red-500">NOPE</span>
          </motion.div>

          {/* User info */}
          {revealed ? (
            <div className="space-y-1">
              <h2 className="text-2xl font-black text-white">
                {candidate.name}, {candidate.age}
              </h2>
              <p className="text-white/80 text-sm font-medium leading-relaxed">
                {candidate.bio}
              </p>
            </div>
          ) : (
            <div className="text-center">
              <p className="text-white/60 text-sm font-medium">Deslizá para descubrir</p>
            </div>
          )}
        </div>
      </motion.div>

      {/* Action buttons */}
      <div className="flex justify-center gap-8 mt-6">
        <button
          onClick={() => onSwipe('nope')}
          className="w-16 h-16 rounded-full bg-bg-card border-2 border-red-500 shadow-lg flex items-center justify-center text-red-500 text-2xl hover:scale-110 active:scale-95 transition-transform"
        >
          ✕
        </button>
        <button
          onClick={() => onSwipe('like')}
          className="w-16 h-16 rounded-full bg-gradient-to-br from-rose-500 to-rose-600 shadow-lg shadow-rose-500/30 flex items-center justify-center text-white text-2xl hover:scale-110 active:scale-95 transition-transform"
        >
          ♥
        </button>
      </div>
    </div>
  )
}
