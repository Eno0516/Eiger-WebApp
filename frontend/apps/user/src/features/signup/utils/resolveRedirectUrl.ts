const DEFAULT_REDIRECT = '/'

/**
 * クエリパラメータ redirect_url から、登録完了後の遷移先を決める。
 * オープンリダイレクトを防ぐため、アプリ内のパス（"/" 始まり、"//" 始まりは除く）以外は "/" にする。
 */
export function resolveRedirectUrl(searchParams: URLSearchParams): string {
  const url = searchParams.get('redirect_url')
  if (!url || !url.startsWith('/') || url.startsWith('//') || url.startsWith('/\\')) {
    return DEFAULT_REDIRECT
  }
  return url
}
