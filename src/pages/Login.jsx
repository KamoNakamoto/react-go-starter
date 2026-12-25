import { Link, useLocation, useNavigate } from 'react-router-dom'
import { login } from '../api/auth'
import AuthForm from '../components/AuthForm'
import { EmailField, PasswordField } from '../components/Fields'

export default function Login() {
  const navigate = useNavigate()
  const { state } = useLocation()

  async function submit(form) {
    await login(form.get('email').trim(), form.get('password'))
    navigate('/profile', { replace: true })
  }

  return (
    <>
      <title>Вход в аккаунт</title>
      <h1>Вход в аккаунт</h1>
      {state?.notice && <p role="status">{state.notice}</p>}
      <AuthForm onSubmit={submit} buttonText="Войти">
        <EmailField />
        <PasswordField login />
      </AuthForm>
      <p>Нет аккаунта? <Link to="/register">Зарегистрироваться</Link></p>
    </>
  )
}
