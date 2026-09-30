import { useState, type FormEvent } from 'react'
import { checkAnswer, fetchChallenge, type Challenge, type CheckResult } from './api.ts'
import { formatNumber, parseAnswer } from './format.ts'
import './App.css'

// One round has NUM_CALCULATIONS calculations, like the first terminal version (first.go).
export const NUM_CALCULATIONS = 10

type Feedback = CheckResult & { answer: number }

function App() {
  const [challenge, setChallenge] = useState<Challenge | null>(null)
  const [answer, setAnswer] = useState('')
  const [feedback, setFeedback] = useState<Feedback | null>(null)
  const [answered, setAnswered] = useState(0)
  const [correct, setCorrect] = useState(0)
  const [startTime, setStartTime] = useState(0)
  const [duration, setDuration] = useState<number | null>(null)
  const [error, setError] = useState('')

  const showError = () => setError('The server is not answering. Is the backend running?')

  const nextChallenge = () => {
    fetchChallenge()
      .then((c) => {
        setChallenge(c)
        setError('')
      })
      .catch(showError)
  }

  const start = () => {
    setAnswered(0)
    setCorrect(0)
    setFeedback(null)
    setDuration(null)
    setAnswer('')
    setStartTime(Date.now())
    nextChallenge()
  }

  const submit = (event: FormEvent) => {
    event.preventDefault()
    const value = parseAnswer(answer)
    if (challenge === null || value === null) {
      return
    }
    checkAnswer(challenge, value)
      .then((check) => {
        setFeedback({ ...check, answer: value })
        setCorrect((n) => n + (check.correct ? 1 : 0))
        setAnswer('')
        if (answered + 1 === NUM_CALCULATIONS) {
          setDuration((Date.now() - startTime) / 1000)
          setChallenge(null)
        } else {
          nextChallenge()
        }
        setAnswered(answered + 1)
      })
      .catch(showError)
  }

  const finished = duration !== null
  const playing = challenge !== null

  return (
    <>
      <h1>Mental Arithmetic</h1>
      {error && <p className="error">{error}</p>}

      {playing && (
        <form className="card" onSubmit={submit}>
          <p className="progress">
            {answered + 1} / {NUM_CALCULATIONS}
          </p>
          <label htmlFor="answer" className="challenge">
            {challenge.a} {challenge.op} {challenge.b} =
          </label>
          <input
            id="answer"
            className="answer"
            inputMode="decimal"
            autoComplete="off"
            autoFocus
            value={answer}
            onChange={(e) => setAnswer(e.target.value)}
          />
          <button type="submit" disabled={parseAnswer(answer) === null}>
            Check
          </button>
        </form>
      )}

      {feedback && (
        <p className={feedback.correct ? 'feedback correct' : 'feedback wrong'}>
          {feedback.correct
            ? `Well done, exact answer is: ${formatNumber(feedback.result)}.`
            : `${formatNumber(feedback.answer)} was not good. Result is: ${formatNumber(feedback.result)}.`}
        </p>
      )}

      {finished && (
        <div className="card summary">
          <p>Duration: {duration.toFixed(2)} Seconds.</p>
          <p>Result: {((correct / NUM_CALCULATIONS) * 100).toFixed(2)} %</p>
        </div>
      )}

      {!playing && (
        <button className="start" onClick={start}>
          {finished ? 'Play again' : `Start (${NUM_CALCULATIONS} calculations)`}
        </button>
      )}

      <p className="hint">Answers within 5 % of the exact result count as correct.</p>
    </>
  )
}

export default App
