import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { renderHook } from '@testing-library/react'
import { describe, it, expect, vi, beforeEach } from 'vitest'
import type { ReactNode } from 'react'
import { useEventParticipants } from './useEventParticipants'

const {
  mockUseListEventParticipants,
  mockUseListEvents,
  mockUseUpdateParticipantStatus,
  mockUseBulkUpdateParticipants,
  mockUseConfirmEvent,
  mockGetListEventParticipantsQueryKey,
  mockGetListEventsQueryKey,
  mockUpdateMutate,
  mockBulkMutate,
  mockConfirmMutate,
} = vi.hoisted(() => ({
  mockUseListEventParticipants: vi.fn(),
  mockUseListEvents: vi.fn(),
  mockUseUpdateParticipantStatus: vi.fn(),
  mockUseBulkUpdateParticipants: vi.fn(),
  mockUseConfirmEvent: vi.fn(),
  mockGetListEventParticipantsQueryKey: vi.fn(),
  mockGetListEventsQueryKey: vi.fn(),
  mockUpdateMutate: vi.fn(),
  mockBulkMutate: vi.fn(),
  mockConfirmMutate: vi.fn(),
}))

type HookState = {
  participants:
    | Array<{ event_id: string; user_id: string; status: 'applied' | 'confirmed' | 'rejected'; created_at: string }>
    | undefined
  events: Array<{ id: string; confirmed_at: string | null }> | undefined
  isLoading: boolean
}

let state: HookState
let confirmOptions: { mutation?: { onSuccess?: () => void } } | undefined

vi.mock('@eiger/gen', () => ({
  useListEventParticipants: (eventId: string) => mockUseListEventParticipants(eventId),
  useListEvents: (circleId: string) => mockUseListEvents(circleId),
  useUpdateParticipantStatus: (options: { mutation?: { onSuccess?: () => void } }) =>
    mockUseUpdateParticipantStatus(options),
  useBulkUpdateParticipants: (options: { mutation?: { onSuccess?: () => void } }) =>
    mockUseBulkUpdateParticipants(options),
  useConfirmEvent: (options: { mutation?: { onSuccess?: () => void } }) => mockUseConfirmEvent(options),
  getListEventParticipantsQueryKey: (eventId: string) => mockGetListEventParticipantsQueryKey(eventId),
  getListEventsQueryKey: (circleId: string) => mockGetListEventsQueryKey(circleId),
}))

function createWrapper(queryClient: QueryClient) {
  return function Wrapper({ children }: { children: ReactNode }) {
    return <QueryClientProvider client={queryClient}>{children}</QueryClientProvider>
  }
}

