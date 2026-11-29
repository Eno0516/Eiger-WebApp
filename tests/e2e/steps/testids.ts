// E2E が画面の要素を探すための data-testid の一覧（E2E と画面の「約束」）。
// 文言や配置を変えても E2E が壊れないよう、画面側では data-testid を消さない・変えないこと。
//
// ✅ = 画面に付与済み
export const TID = {
  // user: ログイン
  lineLoginButton: 'line-login-button', // ✅ features/auth/components/LineLoginButton.tsx

  // user: ホーム・初期登録
  homePage: 'home-page', // ✅ pages/HomePage.tsx
  signUpPage: 'sign-up-page', // ✅ pages/SignUpPage.tsx

  // user: イベント詳細（features/event/components/EventPage.tsx）
  eventPage: 'event-page', // ✅
  eventApplyFormButton: 'event-apply-form-button', // ✅「フォームに回答する」
  eventStatusApplied: 'event-status-applied', // ✅「審査中」
  eventStatusRejected: 'event-status-rejected', // ✅「今回は参加できません」
  eventConfirmedMembers: 'event-confirmed-members', // ✅ 参加メンバー一覧
  eventLineGroupLink: 'event-line-group-link', // ✅ LINE グループへのリンク

  // admin: サークル（features/circle-management/components/）
  circleCreateButton: 'circle-create-button', // ✅ CircleList「＋サークル作成」
  circleForm: 'circle-form', // ✅ CreateCircleForm
  circleFormName: 'circle-form-name', // ✅
  circleFormDescription: 'circle-form-description', // ✅
  circleFormApplicationFormUrl: 'circle-form-application-form-url', // ✅
  circleFormSpreadsheetId: 'circle-form-spreadsheet-id', // ✅
  circleFormSubmit: 'circle-form-submit', // ✅
  circleListItem: 'circle-list-item', // ✅ CircleList の各行

  // admin: 参加者管理（features/event-management/components/ParticipantList.tsx）
  participantRow: 'participant-row', // ✅ 各行（data-user-id 属性で行を特定できる）
  participantStatusSelect: 'participant-status-select', // ✅
  eventConfirmButton: 'event-confirm-button', // ✅「確定」
} as const
