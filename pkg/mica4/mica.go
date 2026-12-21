package mica4

import (
	"github.com/Appirit/sv-apissv9.git/pkg/apicr"
	"github.com/Appirit/sv-apissv9.git/pkg/apissv9"
)

var ctx *apissv9.Context

// Charger la DLL MICA et l'initialiser.
// À appeler une fois au démarrage, avant de lancer les goroutines qui utilisent les API.
// options.SesamIniFilename est ignoré : MICA_Init attend un T_Init_Liste*, NULL par défaut, et non un chemin.
func NewMica(options *apissv9.SsvOptions) error {
	var opts apissv9.SsvOptions
	if options != nil {
		opts = *options
	}
	opts.SesamIniFilename = apissv9.SentinelNone

	var err error
	ctx, err = apissv9.DefaultOptions(&opts, "MICA_Init", "mica64.dll", "libmica.dylib", "libmica64.so")
	if err != nil {
		return err
	}
	ctx.CrText = crText
	ctx.InitNonBloquant = suiviDeParc
	if opts.NoLazyInit {
		return ctx.Init() // sans appeler de méthode
	}
	return nil
}

// suiviDeParc indique un avertissement sur le fichier ADM : non bloquant selon le manuel (§ 3.1.5)
func suiviDeParc(cr apicr.SsvCR) bool {
	return cr == 0xA20B || cr == 0xA20C
}

// LastError retourne la dernière erreur de chargement, d'initialisation ou de fonction absente des API MICA
func LastError() string { return ctx.LastError() }

// termine une session avec les API MICA
func Finalize() {
	MICA_Terminer()
	// syscall.FreeLibrary(syscall.Handle(ctx.hndl))
}
