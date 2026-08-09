import { useState, useRef } from 'react'
import { Candidate } from '../store/appStore'

interface Props {
  candidate: Candidate
  gradient: string
  revealed: boolean
  pending: 'like' | 'nope' | null
  onSwipe: (direction: 'like' | 'nope') => void
}

export default function SwipeCard({ candidate, gradient, revealed, pending, onSwipe }: Props) {
  const [dragX, setDragX] = useState(0)
  const [dragging, setDragging] = useState(false)
  const startX = useRef(0)

  function handlePointerDown(e: React.PointerEvent) {
    setDragging(true)
    startX.current = e.clientX
    ;(e.target as HTMLElement).setPointerCapture(e.pointerId)
  }

  function handlePointerMove(e: React.PointerEvent) {
    if (!dragging) return
    setDragX(e.clientX - startX.current)
  }

  function handlePointerUp() {
    setDragging(false)
    if (dragX > 80) {
      onSwipe('like')
    } else if (dragX < -80) {
      onSwipe('nope')
    }
    setDragX(0)
  }

  const rotation = dragX / 20
  const opacity = 1 - Math.abs(dragX) / 200

  return (
    <div className="relative select-none">
      <div
        className={`w-full aspect-[3/4] rounded-3xl bg-gradient-to-br ${gradient} shadow-2xl flex flex-col items-center justify-center p-8 transition-transform ${pending ? 'scale-95 opacity-80' : ''}`}
        style={{
          transform: `translateX(${dragX}px) rotate(${rotation}deg)`,
          opacity: pending ? 0.7 : opacity,
          transition: dragging ? 'none' : 'all 0.4s ease',
        }}
        onPointerDown={handlePointerDown}
        onPointerMove={handlePointerMove}
        onPointerUp={handlePointerUp}
      >
        <div className="text-center space-y-4">
          <div className="text-8xl font-black text-white/20 select-none">
            ?
          </div>
          {revealed ? (
            <>
              <p className="text-3xl font-bold text-white">{candidate.name}</p>
              <p className="text-white/80 text-sm">{candidate.age} años</p>
              <p className="text-white/70 text-sm max-w-[200px] mx-auto">{candidate.bio}</p>
            </>
          ) : (
            <p className="text-white/60 text-sm">Deslizá para descubrir</p>
          )}
        </div>

        {pending === 'like' && (
          <div className="absolute top-6 right-6 bg-green-500 text-white font-black text-2xl px-4 py-2 rounded-xl rotate-12">
            LIKE
          </div>
        )}
        {pending === 'nope' && (
          <div className="absolute top-6 left-6 bg-red-500 text-white font-black text-2xl px-4 py-2 rounded-xl -rotate-12">
            NOPE
          </div>
        )}
      </div>

      <div className="flex justify-center gap-6 mt-6">
        <button
          onClick={() => onSwipe('nope')}
          className="w-16 h-16 rounded-full bg-white shadow-lg flex items-center justify-center text-red-500 text-2xl hover:scale-110 transition-transform"
        >
          ✕
        </button>
        <button
          onClick={() => onSwipe('like')}
          className="w-16 h-16 rounded-full bg-rose-500 shadow-lg flex items-center justify-center text-white text-2xl hover:scale-110 transition-transform"
        >
          ♥
        </button>
      </div>
    </div>
  )
}
