import { createFileRoute } from '@tanstack/react-router'

import { loginRedirectSearch } from '@/features/auth/lib/login-redirect'
import { Otp } from '@/features/auth/otp'

export const Route = createFileRoute('/(auth)/otp')({
  validateSearch: loginRedirectSearch,
  component: Otp,
})
