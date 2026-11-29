// ホームページ（認証済みユーザー向け）
export function HomePage() {
  return (
    <div data-testid="home-page">
      <h2>ホーム</h2>
      {/* サークル一覧: CircleList コンポーネントが実装されたらここに配置する */}
      <section aria-label="サークル一覧">
        <p>サークル一覧を読み込み中...</p>
      </section>
    </div>
  )
}
