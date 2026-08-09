import { useEffect, useRef, useState } from 'react'
import { useParams, useNavigate } from 'react-router-dom'
import { motion } from 'framer-motion'
import { useAuthStore } from '../store/authStore'
import { useAppStore } from '../store/appStore'

interface BackendMessage {
  id: number
  chat_id: number
  sender_id: number
  content: string
  read: boolean
  created_at: string
}

// Typing indicator dots
function TypingDots() {
  return (
    <div className="flex items-center gap-1 px-4 py-3 bg-bg-card rounded-2xl rounded-bl-md w-fit max-w-[75%]">
      {[0, 1, 2].map((i) => (
        <motion.div
          key={i}
          className="w-1.5 h-1.5 bg-text-muted rounded-full"
          animate={{ y: [-5, 0, -5], opacity: [0.5, 1, 0.5] }}
          transition={{
            duration: 1,
            ease: 'easeInOut',
            repeat: Infinity,
            delay: i * 0.15,
          }}
        />
      ))}
    </div>
  )
}

export default function ChatPage() {
  const navigate = useNavigate()
  const { matchId } = useParams<{ matchId: string }>()
  const { userId } = useAuthStore()
  const { matches, updateLastMessage } = useAppStore()
  const [messages, setMessages] = useState<BackendMessage[]>([])
  const [input, setInput] = useState('')
  const [sending, setSending] = useState(false)
  const [partnerName, setPartnerName] = useState('Chat')
  const bottomRef = useRef<HTMLDivElement>(null)

  const match = matches.find((m) => m.id === matchId)

  function scrollToBottom() {
    bottomRef.current?.scrollIntoView({ behavior: 'smooth' })
  }

  useEffect(() => {
    if (match) setPartnerName(match.name)
  }, [match])

  useEffect(() => {
    if (!matchId) return
    async function fetchMessages() {
      try {
        const chatRes = await fetch(`/api/v1/chats/${matchId}`)
        if (!chatRes.ok) return

        const res = await fetch(`/api/v1/chats/${matchId}/messages`)
        if (res.ok) {
          const data: BackendMessage[] = await res.json()
          setMessages(data)
        }
      } catch {
        // ignore
      }
    }
    fetchMessages()
    const interval = setInterval(fetchMessages, 5000)
    return () => clearInterval(interval)
  }, [matchId])

  useEffect(() => {
    scrollToBottom()
  }, [messages])

  async function handleSend(e: React.FormEvent) {
    e.preventDefault()
    if (!input.trim() || sending || !matchId || !userId) return
    setSending(true)
    try {
      const chatRes = await fetch(`/api/v1/chats/${matchId}`)
      if (!chatRes.ok) return
      const chat = await chatRes.json()

      const res = await fetch(`/api/v1/chats/${matchId}/messages`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({
          chat_id: chat.id,
          sender_id: Number(userId),
          content: input,
        }),
      })
      if (res.ok) {
        const data: BackendMessage = await res.json()
        setMessages((prev) => [...prev, data])
        updateLastMessage(matchId, input)
        setInput('')
      }
    } catch {
      // ignore
    } finally {
      setSending(false)
    }
  }

  return (
    <div className="min-h-screen bg-bg-base flex flex-col">
      {/* Header */}
      <header className="fixed top-0 left-0 right-0 z-40 bg-bg-base/95 backdrop-blur-sm border-b border-border-subtle">
        <div className="flex items-center h-14 px-4 max-w-lg mx-auto gap-3">
          <button
            onClick={() => navigate(-1)}
            className="text-text-secondary hover:text-text-primary transition-colors text-xl"
          >
            ←
          </button>
          <div className="flex-1">
            <h1 className="text-base font-semibold text-text-primary truncate">{partnerName}</h1>
          </div>
          <button className="text-text-secondary hover:text-text-primary transition-colors">
            ⋮
          </button>
        </div>
      </header>

      {/* Messages */}
      <main className="flex-1 overflow-y-auto pt-14 pb-24 px-4 space-y-2">
        {messages.length === 0 && (
          <p className="text-center text-text-muted text-sm mt-10">
            Escribí algo para empezar la conversación
          </p>
        )}
        {messages.map((msg, i) => {
          const isMe = String(msg.sender_id) === userId
          const showTimestamp =
            i === 0 ||
            new Date(msg.created_at).getTime() -
              new Date(messages[i - 1].created_at).getTime() >
              5 * 60 * 1000

          return (
            <motion.div
              key={msg.id}
              initial={{ opacity: 0, y: 10 }}
              animate={{ opacity: 1, y: 0 }}
              transition={{ duration: 0.15 }}
              className={`flex ${isMe ? 'justify-end' : 'justify-start'}`}
            >
              <div className="max-w-[75%]">
                {/* Timestamp separator */}
                {showTimestamp && (
                  <p className="text-text-muted text-xs text-center my-2">
                    {new Date(msg.created_at).toLocaleTimeString([], {
                      hour: '2-digit',
                      minute: '2-digit',
                    })}
                  </p>
                )}

                {/* Bubble */}
                <div
                  className={`px-4 py-3 text-sm ${
                    isMe
                      ? 'bg-rose-500 text-white rounded-2xl rounded-br-md'
                      : 'bg-bg-card text-text-primary rounded-2xl rounded-bl-md border border-border-subtle'
                  }`}
                >
                  <p className="leading-relaxed">{msg.content}</p>
                </div>

                {/* Read receipt */}
                <div
                  className={`flex items-center gap-1 mt-0.5 text-xs ${
                    isMe ? 'justify-end' : 'justify-start'
                  }`}
                >
                  {isMe && (
                    <span className={msg.read ? 'text-blue-400' : 'text-text-muted'}>
                      {msg.read ? '✓✓' : '✓'}
                    </span>
                  )}
                </div>
              </div>
            </motion.div>
          )
        })}

        {/* Typing indicator placeholder */}
        <div className="flex justify-start">
          <TypingDots />
        </div>

        <div ref={bottomRef} />
      </main>

      {/* Input */}
      <form
        onSubmit={handleSend}
        className="fixed bottom-0 left-0 right-0 z-40 bg-bg-base/95 backdrop-blur-sm border-t border-border-subtle pb-safe"
      >
        <div className="flex items-center gap-3 px-4 py-3 max-w-lg mx-auto">
          <button
            type="button"
            className="text-text-muted hover:text-text-secondary transition-colors flex-shrink-0"
          >
            📎
          </button>
          <input
            type="text"
            value={input}
            onChange={(e) => setInput(e.target.value)}
            className="flex-1 h-11 bg-bg-card border border-border-subtle rounded-full px-4 text-sm text-text-primary placeholder-text-muted focus:outline-none focus:ring-2 focus:ring-rose-500/30 transition-all"
            placeholder="Escribí un mensaje..."
            disabled={sending}
          />
          <motion.button
            type="submit"
            disabled={!input.trim() || sending}
            className="w-11 h-11 bg-rose-500 rounded-full flex items-center justify-center text-white flex-shrink-0 disabled:opacity-40"
            whileTap={{ scale: 0.95 }}
          >
            <span className="text-lg">➤</span>
          </motion.button>
        </div>
      </form>
    </div>
  )
}
