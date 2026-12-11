import { BrandingProvider } from '../features/branding'
import { Providers } from './providers'
import { AppRouter } from './router'

export function App() {
  return (
    <Providers>
      <BrandingProvider>
        <AppRouter />
      </BrandingProvider>
    </Providers>
  )
}
