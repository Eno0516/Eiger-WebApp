// NOTE: このファイルは Unit テスト用。NicknameForm の詳細実装が入ったら各ロジックのテストを追加する。
// 現時点では実装が TODO のため空。

import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, it, expect, vi, beforeEach } from 'vitest'
import { AppError } from '@eiger/shared/errors'
import { NicknameForm } from './NicknameForm'

// vi.hoisted() でモック変数をホイスト（vi.mock ファクトリより先に評価される）
const { mockNavigate, mockUpdateDisplayName, mockNotifyError } = vi.hoisted(() => ({
  mockNavigate: vi.fn(),
  mockUpdateDisplayName: vi.fn(),
  mockNotifyError: vi.fn(),
}))

// react-router-dom の useNavigate をモック
vi.mock('react-router-dom', () => ({
  useNavigate: () => mockNavigate,
}))

// useUpdateDisplayName をモック
vi.mock('@eiger/gen', () => ({
  useUpdateDisplayName: () => ({
    mutate: mockUpdateDisplayName,
    isPending: false,
  }),
}))

// useAuth をモック
vi.mock('@eiger/shared/hooks', () => ({
  useAuth: () => ({
    user: { userId: 'user-123', isSystemAdmin: false },
  }),
}))

// useErrorNotification をモック（AppError は実物を使う）
vi.mock('@eiger/shared/errors', async (importOriginal) => {
  const actual = await importOriginal<typeof import('@eiger/shared/errors')>()
  return {
    ...actual,
    useErrorNotification: () => ({ notifyError: mockNotifyError }),
  }
})

describe('NicknameForm', () => {
  beforeEach(() => {
    vi.clearAllMocks()
  })

  describe('正常系', () => {
    it('ニックネームを入力して送信すると mutate が正しい引数で呼ばれる', async () => {
      // Arrange
      render(<NicknameForm />)
      await userEvent.type(screen.getByLabelText('ニックネーム'), 'てすと')

      // Act
      await userEvent.click(screen.getByRole('button', { name: '登録する' }))

      // Assert
      expect(mockUpdateDisplayName).toHaveBeenCalledWith(
        { id: 'user-123', data: { display_name: 'てすと' } },
        expect.objectContaining({ onSuccess: expect.any(Function), onError: expect.any(Function) }),
      )
    })

    it('送信成功後に /user_home/:userId にリダイレクトする', async () => {
      // Arrange
      mockUpdateDisplayName.mockImplementation((_vars: unknown, options: { onSuccess?: () => void }) => {
        options?.onSuccess?.()
      })
      render(<NicknameForm />)
      await userEvent.type(screen.getByLabelText('ニックネーム'), 'てすと')

      // Act
      await userEvent.click(screen.getByRole('button', { name: '登録する' }))

      // Assert
      expect(mockNavigate).toHaveBeenCalledWith('/user_home/user-123')
    })
  })

  describe('異常系', () => {
    it('送信失敗時に notifyError が呼ばれる', async () => {
      // Arrange
      const error = new AppError('更新失敗', { status: 500 })
      mockUpdateDisplayName.mockImplementation((_vars: unknown, options: { onError?: (e: unknown) => void }) => {
        options?.onError?.(error)
      })
      render(<NicknameForm />)
      await userEvent.type(screen.getByLabelText('ニックネーム'), 'てすと')

      // Act
      await userEvent.click(screen.getByRole('button', { name: '登録する' }))

      // Assert
      expect(mockNotifyError).toHaveBeenCalledWith(error)
    })

    it('入力欄の下に、本名を入れずあだ名を入れる旨の説明を表示する', () => {
      render(<NicknameForm />)

      expect(screen.getByText('本名は入れず、あだ名を入れてください（ひらがな6文字以内）')).toBeTruthy()
    })

    it('ひらがな以外のニックネームで送信したとき API を呼ばない', async () => {
      render(<NicknameForm />)
      await userEvent.type(screen.getByLabelText('ニックネーム'), '山田')

      await userEvent.click(screen.getByRole('button', { name: '登録する' }))

      expect(mockUpdateDisplayName).not.toHaveBeenCalled()
    })

    it('空のニックネームで送信したとき API を呼ばない', async () => {
      // Arrange
      render(<NicknameForm />)

      // Act
      await userEvent.click(screen.getByRole('button', { name: '登録する' }))

      // Assert
      expect(mockUpdateDisplayName).not.toHaveBeenCalled()
    })
  })
})
