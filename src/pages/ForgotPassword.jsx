import { useState } from 'react'
import { Link } from 'react-router-dom'
import { forgotPassword } from '../api/auth'
import AuthForm from '../components/AuthForm'
import { EmailField } from '../components/Fields'

export default function ForgotPassword() {
  const [status, setStatus] = useState('')

  async function submit(form) {
    const result = await forgotPassword(form.get('email').trim())
    setStatus(result?.delivery === 'local'
      ? 'Локальный режим. Если аккаунт существует, ссылка сохранена в backend/.local/outbox/.'
      : 'Если аккаунт существует, на почту придёт ссылка для смены пароля.')
  }

  return (
    <>
      <title>Восстановление пароля</title>
      <h1>Забыли пароль?</h1>
      {status ? (
        <p role="status">{status}</p>
      ) : (
        <>
          <p>Укажите почту, на которую отправить ссылку для смены пароля.</p>
          <AuthForm onSubmit={submit} buttonText="Отправить ссылку">
            <EmailField />
          </AuthForm>
        </>
      )}
      <p><Link to="/login">Вернуться ко входу</Link></p>
    </>
  )
}
