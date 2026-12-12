import { useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { useUpdateNickname } from '../hooks/useUpdateNickname'
import { DISPLAY_NAME_HELP, DISPLAY_NAME_MAX_LENGTH } from '../utils/displayName'

export function NicknameForm() {
  const navigate = useNavigate()
  const [nickname, setNickname] = useState('')
  const { submit, isSubmitting } = useUpdateNickname()

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault()
    submit(nickname, { onSuccess: (userId) => navigate(`/user_home/${userId}`) })
  }

  return (
    <form onSubmit={handleSubmit}>
      <label htmlFor="nickname">ニックネーム</label>
      <input
        id="nickname"
        type="text"
        value={nickname}
        onChange={(e) => setNickname(e.target.value)}
        placeholder="あだ名を入力"
        maxLength={DISPLAY_NAME_MAX_LENGTH}
        aria-describedby="nickname-help"
      />
      <small id="nickname-help">{DISPLAY_NAME_HELP}</small>
      <button type="submit" disabled={isSubmitting}>
        {isSubmitting ? '送信中...' : '登録する'}
      </button>
    </form>
  )
}
