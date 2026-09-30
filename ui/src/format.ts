// "12.5" and "12,5" (German decimal comma) both work; empty or invalid input gives null.
export function parseAnswer(input: string): number | null {
  const trimmed = input.trim().replace(',', '.')
  if (trimmed === '') {
    return null
  }
  const answer = Number(trimmed)
  return Number.isFinite(answer) ? answer : null
}

// Whole numbers as they are, everything else with two decimals (like first.go: %.2f).
export function formatNumber(n: number): string {
  return Number.isInteger(n) ? String(n) : n.toFixed(2)
}
