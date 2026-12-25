import { Link, useNavigate } from 'react-router-dom'
import { register } from '../api/auth'
import AuthForm from '../components/AuthForm'
import { NameField, EmailField, PasswordField, confirmedPassword } from '../components/Fields'

export default function Register() {
  const navigate = useNavigate()

  async function submit(form) {
    const name = form.get('name').trim()
    if (!name) throw new Error('Введите имя.')
    await register(name, form.get('email').trim(), confirmedPassword(form))
    navigate('/login', { replace: true, state: { notice: 'Аккаунт создан. Теперь можно войти.' } })
  }

  return (
    <>
      <title>Регистрация</title>
      <h1>Регистрация</h1>
      <AuthForm onSubmit={submit} buttonText="Зарегистрироваться">
        <NameField />
        <EmailField />
        <PasswordField />
        <PasswordField name="confirm" label="Повторите пароль" />
      </AuthForm>
      <p>Уже есть аккаунт? <Link to="/login">Войти</Link></p>
    </>
  )
}
