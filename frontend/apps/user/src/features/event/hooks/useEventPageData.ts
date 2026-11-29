import { useQueryClient } from '@tanstack/react-query'
import {
  useListEvents,
  useGetMyEventParticipation,
  useListConfirmedMembers,
  useApplyEvent,
  getGetMyEventParticipationQueryKey,
} from '@eiger/gen'
import type { EventDetail, MyParticipantStatus, ConfirmedMember } from '../types'

export type EventPageData = {
  isLoading: boolean
  /** 該当イベントが見つからない場合は null */
  event: EventDetail | null
  myStatus: MyParticipantStatus
  confirmedMembers: ConfirmedMember[]
  /** 参加申請する。成功すると myStatus が再取得される */
  apply: () => void
  isApplying: boolean
}

// イベント詳細画面に必要なデータ取得・参加申請をまとめたフック。
export function useEventPageData(circleId: string, eventId: string): EventPageData {
  const queryClient = useQueryClient()

  const { data: events, isLoading: isEventsLoading } = useListEvents(circleId)
  const { data: myStatusData, isLoading: isStatusLoading } = useGetMyEventParticipation(eventId)
  const { data: confirmedData, isLoading: isConfirmedLoading } = useListConfirmedMembers(eventId)

  const applyEvent = useApplyEvent({
    mutation: {
      onSuccess: () => {
        if (eventId) {
          queryClient.invalidateQueries({ queryKey: getGetMyEventParticipationQueryKey(eventId) })
        }
      },
    },
  })

  const found = (events ?? []).find((e) => e.id === eventId)
  const event: EventDetail | null = found
    ? {
        id: found.id,
        circleId: found.circle_id,
        title: found.title,
        date: found.date.slice(0, 10),
        description: found.description,
        liffUrl: found.liff_url,
        lineGroupUrl: found.line_group_url,
        confirmedAt: found.confirmed_at ?? null,
      }
    : null

  const apply = () => {
    if (!eventId) return
    applyEvent.mutate({ id: eventId })
  }

  return {
    isLoading: isEventsLoading || isStatusLoading || isConfirmedLoading,
    event,
    myStatus: myStatusData?.status ?? 'none',
    confirmedMembers: (confirmedData ?? []).map((m) => ({ userId: m.user_id })),
    apply,
    isApplying: applyEvent.isPending,
  }
}
