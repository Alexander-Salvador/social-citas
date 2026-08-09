import { describe, it, expect, beforeEach } from 'vitest'
import { useAppStore } from '../store/appStore'

describe('appStore', () => {
  beforeEach(() => {
    useAppStore.setState({
      candidates: [],
      matches: [],
      swipes: {},
      currentIndex: 0,
    })
  })

  it('initial state is empty', () => {
    const state = useAppStore.getState()
    expect(state.candidates).toEqual([])
    expect(state.matches).toEqual([])
    expect(state.swipes).toEqual({})
    expect(state.currentIndex).toBe(0)
  })

  it('setCandidates replaces candidates', () => {
    const { setCandidates } = useAppStore.getState()
    const candidates = [
      { id: '1', name: 'Ana', age: 25, bio: 'Hola', avatarSeed: '1' },
      { id: '2', name: 'Luis', age: 30, bio: 'Hey', avatarSeed: '2' },
    ]
    setCandidates(candidates)
    expect(useAppStore.getState().candidates).toEqual(candidates)
  })

  it('setMatches replaces matches', () => {
    const { setMatches } = useAppStore.getState()
    const matches = [
      { id: '1', name: 'Ana', avatarSeed: '1', unreadCount: 2 },
    ]
    setMatches(matches)
    expect(useAppStore.getState().matches).toEqual(matches)
  })

  it('addSwipe records swipe direction', () => {
    const { addSwipe } = useAppStore.getState()
    addSwipe('3', 'like')
    addSwipe('5', 'nope')
    expect(useAppStore.getState().swipes).toEqual({ '3': 'like', '5': 'nope' })
  })

  it('addMatch deduplicates matches', () => {
    const { setMatches, addMatch } = useAppStore.getState()
    setMatches([{ id: '1', name: 'Ana', avatarSeed: '1', unreadCount: 0 }])
    addMatch({ id: '1', name: 'Ana Updated', avatarSeed: '1', unreadCount: 3 })
    const matches = useAppStore.getState().matches
    expect(matches).toHaveLength(1)
    expect(matches[0].name).toBe('Ana Updated')
    expect(matches[0].unreadCount).toBe(3)
  })

  it('nextCandidate increments currentIndex', () => {
    const { nextCandidate } = useAppStore.getState()
    nextCandidate()
    expect(useAppStore.getState().currentIndex).toBe(1)
  })

  it('markMatchRead resets unreadCount', () => {
    const { setMatches, markMatchRead } = useAppStore.getState()
    setMatches([{ id: '1', name: 'Ana', avatarSeed: '1', unreadCount: 5 }])
    markMatchRead('1')
    expect(useAppStore.getState().matches[0].unreadCount).toBe(0)
  })

  it('updateLastMessage updates lastMessage', () => {
    const { setMatches, updateLastMessage } = useAppStore.getState()
    setMatches([{ id: '1', name: 'Ana', avatarSeed: '1', unreadCount: 0 }])
    updateLastMessage('1', '¡Hola Ana!')
    expect(useAppStore.getState().matches[0].lastMessage).toBe('¡Hola Ana!')
  })
})
