import {
  Activity,
  ClipboardList,
  BadgeCheck,
  Box,
  CreditCard,
  FileText,
  FlaskConical,
  Key,
  LayoutDashboard,
  ListTodo,
  Mail,
  MessageSquare,
  ImageIcon,
  Puzzle,
  Radio,
  ServerCog,
  Settings,
  Ticket,
  User,
  Users,
  Wallet,
  UserRoundPlus,
  Building2,
  FileDown,
  ReceiptText,
} from 'lucide-react'
import { useTranslation } from 'react-i18next'

import type { SidebarData } from '@/components/layout/types'
import { useActiveOrganizationId } from '@/features/organizations/workspace-store'
import { ROLE } from '@/lib/roles'

import { useStatus } from './use-status'

/**
 * Root navigation groups for the application sidebar.
 *
 * These are shown when the URL does not match any nested sidebar view
 * registered in `layout/lib/sidebar-view-registry.ts`.
 */
export function useSidebarData(): SidebarData {
  const { t } = useTranslation()
  const { status } = useStatus()
  const activeOrganizationId = useActiveOrganizationId()
  const organizationsEnabled = status?.organization_enabled !== false
  const organizationItems = organizationsEnabled
    ? [
        {
          title: t('Manage organizations'),
          url: '/organizations/manage',
          icon: Building2,
        },
      ]
    : []

  return {
    navGroups: [
      {
        // Keep the existing permission keys compatible while presenting Studio
        // as the user-facing workspace.
        id: 'studio',
        title: t('Studio'),
        items: [
          {
            title: t('Chat'),
            url: '/playground',
            icon: FlaskConical,
          },
          {
            title: t('Image'),
            url: '/image-playground',
            icon: ImageIcon,
          },
          {
            title: t('Chat Apps'),
            icon: MessageSquare,
            type: 'chat-presets',
          },
        ],
      },
      {
        id: 'platform',
        title: t('Platform Features'),
        items: [
          {
            title: t('Platform Overview'),
            url: '/dashboard/overview',
            icon: Activity,
          },
          {
            title: t('Dashboard'),
            url: '/dashboard/models',
            icon: LayoutDashboard,
          },
          {
            title: t('API Keys'),
            url: '/keys',
            icon: Key,
          },
          {
            title: t('Usage Logs'),
            url: '/usage-logs/common',
            icon: FileText,
          },
          {
            title: t('Audit Logs'),
            url: '/audit-logs',
            icon: ClipboardList,
            requiredRole: ROLE.ADMIN,
          },
          {
            title: t('Task Logs'),
            url: '/usage-logs/task',
            activeUrls: ['/usage-logs/drawing'],
            configUrls: ['/usage-logs/drawing', '/usage-logs/task'],
            icon: ListTodo,
          },
        ],
      },
      {
        id: 'finance',
        title: t('Billing & Payments'),
        items: [
          {
            title: t('Account Top-up'),
            url: '/wallet',
            icon: Wallet,
          },
          {
            title: t('Reconciliation Center'),
            url: '/billing-exports',
            icon: FileDown,
          },
          ...(activeOrganizationId === null &&
          status?.account_invoicing_enabled === true
            ? [
                {
                  title: t('Invoice issuance'),
                  url: '/account-invoices' as const,
                  icon: ReceiptText,
                },
              ]
            : []),
          ...(activeOrganizationId
            ? []
            : [
                {
                  title: t('Subscription Plans'),
                  url: '/subscription-plans',
                  icon: CreditCard,
                },
              ]),
        ],
      },
      {
        id: activeOrganizationId ? 'organization' : 'personal',
        title: activeOrganizationId
          ? t('Organization Management')
          : t('Account & Support'),
        items: activeOrganizationId
          ? organizationItems
          : [
              {
                title: t('Friends Hub'),
                url: '/friends-hub',
                icon: UserRoundPlus,
              },
              {
                title: t('Member Tiers'),
                url: '/member-tiers',
                icon: BadgeCheck,
              },
              {
                title: t('Support Tickets'),
                url: '/tickets',
                icon: MessageSquare,
              },
              {
                title: t('Profile'),
                url: '/profile',
                icon: User,
              },
              {
                title: t('Audit Logs'),
                url: '/my-audit',
                icon: ClipboardList,
              },
              ...(organizationsEnabled
                ? [
                    {
                      title: t('Organization Management'),
                      url: '/organizations',
                      icon: Building2,
                    },
                  ]
                : []),
            ],
      },
      {
        id: 'admin',
        title: t('Admin'),
        items: [
          {
            title: t('Channels'),
            url: '/channels',
            icon: Radio,
          },
          {
            title: t('Models'),
            url: '/models/metadata',
            icon: Box,
          },
          {
            title: t('Users'),
            url: '/users',
            icon: Users,
          },
          {
            title: t('Organization directory'),
            url: '/admin-organizations',
            icon: Building2,
            requiredRole: ROLE.SUPER_ADMIN,
          },
          {
            title: t('Tickets'),
            url: '/admin-tickets',
            icon: MessageSquare,
          },
          {
            title: t('Redemption Codes'),
            url: '/redemption-codes',
            icon: Ticket,
          },
          {
            title: t('Subscriptions'),
            url: '/subscriptions',
            icon: CreditCard,
          },
          ...(status?.account_invoicing_admin_enabled === true
            ? [
                {
                  title: t('Invoice management'),
                  url: '/invoice-management' as const,
                  icon: ReceiptText,
                },
              ]
            : []),
          {
            title: t('Email Settings'),
            url: '/email-settings',
            icon: Mail,
          },
          {
            title: t('Task Plugins'),
            url: '/task-plugins',
            icon: Puzzle,
          },
          {
            title: t('System Info'),
            url: '/system-info',
            icon: ServerCog,
            requiredRole: ROLE.SUPER_ADMIN,
          },
          {
            title: t('System Settings'),
            url: '/system-settings/site',
            activeUrls: ['/system-settings'],
            icon: Settings,
            requiredRole: ROLE.SUPER_ADMIN,
          },
        ],
      },
    ],
  }
}
