async function request(path, body) {
  const method = body === undefined ? 'GET' : 'POST'
  let response
  try {
    response = await fetch('/api' + path, {
      method,
      credentials: 'same-origin',
      headers: body === undefined ? {} : { 'Content-Type': 'application/json' },
      body: JSON.stringify(body),
    })
  } catch {
    throw new Error('Нет соединения с сервером. Попробуйте ещё раз.')
  }

  if (response.status === 204) {
    return { delivery: response.headers.get('X-Reset-Delivery') }
  }
  const data = await response.json().catch(() => null)
  if (response.status === 404 || response.status === 501) {
    throw new Error(`Обработчик ${method} /api${path} пока не подключён.`)
  }
  if (response.status === 429) throw new Error('Слишком много попыток. Подождите немного.')
  if (response.status >= 500) {
    throw new Error('Сервер недоступен. Попробуйте позже.')
  }
  if (!response.ok) {
    const message = typeof data?.message === 'string' && data.message
    const error = new Error(message || 'Не удалось выполнить запрос.')
    error.status = response.status
    throw error
  }
  return data
}

export const login = (email, password) => request('/login', { email, password })
export const register = (name, email, password) => request('/register', { name, email, password })
export const forgotPassword = email => request('/forgot-password', { email })
export const resetPassword = (token, password) => request('/reset-password', { token, password })
export const getProfile = () => request('/me')
export const logout = () => request('/logout', {})
