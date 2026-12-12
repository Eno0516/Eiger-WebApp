import { renderHook, waitFor } from '@testing-library/react'
import { describe, it, expect, vi, beforeEach } from 'vitest'
import { useRequireRegistration } from './useRequireRegistration'

const { mockGetUserById } = vi.hoisted(() => ({ mockGetUserById: vi.fn() }))

vi.mock('@eiger/gen', () => ({ getUserById: mockGetUserById }))
vi.mock('@eiger/shared/hooks', () => ({
  useAuth: () => ({ user: { userId: 'user-1', isSystemAdmin: false } }),
}))

describe('useRequireRegistration', () => {
  beforeEach(() => {
    vi.clearAllMocks()
  })

  it('初期登録がまだなら、onUnregistered を呼ぶ（登録を促す）', async () => {
    // Arrange
    mockGetUserById.mockResolvedValue({ id: 'user-1', is_registered: false })
    const onUnregistered = vi.fn()

    // Act
    renderHook(() => useRequireRegistration({ onUnregistered }))

    // Assert
    await waitFor(() => expect(onUnregistered).toHaveBeenCalledTimes(1))
  })

  it('登録済みなら、何もしない', async () => {
    // Arrange
    mockGetUserById.mockResolvedValue({ id: 'user-1', is_registered: true })
    const onUnregistered = vi.fn()

    // Act
    renderHook(() => useRequireRegistration({ onUnregistered }))

    // Assert
    await waitFor(() => expect(mockGetUserById).toHaveBeenCalledWith('user-1'))
    expect(onUnregistered).not.toHaveBeenCalled()
  })

  it('確認に失敗したときは、何もしない（サーバー側の判定に任せる）', async () => {
    // Arrange
    mockGetUserById.mockRejectedValue(new Error('network'))
    const onUnregistered = vi.fn()

    // Act
    renderHook(() => useRequireRegistration({ onUnregistered }))

    // Assert
    await waitFor(() => expect(mockGetUserById).toHaveBeenCalled())
    expect(onUnregistered).not.toHaveBeenCalled()
  })
})
