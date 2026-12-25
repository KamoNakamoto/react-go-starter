import { useState } from 'react'

export default function AuthForm({ children, onSubmit, buttonText }) {
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')

  async function submit(event) {
    event.preventDefault()
    if (busy) return

    const form = new FormData(event.currentTarget)
    setBusy(true)
    setError('')
    try {
      await onSubmit(form)
    } catch (err) {
      setError(err.message)
    } finally {
      setBusy(false)
    }
  }

  return (
    <form method="post" onSubmit={submit} aria-busy={busy}>
      <fieldset disabled={busy}>
        {children}
        {error && <p role="alert">{error}</p>}
        <button className="primary" type="submit">
          {busy ? 'Подождите…' : buttonText}
        </button>
      </fieldset>
    </form>
  )
}
