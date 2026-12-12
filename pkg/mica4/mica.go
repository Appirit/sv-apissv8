package mica4

import (
	"gitlab.pyxdev.fr/noyau/go-libs/apissv8.git/pkg/apissv8"
)

var ctx *apissv8.Context

// Charger la DLL SSV et l'initialiser
func NewMica(options *apissv8.SsvOptions, logger apissv8.Logger) error {
	var err error
	// affectation de la var locale aux API SSV
	ctx, err = apissv8.DefaultOptions(options, logger, "MICA_Init", "mica64.dll", "libmica.framework", "libmica64.so")
	if err == nil {
		// déclancher l'Initlib2()
		if options != nil && options.NoLazyInit {
			ctx.GetProc(apissv8.SentinelNone) // appel qui va déclancher uniquement l'InitLib2() sans appeler de méthode
			return ctx.Err                    // éventuelle erreur
		}
	}

	return err
}

// termine une session avec les API SSV
func Finalize() {
	MICA_Terminer()
	// syscall.FreeLibrary(syscall.Handle(ctx.hndl))
}
