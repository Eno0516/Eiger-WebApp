/** あだ名の規則: ひらがなと長音（ー）のみ、1〜6 文字。バックエンドの検証と同じ。 */
export const DISPLAY_NAME_PATTERN = '^[ぁ-ゖー]{1,6}$'
export const DISPLAY_NAME_MAX_LENGTH = 6
export const DISPLAY_NAME_HELP = '本名は入れず、あだ名を入れてください（ひらがな6文字以内）'

const displayNameRegExp = new RegExp(DISPLAY_NAME_PATTERN)

export function isValidDisplayName(name: string): boolean {
  return displayNameRegExp.test(name)
}
