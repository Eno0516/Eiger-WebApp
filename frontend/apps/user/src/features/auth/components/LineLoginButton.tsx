import { useEffect, useRef } from 'react'
import { useNavigate } from 'react-router-dom'
import Alert from '@mui/material/Alert'
import Button from '@mui/material/Button'
import { useLineLogin } from '../hooks/useLineLogin'

export function LineLoginButton() {
  const navigate = useNavigate()
  const { loginWithLine, error } = useLineLogin()

  const handleLineLogin = async () => {
    const result = await loginWithLine()
    if (!result) return
    navigate(result.isNewUser ? '/sign_up' : '/')
  }

  // LINE のログイン画面から戻ってきたとき（URL に認可コードがあるとき）は、
  // ボタンを押さなくても liff.init() でコードを処理してログインを完了する。
  const resumed = useRef(false)
  useEffect(() => {
    if (resumed.current) return
    if (!new URLSearchParams(window.location.search).has('code')) return
    resumed.current = true
    void handleLineLogin()
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [])

  return (
    <>
      {error && (
        <Alert severity="error" sx={{ mb: 2 }}>
          {error}
        </Alert>
      )}
      <Button
        fullWidth
        size="large"
        variant="contained"
        onClick={handleLineLogin}
        data-testid="line-login-button"
        sx={{ bgcolor: '#06C755', color: '#fff', py: 1.5, '&:hover': { bgcolor: '#05b34c' } }}
      >
        LINEでログイン
      </Button>
    </>
  )
}
