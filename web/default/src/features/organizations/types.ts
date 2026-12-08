export type OrganizationRole = 'owner' | 'admin' | 'member'

export interface Organization {
  suspended?: boolean
  id: number
  name: string
  extra_groups?: string[] | null
  model_ratios?: Record<string, Record<string, number>>
  routing_revision?: number
  owner_user_id: number
  group: string
  quota?: number
  used_quota?: number
  request_count?: number
  created_at: number
  updated_at: number
}

export interface OrganizationMembership {
  organization_id: number
  user_id: number
  role: OrganizationRole
  status: string
  monthly_quota_limit: number
}

export interface OrganizationWorkspace {
  organization: Organization
  membership: OrganizationMembership
  monthly_used_quota: number
  period: string
  member_count?: number
}

export interface OrganizationMember extends OrganizationMembership {
  active_keys: number
  username: string
  display_name: string
  email: string
  monthly_used_quota: number
}

export interface OrganizationInvitation {
  id: number
  organization_id: number
  inviter?: string
  invited_by: number
  organization_name?: string
  email: string
  role: OrganizationRole
  status: string
  expires_at: number
  created_at: number
}

export interface OrganizationToken {
  group: string
  id: number
  user_id: number
  organization_id: number
  name: string
  key: string
  status: number
  used_quota: number
  created_time: number
  accessed_time: number
  expired_time: number
  creator_name?: string
}

export interface OrganizationWalletTransaction {
  id: number
  user_id: number
  amount: number
  balance_after: number
  type: string
  description: string
  created_at: number
  user_name?: string
}

export interface OrganizationUsage {
  used_quota?: number
  request_count?: number
  monthly_used_quota?: number
  monthly_quota_limit?: number
  members?: Array<{ used_quota: number }>
  total_tokens?: number
}

export interface OrganizationApiResponse<T = unknown> {
  success: boolean
  message?: string
  data?: T
}

export interface OrganizationLogPage {
  items: Array<{
    id: number
    created_at: number
    username: string
    token_name: string
    model_name: string
    quota: number
    prompt_tokens: number
    completion_tokens: number
  }>
  total: number
}

export interface OrganizationActivity {
  id: number
  actor_id: number
  actor_name: string
  target_id: number
  target_name: string
  action: string
  changes: string
  created_at: number
}
export interface OrganizationPage<T> {
  items: T[]
  total: number
}
