package remote

import (
	"github.com/sundowndev/phoneinfoga/v2/lib/remote/suppliers"
)

func InitScanners(remote *Library) {
	numverifySupplier := suppliers.NewNumverifySupplier()
	ovhSupplier := suppliers.NewOVHSupplier()

	remote.AddScanner(NewLocalScanner())
	remote.AddScanner(NewGlobalMetadataScanner())
	remote.AddScanner(NewOSINTLinksScanner())
	remote.AddScanner(NewGoogleSearchScanner())
	remote.AddScanner(NewOVHScanner(ovhSupplier))
	remote.AddScanner(NewNumLookupAPIScanner(nil))
	remote.AddScanner(NewVeriphoneScanner(nil))
	remote.AddScanner(NewAbstractAPIScanner(nil))
	remote.AddScanner(NewIPQualityScoreScanner(nil))
	remote.AddScanner(NewTwilioScanner(nil))
	remote.AddScanner(NewNumverifyScanner(numverifySupplier))
	remote.AddScanner(NewGoogleCSEScanner(nil))

	remote.LoadPlugins()
}