describe('useEventParticipants', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    state = {
      participants: [
        { event_id: 'event-1', user_id: 'u1', status: 'applied', created_at: '2026-04-01T00:00:00Z' },
      ],
      events: [{ id: 'event-1', confirmed_at: null }],
      isLoading: false,
    }

    mockUseListEventParticipants.mockImplementation(() => ({
      data: state.participants,
      isLoading: state.isLoading,
    }))
    mockUseListEvents.mockImplementation(() => ({ data: state.events }))
    mockUseUpdateParticipantStatus.mockImplementation(() => ({ mutate: mockUpdateMutate }))
    mockUseBulkUpdateParticipants.mockImplementation(() => ({ mutate: mockBulkMutate }))
    mockUseConfirmEvent.mockImplementation((options) => {
      confirmOptions = options
      return { mutate: mockConfirmMutate }
    })
    mockGetListEventParticipantsQueryKey.mockImplementation((eventId: string) => ['participants', eventId])
    mockGetListEventsQueryKey.mockImplementation((circleId: string) => ['events', circleId])
  })

  describe('正常系', () => {
    it('イベント ID を渡して参加者一覧を取得する', () => {
      // Arrange
      const queryClient = new QueryClient()

      // Act
      renderHook(() => useEventParticipants('circle-1', 'event-1'), { wrapper: createWrapper(queryClient) })

      // Assert
      expect(mockUseListEventParticipants).toHaveBeenCalledWith('event-1')
    })

    it('サークル ID を渡してイベント一覧を取得する', () => {
      // Arrange
      const queryClient = new QueryClient()

      // Act
      renderHook(() => useEventParticipants('circle-1', 'event-1'), { wrapper: createWrapper(queryClient) })

      // Assert
      expect(mockUseListEvents).toHaveBeenCalledWith('circle-1')
    })

    it('API の参加者を EventParticipant[] に変換して返す', () => {
      // Arrange
      const queryClient = new QueryClient()

      // Act
      const { result } = renderHook(() => useEventParticipants('circle-1', 'event-1'), {
        wrapper: createWrapper(queryClient),
      })

      // Assert
      expect(result.current.participants).toEqual([
        { eventId: 'event-1', userId: 'u1', status: 'applied', joinedAt: '2026-04-01T00:00:00Z' },
      ])
    })

    it('イベントに confirmed_at があるとき isConfirmed が true になる', () => {
      // Arrange
      state.events = [{ id: 'event-1', confirmed_at: '2026-04-10T00:00:00Z' }]
      const queryClient = new QueryClient()

      // Act
      const { result } = renderHook(() => useEventParticipants('circle-1', 'event-1'), {
        wrapper: createWrapper(queryClient),
      })

      // Assert
      expect(result.current.isConfirmed).toBe(true)
    })

    it('changeStatus で eventId・userId・status を付けて mutate する', () => {
      // Arrange
      const queryClient = new QueryClient()
      const { result } = renderHook(() => useEventParticipants('circle-1', 'event-1'), {
        wrapper: createWrapper(queryClient),
      })

      // Act
      result.current.changeStatus('u1', 'confirmed')

      // Assert
      expect(mockUpdateMutate).toHaveBeenCalledWith({
        id: 'event-1',
        userId: 'u1',
        data: { status: 'confirmed' },
      })
    })

    it('bulkUpdate で入力を snake_case に変換して mutate する', () => {
      // Arrange
      const queryClient = new QueryClient()
      const { result } = renderHook(() => useEventParticipants('circle-1', 'event-1'), {
        wrapper: createWrapper(queryClient),
      })

      // Act
      result.current.bulkUpdate([
        { userId: 'u1', status: 'confirmed' },
        { userId: 'u2', status: 'rejected' },
      ])

      // Assert
      expect(mockBulkMutate).toHaveBeenCalledWith({
        id: 'event-1',
        data: {
          participants: [
            { user_id: 'u1', status: 'confirmed' },
            { user_id: 'u2', status: 'rejected' },
          ],
        },
      })
    })

    // TODO(Copilot): useUpdateParticipantStatus / useBulkUpdateParticipants に渡された options を
    //   beforeEach で保持し（confirmOptions と同じ方法）、onSuccess を呼んで検証する
    it.todo('ステータス変更成功時に参加者一覧のクエリを無効化する', () => {
      // Arrange
      // Act
      // Assert
    })

    it.todo('一括更新成功時に参加者一覧のクエリを無効化する', () => {
      // Arrange
      // Act
      // Assert
    })

    it('confirm 成功時に参加者一覧のクエリを無効化する', () => {
      // Arrange
      mockConfirmMutate.mockImplementation(() => {
        confirmOptions?.mutation?.onSuccess?.()
      })
      const queryClient = new QueryClient()
      const invalidateSpy = vi.spyOn(queryClient, 'invalidateQueries')
      const { result } = renderHook(() => useEventParticipants('circle-1', 'event-1'), {
        wrapper: createWrapper(queryClient),
      })

      // Act
      result.current.confirm()

      // Assert
      expect(invalidateSpy).toHaveBeenCalledWith({ queryKey: ['participants', 'event-1'] })
    })

    it('confirm 成功時にイベント一覧のクエリを無効化する', () => {
      // Arrange
      mockConfirmMutate.mockImplementation(() => {
        confirmOptions?.mutation?.onSuccess?.()
      })
      const queryClient = new QueryClient()
      const invalidateSpy = vi.spyOn(queryClient, 'invalidateQueries')
      const { result } = renderHook(() => useEventParticipants('circle-1', 'event-1'), {
        wrapper: createWrapper(queryClient),
      })

      // Act
      result.current.confirm()

      // Assert
      expect(invalidateSpy).toHaveBeenCalledWith({ queryKey: ['events', 'circle-1'] })
    })
  })

  describe('異常系', () => {
    it('eventId が空のとき changeStatus しても mutate は呼ばれない', () => {
      // Arrange
      const queryClient = new QueryClient()
      const { result } = renderHook(() => useEventParticipants('circle-1', ''), {
        wrapper: createWrapper(queryClient),
      })

      // Act
      result.current.changeStatus('u1', 'confirmed')

      // Assert
      expect(mockUpdateMutate).not.toHaveBeenCalled()
    })

    it('eventId が空のとき bulkUpdate しても mutate は呼ばれない', () => {
      // Arrange
      const queryClient = new QueryClient()
      const { result } = renderHook(() => useEventParticipants('circle-1', ''), {
        wrapper: createWrapper(queryClient),
      })

      // Act
      result.current.bulkUpdate([{ userId: 'u1', status: 'confirmed' }])

      // Assert
      expect(mockBulkMutate).not.toHaveBeenCalled()
    })

    it('eventId が空のとき confirm しても mutate は呼ばれない', () => {
      // Arrange
      const queryClient = new QueryClient()
      const { result } = renderHook(() => useEventParticipants('circle-1', ''), {
        wrapper: createWrapper(queryClient),
      })

      // Act
      result.current.confirm()

      // Assert
      expect(mockConfirmMutate).not.toHaveBeenCalled()
    })
  })
})
