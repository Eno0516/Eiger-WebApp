import { render, screen, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'

import type { QuestionDraft } from '../types'
import { QuestionsEditor } from './QuestionsEditor'

const existing: QuestionDraft[] = [
  { label: '一言コメント', kind: 'text', options: [], required: false },
  { label: 'レンタルの有無', kind: 'single_select', options: ['あり', 'なし'], required: true },
]

describe('QuestionsEditor', () => {
  it('設定済みの質問を、順に表示する', () => {
    render(<QuestionsEditor questions={existing} isSaving={false} onSave={vi.fn()} />)

    const rows = screen.getAllByRole('group', { name: /質問/ })
    expect(rows).toHaveLength(2)
    expect(within(rows[0]).getByLabelText('文言')).toHaveValue('一言コメント')
    expect(within(rows[1]).getByLabelText('選択肢(1 行に 1 つ)')).toHaveValue('あり\nなし')
    expect(within(rows[1]).getByLabelText('必須')).toBeChecked()
  })

  it('質問を追加して保存すると、その内容で onSave が呼ばれる', async () => {
    const onSave = vi.fn()
    render(<QuestionsEditor questions={[]} isSaving={false} onSave={onSave} />)

    await userEvent.click(screen.getByRole('button', { name: '質問を追加' }))
    await userEvent.type(screen.getByLabelText('文言'), '食べ物')
    await userEvent.selectOptions(screen.getByLabelText('種類'), 'multi_select')
    await userEvent.type(screen.getByLabelText('選択肢(1 行に 1 つ)'), '肉{enter}野菜{enter}{enter}魚')
    await userEvent.click(screen.getByLabelText('必須'))
    await userEvent.click(screen.getByRole('button', { name: '保存する' }))

    // 空行は取り除かれる
    expect(onSave).toHaveBeenCalledWith([{ label: '食べ物', kind: 'multi_select', options: ['肉', '野菜', '魚'], required: true }])
  })

  it('種類を自由入力に変えると、選択肢は送られない', async () => {
    const onSave = vi.fn()
    render(<QuestionsEditor questions={[existing[1]]} isSaving={false} onSave={onSave} />)

    await userEvent.selectOptions(screen.getByLabelText('種類'), 'text')
    await userEvent.click(screen.getByRole('button', { name: '保存する' }))

    expect(onSave).toHaveBeenCalledWith([{ label: 'レンタルの有無', kind: 'text', options: [], required: true }])
  })

  it('質問を削除して保存できる', async () => {
    const onSave = vi.fn()
    render(<QuestionsEditor questions={existing} isSaving={false} onSave={onSave} />)

    await userEvent.click(within(screen.getAllByRole('group', { name: /質問/ })[0]).getByRole('button', { name: '削除' }))
    await userEvent.click(screen.getByRole('button', { name: '保存する' }))

    expect(onSave).toHaveBeenCalledWith([existing[1]])
  })

  it('保存中はボタンを押せない。サーバーのエラーは表示される', () => {
    render(<QuestionsEditor questions={existing} isSaving={true} error="選択肢を入力してください" onSave={vi.fn()} />)

    expect(screen.getByRole('button', { name: '保存する' })).toBeDisabled()
    expect(screen.getByRole('alert')).toHaveTextContent('選択肢を入力してください')
  })
})
