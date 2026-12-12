// 公式 LINE の友だち追加 URL を、リンクに使ってよい場合だけ返す。
// 未設定・不正な値のときは undefined（押しても飛べないリンクを出さないため）。
export function friendAddUrl(raw: string | undefined): string | undefined {
  const url = raw?.trim()
  if (!url) return undefined
  return /^https?:\/\//.test(url) ? url : undefined
}
