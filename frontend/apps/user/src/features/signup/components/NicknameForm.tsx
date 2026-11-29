import { useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { useUpdateNickname } from '../hooks/useUpdateNickname'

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
      <p>部内のあだ名を入力してください。本名の入力はNGです。</p>
      <label htmlFor="nickname">ニックネーム</label>
      <input
        id="nickname"
        type="text"
        value={nickname}
        onChange={(e) => setNickname(e.target.value)}
        placeholder="あだ名を入力"
      />
      <button type="submit" disabled={isSubmitting}>
        {isSubmitting ? '送信中...' : '登録する'}
      </button>
    </form>
  )
}
