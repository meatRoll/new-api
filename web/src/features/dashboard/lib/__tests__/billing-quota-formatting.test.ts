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
import { afterEach, beforeEach, describe, expect, test } from 'vitest'

import {
  processChartData,
  processUserChartData,
} from '@/features/dashboard/lib'
import { formatBillingQuota } from '@/lib/format'
import {
  DEFAULT_CURRENCY_CONFIG,
  useSystemConfigStore,
} from '@/stores/system-config-store'

function useUsdDisplay() {
  useSystemConfigStore.getState().setConfig({
    currency: {
      ...DEFAULT_CURRENCY_CONFIG,
      quotaPerUnit: 500000,
      quotaDisplayType: 'USD',
    },
  })
}

describe('dashboard quota cost formatting', () => {
  beforeEach(() => {
    useSystemConfigStore.setState(useSystemConfigStore.getInitialState(), true)
    useUsdDisplay()
  })

  afterEach(() => {
    useSystemConfigStore.setState(useSystemConfigStore.getInitialState(), true)
  })

  test('formats raw quota as configured currency', () => {
    expect(formatBillingQuota(171772700)).toBe('$343.55')
  })

  test('renders model quota totals and tooltips in currency', () => {
    const chartData = processChartData(
      [
        {
          created_at: 1,
          model_name: 'deepseek-v4.1-flash',
          quota: 171772700,
          count: 104,
          token_used: 4580265,
        },
      ],
      'hour',
      (key) => key,
      undefined,
      'quota'
    )

    expect(chartData.totalQuotaDisplay).toBe('$343.55')
    const pie = chartData.spec_pie as {
      tooltip?: {
        mark?: {
          content?: Array<{
            value?: (datum: Record<string, unknown>) => string
          }>
        }
      }
    }
    expect(
      pie.tooltip?.mark?.content?.[0]?.value?.({
        type: 'deepseek-v4.1-flash',
        value: 2857500,
      })
    ).toBe('$5.715')
  })

  test('renders user quota chart totals in currency', () => {
    const chartData = processUserChartData(
      [
        {
          created_at: 1,
          username: 'chenshiman',
          quota: 2857500,
          token_used: 100,
        },
      ],
      'hour',
      (key) => key,
      10,
      'quota'
    )
    const rank = chartData.spec_user_rank as {
      title?: { subtext?: string }
    }

    expect(rank.title?.subtext).toBe('Total: $5.72')
  })
})
