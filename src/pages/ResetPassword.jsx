import { Link, useLocation, useNavigate } from 'react-router-dom'
import { resetPassword } from '../api/auth'
import AuthForm from '../components/AuthForm'
import { PasswordField, confirmedPassword } from '../components/Fields'

export default function ResetPassword() {
  const navigate = useNavigate()
  const { hash } = useLocation()
  const token = new URLSearchParams(hash.slice(1)).get('token')

  async function submit(form) {
    await resetPassword(token, confirmedPassword(form))
    navigate('/login', { replace: true, state: { notice: 'Пароль изменён. Войдите с новым паролем.' } })
  }

  return (
    <>
      <title>Новый пароль</title>
      <h1>Новый пароль</h1>
      {token ? (
        <AuthForm onSubmit={submit} buttonText="Сохранить пароль">
          <PasswordField label="Новый пароль" />
          <PasswordField name="confirm" label="Повторите пароль" />
        </AuthForm>
      ) : (
        <p>Откройте ссылку из письма или <Link to="/forgot-password">запросите новую</Link>.</p>
      )}
      <p><Link to="/login">Вернуться ко входу</Link></p>
    </>
  )
}
