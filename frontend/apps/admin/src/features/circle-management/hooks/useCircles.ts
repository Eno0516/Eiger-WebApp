import { useQueryClient } from '@tanstack/react-query'
import { useListCircles, useCreateCircle, getListCirclesQueryKey } from '@eiger/gen'
import type { Circle, CreateCircleInput } from '../types'

type CreateOptions = {
  /** 作成成功時に呼ばれる（フォームを閉じるなど画面側の処理用） */
  onSuccess?: () => void
}

// サークル一覧の取得とサークル作成をまとめたフック。
export function useCircles() {
  const queryClient = useQueryClient()
  const { data, isLoading } = useListCircles()

  const create = useCreateCircle({
    mutation: {
      onSuccess: () => {
        queryClient.invalidateQueries({ queryKey: getListCirclesQueryKey() })
      },
    },
  })

  const circles: Circle[] = (data ?? []).map((circle) => ({
    id: circle.id,
    name: circle.name,
    description: circle.description,
    applicationFormUrl: circle.application_form_url,
    createdAt: circle.created_at,
    updatedAt: circle.updated_at,
  }))

  const createCircle = (input: CreateCircleInput, options?: CreateOptions) => {
    create.mutate(
      {
        data: {
          name: input.name,
          description: input.description,
          application_form_url: input.applicationFormUrl,
          spreadsheet_id: input.spreadsheetId,
        },
      },
      { onSuccess: () => options?.onSuccess?.() },
    )
  }

  return { circles, isLoading, createCircle, isCreating: create.isPending }
}
