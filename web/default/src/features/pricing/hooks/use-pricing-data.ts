import { useQuery } from '@tanstack/react-query'
/*
Copyright (C) 2023-2026 QuantumNous

This program is free software: you can redistribute it and/or modify
it under the terms of the GNU Affero General Public License as
published by the Free Software Foundation, either version 3 of the
License, or (at your option) any later version.

This program is distributed in the hope that it will be useful,
but WITHOUT ANY WARRANTY; without even the implied warranty of
MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the
GNU Affero General Public License for more details.

You should have received a copy of the GNU Affero General Public License
along with this program. If not, see <https://www.gnu.org/licenses/>.

For commercial licensing, please contact support@quantumnous.com
*/
import { useMemo } from 'react'

import { useActiveOrganizationId } from '@/features/organizations/workspace-store'
import { useStatus } from '@/hooks/use-status'
import { useAuthStore } from '@/stores/auth-store'

import { getPricing } from '../api'
import {
  getPricingQueryKey,
  resolveModelGroupRatios,
} from '../lib/pricing-data'

export function usePricingData(options: { enabled?: boolean } = {}) {
  const { status } = useStatus()
  const userId = useAuthStore((state) => state.auth.user?.id)
  const organizationId = useActiveOrganizationId()

  const { data, isLoading, error, refetch } = useQuery({
    queryKey: getPricingQueryKey(userId, organizationId),
    queryFn: getPricing,
    enabled: options.enabled ?? true,
    staleTime: 5 * 60 * 1000,
  })

  // Ensure rates never reach zero to prevent division errors
  const priceRate = useMemo(
    () => Math.max((status?.price as number) ?? 1, 0.001),
    [status?.price]
  )
  const usdExchangeRate = useMemo(
    () => Math.max((status?.usd_exchange_rate as number) ?? priceRate, 0.001),
    [status?.usd_exchange_rate, priceRate]
  )

  const models = useMemo(() => {
    if (!data?.data || !data?.vendors) return []

    const vendorMap = new Map(data.vendors.map((v) => [v.id, v]))

    return data.data.map((model) => {
      const vendor = model.vendor_id
        ? vendorMap.get(model.vendor_id)
        : undefined
      let availableVendors = model.available_vendors ?? []
      if (availableVendors.length === 0 && vendor) {
        availableVendors = [vendor]
      }
      return {
        ...model,
        key: model.model_name,
        available_vendors: availableVendors,
        vendor_name: availableVendors[0]?.name || vendor?.name,
        vendor_icon: availableVendors[0]?.icon || vendor?.icon,
        vendor_description:
          availableVendors[0]?.description || vendor?.description,
        modelFactorsByGroup: Object.fromEntries(
          Object.entries(data.group_model_ratio ?? {}).flatMap(
            ([group, rules]) =>
              rules[model.model_name] === undefined
                ? []
                : [[group, rules[model.model_name]]]
          )
        ),
        group_ratio: resolveModelGroupRatios(
          model,
          data.group_ratio,
          data.group_model_ratio ?? {}
        ),
      }
    })
  }, [data])

  return {
    models,
    vendors: data?.vendors ?? [],
    groupRatio: data?.group_ratio ?? {},
    usableGroup: data?.usable_group ?? {},
    endpointMap: data?.supported_endpoint ?? {},
    autoGroups: data?.auto_groups ?? [],
    groupModelRatioExpiry: data?.group_model_ratio_expiry ?? {},
    isLoading,
    error,
    refetch,
    priceRate,
    usdExchangeRate,
  }
}
