import { afterEach, beforeEach, expect, test, vi } from 'vitest'
import { cleanup, fireEvent, render, screen } from '@testing-library/react'
import App, { NUM_CALCULATIONS } from './App.tsx'
import { formatNumber, parseAnswer } from './format.ts'

// Fake backend: every challenge is 12 * 7, the check compares with 84 (5 % tolerance).
const fakeFetch = vi.fn((url: string, init?: RequestInit) => {
  if (url === '/api/challenge') {
    return Promise.resolve(new Response(JSON.stringify({ a: 12, b: 7, op: '*' })))
  }
  const { answer } = JSON.parse(String(init?.body))
  return Promise.resolve(new Response(JSON.stringify({ correct: Math.abs(answer - 84) <= 4.2, result: 84 })))
})

beforeEach(() => vi.stubGlobal('fetch', fakeFetch))
afterEach(() => {
  cleanup()
  vi.unstubAllGlobals()
  fakeFetch.mockClear()
})

async function answer(value: string) {
  fireEvent.change(await screen.findByLabelText('12 * 7 ='), { target: { value } })
  fireEvent.click(screen.getByRole('button', { name: 'Check' }))
}

test('plays a full round and shows the score', async () => {
  render(<App />)
  fireEvent.click(screen.getByRole('button', { name: /Start/ }))

  for (let i = 1; i <= NUM_CALCULATIONS; i++) {
    expect(await screen.findByText(`${i} / ${NUM_CALCULATIONS}`)).toBeInTheDocument()
    await answer(i <= 7 ? '84' : '50') // 7 right, 3 wrong
  }

  expect(await screen.findByText('Result: 70.00 %')).toBeInTheDocument()
  expect(screen.getByText(/Duration: \d+\.\d\d Seconds\./)).toBeInTheDocument()
  expect(screen.getByText('50 was not good. Result is: 84.')).toBeInTheDocument()
  expect(screen.getByRole('button', { name: 'Play again' })).toBeInTheDocument()
})

test('a close estimate counts, a decimal comma works', async () => {
  render(<App />)
  fireEvent.click(screen.getByRole('button', { name: /Start/ }))
  await answer('82,5')
  expect(await screen.findByText('Well done, exact answer is: 84.')).toBeInTheDocument()
  const body = JSON.parse(String(fakeFetch.mock.calls.at(-2)?.[1]?.body))
  expect(body).toEqual({ a: 12, b: 7, op: '*', answer: 82.5 })
})

test('check is disabled until the input is a number', async () => {
  render(<App />)
  fireEvent.click(screen.getByRole('button', { name: /Start/ }))
  const input = await screen.findByLabelText('12 * 7 =')
  expect(screen.getByRole('button', { name: 'Check' })).toBeDisabled()
  fireEvent.change(input, { target: { value: 'abc' } })
  expect(screen.getByRole('button', { name: 'Check' })).toBeDisabled()
})

test('shows a message when the backend is down', async () => {
  fakeFetch.mockImplementationOnce(() => Promise.reject(new Error('offline')))
  render(<App />)
  fireEvent.click(screen.getByRole('button', { name: /Start/ }))
  expect(await screen.findByText(/backend running/)).toBeInTheDocument()
})

test('parseAnswer and formatNumber', () => {
  expect(parseAnswer(' 12,5 ')).toBe(12.5)
  expect(parseAnswer('-3')).toBe(-3)
  expect(parseAnswer('')).toBeNull()
  expect(parseAnswer('1e')).toBeNull()
  expect(formatNumber(84)).toBe('84')
  expect(formatNumber(83 / 7)).toBe('11.86')
})
