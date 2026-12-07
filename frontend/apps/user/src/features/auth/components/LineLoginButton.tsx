import { useNavigate } from 'react-router-dom'
import { useLineLogin } from '../hooks/useLineLogin'

export function LineLoginButton() {
  const navigate = useNavigate()
  const { loginWithLine, error } = useLineLogin()

  const handleLineLogin = async () => {
    const result = await loginWithLine()
    if (!result) return
    navigate(result.isNewUser ? '/sign_up' : '/')
  }

  return (
    <>
      {error && <p role="alert">{error}</p>}
      <button onClick={handleLineLogin} data-testid="line-login-button">
        LINEでログイン
      </button>
    </>
  )
}
