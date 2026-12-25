import { useEffect, useState } from 'react'
import { Link, useNavigate } from 'react-router-dom'
import { getProfile, logout } from '../api/auth'
import AuthForm from '../components/AuthForm'

export default function Profile() {
  const navigate = useNavigate()
  const [user, setUser] = useState(null)
  const [error, setError] = useState('')

  useEffect(() => {
    let active = true
    getProfile().then(data => {
      if (!active) return
      if (typeof data?.name !== 'string' || typeof data?.email !== 'string') {
        throw new Error('В ответе сервера нет имени или почты.')
      }
      setUser(data)
    }).catch(err => {
      if (!active) return
      if (err.status === 401) navigate('/login', { replace: true })
      else setError(err.message)
    })
    return () => { active = false }
  }, [navigate])

  async function signOut() {
    await logout()
    navigate('/login', { replace: true })
  }

  return (
    <>
      <title>Личный кабинет</title>
      <h1>Личный кабинет</h1>
      {error ? (
        <>
          <p role="alert">{error}</p>
          <p><Link to="/login">Вернуться ко входу</Link></p>
        </>
      ) : user ? (
        <>
          <dl>
            <dt>Имя</dt><dd>{user.name}</dd>
            <dt>Электронная почта</dt><dd>{user.email}</dd>
          </dl>
          <AuthForm onSubmit={signOut} buttonText="Выйти" />
        </>
      ) : <p role="status">Загрузка…</p>}
    </>
  )
}
