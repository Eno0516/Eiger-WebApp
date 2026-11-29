// E2E が画面の要素を探すための data-testid の一覧（E2E と画面の「約束」）。
// 文言や配置を変えても E2E が壊れないよう、画面側では data-testid を消さない・変えないこと。
//
// ✅ = 画面に付与済み / TODO = 画面側（frontend/apps/*）に付与が必要
export const TID = {
  // user: ログイン
  lineLoginButton: 'line-login-button', // ✅ features/auth/components/LineLoginButton.tsx

  // user: ホーム・初期登録
  homePage: 'home-page', // TODO pages/HomePage.tsx
  signUpPage: 'sign-up-page', // TODO pages/SignUpPage.tsx

  // user: イベント詳細（features/event/components/EventPage.tsx）
  eventPage: 'event-page', // TODO
  eventApplyFormButton: 'event-apply-form-button', // TODO「フォームに回答する」
  eventStatusApplied: 'event-status-applied', // TODO「審査中」
  eventStatusRejected: 'event-status-rejected', // TODO「今回は参加できません」
  eventConfirmedMembers: 'event-confirmed-members', // TODO 参加メンバー一覧
  eventLineGroupLink: 'event-line-group-link', // TODO LINE グループへのリンク

  // admin: サークル（features/circle-management/components/）
  circleCreateButton: 'circle-create-button', // TODO CircleList「＋サークル作成」
  circleForm: 'circle-form', // TODO CreateCircleForm
  circleListItem: 'circle-list-item', // TODO CircleList の各行

  // admin: 参加者管理（features/event-management/components/ParticipantList.tsx）
  participantRow: 'participant-row', // TODO 各行（data-user-id 属性も付ける）
  participantStatusSelect: 'participant-status-select', // TODO
  eventConfirmButton: 'event-confirm-button', // TODO「確定」
} as const
