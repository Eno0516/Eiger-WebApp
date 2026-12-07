import { useQueryClient } from '@tanstack/react-query'
import { useListEvents, useCreateEvent, getListEventsQueryKey } from '@eiger/gen'
import type { Event, CreateEventInput } from '../types'

type CreateOptions = {
  /** 作成成功時に呼ばれる（フォームを閉じるなど画面側の処理用） */
  onSuccess?: () => void
}

// サークル内のイベント一覧の取得とイベント作成をまとめたフック。
export function useEvents(circleId: string) {
  const queryClient = useQueryClient()
  const { data, isLoading } = useListEvents(circleId)

  const create = useCreateEvent({
    mutation: {
      onSuccess: () => {
        if (circleId) {
          queryClient.invalidateQueries({ queryKey: getListEventsQueryKey(circleId) })
        }
      },
    },
  })

  const events: Event[] = (data ?? []).map((event) => ({
    id: event.id,
    circleId: event.circle_id,
    title: event.title,
    date: event.date.slice(0, 10),
    description: event.description,
    formId: event.form_id ?? null,
    liffUrl: event.liff_url,
    lineGroupUrl: event.line_group_url,
    confirmedAt: event.confirmed_at ?? null,
    createdAt: event.created_at,
  }))

  const createEvent = (input: CreateEventInput, options?: CreateOptions) => {
    if (!circleId) return
    create.mutate(
      {
        circleId,
        data: {
          title: input.title,
          date: `${input.date}T00:00:00Z`,
          description: input.description,
          form_id: input.formId,
          liff_url: input.liffUrl,
          line_group_url: input.lineGroupUrl,
        },
      },
      { onSuccess: () => options?.onSuccess?.() },
    )
  }

  return { events, isLoading, createEvent, isCreating: create.isPending }
}
