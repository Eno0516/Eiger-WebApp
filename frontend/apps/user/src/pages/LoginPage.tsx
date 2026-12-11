import { LineLoginButton } from '../features/auth'
import { LoginScreen, useBranding } from '../features/branding'

export function LoginPage() {
  const branding = useBranding()
  return <LoginScreen branding={branding} action={<LineLoginButton />} />
}
