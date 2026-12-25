package operation_setting

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGetQuotaDisplayTypeNormalizesLegacyValues(t *testing.T) {
	original := generalSetting
	t.Cleanup(func() { generalSetting = original })

	generalSetting.CustomCurrencySymbol = "¤"
	generalSetting.CustomCurrencyExchangeRate = 1

	testCases := []struct {
		name       string
		storedType string
		wantType   string
		wantSymbol string
		wantRate   float64
	}{
		{name: "USD", storedType: QuotaDisplayTypeUSD, wantType: QuotaDisplayTypeUSD, wantSymbol: "$", wantRate: 1},
		{name: "CNY", storedType: QuotaDisplayTypeCNY, wantType: QuotaDisplayTypeCNY, wantSymbol: "¥", wantRate: 7},
		{name: "CUSTOM", storedType: QuotaDisplayTypeCustom, wantType: QuotaDisplayTypeCustom, wantSymbol: "¤", wantRate: 1},
		{name: "legacy TOKENS", storedType: "TOKENS", wantType: QuotaDisplayTypeUSD, wantSymbol: "$", wantRate: 1},
		{name: "empty", storedType: "", wantType: QuotaDisplayTypeUSD, wantSymbol: "$", wantRate: 1},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			generalSetting.QuotaDisplayType = tc.storedType

			require.Equal(t, tc.wantType, GetQuotaDisplayType())
			assert.Equal(t, tc.wantSymbol, GetCurrencySymbol())
			assert.Equal(t, tc.wantRate, GetUsdToCurrencyRate(7))
		})
	}
}
