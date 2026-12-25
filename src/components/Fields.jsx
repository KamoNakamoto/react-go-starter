import { useState } from 'react'
import { Link } from 'react-router-dom'
import { Eye, EyeOff, LockKeyhole, Mail, UserRound } from 'lucide-react'

export function NameField() {
  return (
    <div>
      <label htmlFor="name">Имя</label>
      <div className="field">
        <UserRound aria-hidden="true" />
        <input id="name" name="name" autoComplete="name" placeholder="Ваше имя" required />
      </div>
    </div>
  )
}

export function EmailField() {
  return (
    <div>
      <label htmlFor="email">Электронная почта</label>
      <div className="field">
        <Mail aria-hidden="true" />
        <input id="email" name="email" type="email" autoComplete="email" placeholder="name@example.com" required />
      </div>
    </div>
  )
}

export function PasswordField({ name = 'password', label = 'Пароль', login = false }) {
  const [visible, setVisible] = useState(false)
  const Icon = visible ? EyeOff : Eye

  return (
    <div>
      <div className="label-row">
        <label htmlFor={name}>{label}</label>
        {login && <Link to="/forgot-password">Забыли пароль?</Link>}
      </div>
      <div className="field">
        <LockKeyhole aria-hidden="true" />
        <input
          id={name}
          name={name}
          type={visible ? 'text' : 'password'}
          autoComplete={login ? 'current-password' : 'new-password'}
          placeholder={name === 'confirm' ? 'Повторите пароль' : 'Введите пароль'}
          required
        />
        <button
          type="button"
          className="toggle"
          aria-label={visible ? 'Скрыть пароль' : 'Показать пароль'}
          aria-controls={name}
          onClick={() => setVisible(!visible)}
        >
          <Icon aria-hidden="true" />
        </button>
      </div>
    </div>
  )
}

export function confirmedPassword(form) {
  const password = form.get('password')
  if (password !== form.get('confirm')) throw new Error('Пароли не совпадают.')
  return password
}
