// Talks to the Go backend (see backend/main.go).

export type Operation = '+' | '-' | '*' | ':'

export interface Challenge {
  a: number
  b: number
  op: Operation
}

export interface CheckResult {
  correct: boolean
  result: number
}

async function request<T>(url: string, init?: RequestInit): Promise<T> {
  const res = await fetch(url, init)
  if (!res.ok) {
    throw new Error(`${url}: HTTP ${res.status}`)
  }
  return res.json() as Promise<T>
}

export function fetchChallenge(): Promise<Challenge> {
  return request<Challenge>('/api/challenge')
}

export function checkAnswer(challenge: Challenge, answer: number): Promise<CheckResult> {
  return request<CheckResult>('/api/check', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ ...challenge, answer }),
  })
}
