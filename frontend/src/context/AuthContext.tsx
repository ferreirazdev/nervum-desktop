import {createContext, useCallback, useContext, useEffect, useState, type ReactNode} from 'react'
import {Login, Logout, Me, Register} from '../../wailsjs/go/auth/Service'
import type {auth, models} from '../../wailsjs/go/models'

interface AuthContextValue {
  user: models.User | null
  loading: boolean
  login: (input: auth.LoginInput) => Promise<void>
  register: (input: auth.RegisterInput) => Promise<void>
  logout: () => Promise<void>
}

const AuthContext = createContext<AuthContextValue | null>(null)

export function AuthProvider({children}: {children: ReactNode}) {
  const [user, setUser] = useState<models.User | null>(null)
  const [loading, setLoading] = useState(true)

  useEffect(() => {
    Me()
      .then(setUser)
      .catch(() => setUser(null))
      .finally(() => setLoading(false))
  }, [])

  const login = useCallback(async (input: auth.LoginInput) => {
    const loggedIn = await Login(input)
    setUser(loggedIn)
  }, [])

  const register = useCallback(async (input: auth.RegisterInput) => {
    const created = await Register(input)
    setUser(created)
  }, [])

  const logout = useCallback(async () => {
    await Logout()
    setUser(null)
  }, [])

  return <AuthContext.Provider value={{user, loading, login, register, logout}}>{children}</AuthContext.Provider>
}

export function useAuth() {
  const ctx = useContext(AuthContext)
  if (!ctx) throw new Error('useAuth must be used within AuthProvider')
  return ctx
}
