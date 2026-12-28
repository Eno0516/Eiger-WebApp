import { readdirSync, readFileSync, statSync } from 'node:fs'
import { join } from 'node:path'
import { describe, expect, it } from 'vitest'

// 層の規約を、テストで機械的に守らせる(CLAUDE.md)。
//   - components/ は props だけで動く表示専用。hooks・API を import しない
//   - features の中身は index.ts 経由でのみ import する(page から、features/<name>/ の深いパスを使わない)

function files(dir: string): string[] {
  return readdirSync(dir).flatMap((name) => {
    const p = join(dir, name)
    return statSync(p).isDirectory() ? files(p) : [p]
  })
}

const sources = files('src').filter((f) => /\.(ts|tsx)$/.test(f) && !/\.test\.(ts|tsx)$/.test(f))
const importsOf = (file: string) => [...readFileSync(file, 'utf8').matchAll(/from\s+['"]([^'"]+)['"]/g)].map((m) => m[1])
const norm = (f: string) => f.replace(/\\/g, '/')

describe('層の規約', () => {
  it('components/ は、hooks・API・HTTP を import しない', () => {
    const violations = sources
      .filter((f) => norm(f).includes('/components/'))
      .flatMap((f) => importsOf(f).filter((i) => /\/(hooks|api)(\/|$)/.test(i) || /^(axios|@eiger\/)/.test(i)).map((i) => `${norm(f)} → ${i}`))
    expect(violations).toEqual([])
  })

  it('pages/ は、features の中身を index.ts 経由でのみ import する', () => {
    const violations = sources
      .filter((f) => norm(f).includes('/pages/'))
      .flatMap((f) => importsOf(f).filter((i) => /features\/[^/]+\/.+/.test(i)).map((i) => `${norm(f)} → ${i}`))
    expect(violations).toEqual([])
  })

  it('features/ は、pages/ を import しない(依存は pages → features の向きだけ)', () => {
    const violations = sources
      .filter((f) => norm(f).includes('/features/'))
      .flatMap((f) => importsOf(f).filter((i) => /\/pages(\/|$)/.test(i)).map((i) => `${norm(f)} → ${i}`))
    expect(violations).toEqual([])
  })
})
