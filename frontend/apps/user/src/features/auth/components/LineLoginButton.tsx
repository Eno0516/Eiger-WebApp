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
