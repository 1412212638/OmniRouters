import { createFileRoute, redirect } from '@tanstack/react-router'

import { loginRedirectSearch } from '@/features/auth/lib/login-redirect'
import { SignIn } from '@/features/auth/sign-in'
import { useAuthStore } from '@/stores/auth-store'

export const Route = createFileRoute('/(auth)/sign-in')({
  component: SignIn,
  validateSearch: loginRedirectSearch,
  beforeLoad: async ({ search }) => {
    const { auth } = useAuthStore.getState()

    // 如果已经有用户信息，说明已登录
    if (auth.user) {
      // 优先使用 redirect 参数（用户之前想去的地方）
      // 否则跳转到 dashboard
      throw redirect({ href: search.redirect ?? '/dashboard' })
    }
  },
})
