import { createTheme } from '@mui/material/styles'

// メインカラーから MUI テーマを作る。
export function createBrandTheme(primaryColor: string) {
  return createTheme({
    palette: {
      primary: { main: primaryColor },
      background: { default: '#f6f7fb' },
    },
    shape: { borderRadius: 14 },
    typography: {
      fontFamily: '"Noto Sans JP", "Hiragino Sans", "Yu Gothic UI", system-ui, sans-serif',
      button: { textTransform: 'none', fontWeight: 700 },
    },
  })
}
