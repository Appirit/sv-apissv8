package mica4

import (
	"github.com/Appirit/sv-apissv9.git/pkg/apissv9"
)

var ctx *apissv9.Context

// Charger la DLL SSV et l'initialiser
func NewMica(options *apissv9.SsvOptions) error {
	var err error
	// affectation de la var locale aux API SSV
	ctx, err = apissv9.DefaultOptions(options, "MICA_Init", "mica64.dll", "libmica.framework", "libmica64.so")
	if err == nil {
		// déclancher l'Initlib2()
		if options != nil && options.NoLazyInit {
			ctx.GetProc(apissv9.SentinelNone) // appel qui va déclancher uniquement l'InitLib2() sans appeler de méthode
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
