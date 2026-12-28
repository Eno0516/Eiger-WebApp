import axios, { AxiosError, type AxiosRequestConfig, type AxiosResponse } from 'axios'
import { beforeEach, describe, expect, it } from 'vitest'

import { createMiniappClient } from './createMiniappClient'

// axios の adapter を差し替えて、実際には通信せずに送信内容を記録する
function setup(respond: (config: AxiosRequestConfig) => { status: number; data: unknown }) {
  const sent: AxiosRequestConfig[] = []
  const http = axios.create({
    adapter: async (config) => {
      sent.push(config)
      const { status, data } = respond(config)
      const response = { data, status, statusText: '', headers: {}, config } as AxiosResponse
      if (status >= 400) throw new AxiosError('failed', String(status), config, null, response)
      return response
    },
  })
  return { client: createMiniappClient('car', http), sent }
}

describe('createMiniappClient', () => {
  beforeEach(() => window.localStorage.clear())

  it('ミニアプリ専用のパス（/api/v1/miniapps/<id>）配下に送る', async () => {
    const { client, sent } = setup(() => ({ status: 200, data: { cars: [] } }))

    await client.get('/circles/k1/cars')

    expect(sent[0].baseURL).toBe('/api/v1/miniapps/car')
    expect(sent[0].url).toBe('/circles/k1/cars')
  })

  it('保存されているログイン情報（JWT）を Authorization に付ける', async () => {
    window.localStorage.setItem('auth_token', 'jwt-1')
    const { client, sent } = setup(() => ({ status: 200, data: {} }))

    await client.get('/circles/k1/cars')

    expect(sent[0].headers?.Authorization).toBe('Bearer jwt-1')
  })

  it('get はクエリを渡し、レスポンスの本文を返す', async () => {
    const { client, sent } = setup(() => ({ status: 200, data: { reservations: [1] } }))

    const body = await client.get('/circles/k1/reservations', { from: 'a', to: 'b' })

    expect(sent[0].params).toEqual({ from: 'a', to: 'b' })
    expect(body).toEqual({ reservations: [1] })
  })

  it('post は本文を送る', async () => {
    const { client, sent } = setup(() => ({ status: 201, data: { id: 'r1' } }))

    await client.post('/cars/c1/reservations', { start: 's', end: 'e' })

    expect(sent[0].method).toBe('post')
    expect(JSON.parse(sent[0].data)).toEqual({ start: 's', end: 'e' })
  })

  it('put は本文を送る', async () => {
    const { client, sent } = setup(() => ({ status: 200, data: {} }))

    await client.put('/circles/k1/default-questions', { questions: [] })

    expect(sent[0].method).toBe('put')
    expect(sent[0].url).toBe('/circles/k1/default-questions')
    expect(JSON.parse(sent[0].data)).toEqual({ questions: [] })
  })

  it('失敗したときは、API が返したエラーコードとメッセージを持つエラーで reject する', async () => {
    const { client } = setup(() => ({
      status: 409,
      data: { error: { code: 'RESERVATION_CONFLICT', message: '重なっています' } },
    }))

    await expect(client.post('/cars/c1/reservations', {})).rejects.toMatchObject({
      code: 'RESERVATION_CONFLICT',
      message: '重なっています',
      status: 409,
    })
  })

  it('エラー本文が無いとき（通信断など）も、メッセージを持つエラーで reject する', async () => {
    const http = axios.create({
      adapter: async (config) => {
        throw new AxiosError('Network Error', 'ERR_NETWORK', config)
      },
    })
    const client = createMiniappClient('car', http)

    await expect(client.get('/x')).rejects.toMatchObject({ message: expect.any(String) })
  })
})
