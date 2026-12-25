import { useState } from 'react'
import { Link } from 'react-router-dom'
import { forgotPassword } from '../api/auth'
import AuthForm from '../components/AuthForm'
import { EmailField } from '../components/Fields'

export default function ForgotPassword() {
  const [sent, setSent] = useState(false)

  async function submit(form) {
    await forgotPassword(form.get('email').trim())
    setSent(true)
  }

  return (
    <>
      <title>Восстановление пароля</title>
      <h1>Забыли пароль?</h1>
      {sent ? (
        <p role="status">Если аккаунт существует, на почту придёт ссылка для смены пароля.</p>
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
