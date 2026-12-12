/** 学年の選択肢（表示順）。value はバックエンドの enum と同じ（useSignUp の送信時に型で突き合わせる）。 */
export const GRADE_OPTIONS = [
  { value: 'B1', label: 'B1（学部1年）' },
  { value: 'B2', label: 'B2（学部2年）' },
  { value: 'B3', label: 'B3（学部3年）' },
  { value: 'B4', label: 'B4（学部4年）' },
  { value: 'M1', label: 'M1（修士1年）' },
  { value: 'M2', label: 'M2（修士2年）' },
  { value: 'D', label: 'D（博士）' },
  { value: 'OB', label: 'OB' },
  { value: 'OG', label: 'OG' },
] as const

export type Grade = (typeof GRADE_OPTIONS)[number]['value']
