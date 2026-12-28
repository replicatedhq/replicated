package print

import (
	"io"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestLazyTable(t *testing.T) {
	valid := lazyTable("test", "{{.}}")
	a, err := valid()
	require.NoError(t, err)
	b, err := valid()
	require.NoError(t, err)
	require.Same(t, a, b)
	invalid := lazyTable("bad", "{{")
	require.Error(t, invalid.Execute(io.Discard, nil))
}

func TestProductionTableTemplates(t *testing.T) {
	for name, compile := range map[string]table{
		"addonsTmpl":                    addonsTmpl,
		"addonsTmplNoHeader":            addonsTmplNoHeader,
		"appsTmpl":                      appsTmpl,
		"channelAttrsTmpl":              channelAttrsTmpl,
		"channelsTmpl":                  channelsTmpl,
		"clusterVersionsTmpl":           clusterVersionsTmpl,
		"clustersTmplTable":             clustersTmplTable,
		"clustersTmplTableNoHeader":     clustersTmplTableNoHeader,
		"clustersTmplWide":              clustersTmplWide,
		"clustersTmplWideNoHeader":      clustersTmplWideNoHeader,
		"customerAttrsTmpl":             customerAttrsTmpl,
		"customersWithInstancesTmpl":    customersWithInstancesTmpl,
		"customersTmpl":                 customersTmpl,
		"installersTmpl":                installersTmpl,
		"instanceTmpl":                  instanceTmpl,
		"instancesTmpl":                 instancesTmpl,
		"kotsChannelReleasesTmpl":       kotsChannelReleasesTmpl,
		"lintTmpl":                      lintTmpl,
		"modelCollectionsTmpl":          modelCollectionsTmpl,
		"modelsTmpl":                    modelsTmpl,
		"networksTmplTable":             networksTmplTable,
		"networksTmplTableNoHeader":     networksTmplTableNoHeader,
		"networksTmplWide":              networksTmplWide,
		"networksTmplWideNoHeader":      networksTmplWideNoHeader,
		"nodeGroupsTmpl":                nodeGroupsTmpl,
		"notificationEmailActionTmpl":   notificationEmailActionTmpl,
		"notificationEventTypesTmpl":    notificationEventTypesTmpl,
		"notificationEventsTmpl":        notificationEventsTmpl,
		"notificationRetryTmpl":         notificationRetryTmpl,
		"notificationSubscriptionsTmpl": notificationSubscriptionsTmpl,
		"notificationWebhookTestTmpl":   notificationWebhookTestTmpl,
		"policiesTmpl":                  policiesTmpl,
		"portsTmpl":                     portsTmpl,
		"portsTmplNoHeader":             portsTmplNoHeader,
		"registriesTmpl":                registriesTmpl,
		"registryLogsTmpl":              registryLogsTmpl,
		"releaseTmpl":                   releaseTmpl,
		"releasesTmpl":                  releasesTmpl,
		"vmPortsTmpl":                   vmPortsTmpl,
		"vmPortsTmplNoHeader":           vmPortsTmplNoHeader,
		"vmVersionsTmpl":                vmVersionsTmpl,
		"vmsTmplTable":                  vmsTmplTable,
		"vmsTmplTableNoHeader":          vmsTmplTableNoHeader,
		"vmsTmplWide":                   vmsTmplWide,
		"vmsTmplWideNoHeader":           vmsTmplWideNoHeader,
	} {
		_, err := compile()
		require.NoError(t, err, name)
	}
}
