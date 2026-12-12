package apists2

/*
#include <stdlib.h>
*/
import "C"
import (
	"unsafe"

	"gitlab.pyxdev.fr/noyau/go-libs/apissv8.git/pkg/apicr"
	"gitlab.pyxdev.fr/noyau/go-libs/apissv8.git/pkg/apissv8"
)

var ctx *apissv8.Context

// Charger la DLL STS et l'initialiser
func NewSts(options *apissv8.SsvOptions, logger apissv8.Logger) error {
	var err error
	// affectation de la var locale aux API SSV
	ctx, err = apissv8.DefaultOptions(options, logger, "STS_InitLIB2", "stsw64.dll", "stsosx.framework", "libstslux64.so")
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
	STS_TermLIB()
	// syscall.FreeLibrary(syscall.Handle(ctx.hndl))
}

// récupère le résultat en données GO et libère les données SSV
func extractResult(cr apicr.SsvCR, resultC_Content *byte, resultC_Size uintptr) ([]byte, apicr.SsvCR) {

	if resultC_Content == nil {
		return nil, cr
	}

	defer STS_LibererZoneMem(resultC_Content)
	return C.GoBytes(unsafe.Pointer(resultC_Content), C.int(resultC_Size)), cr // clonage
}
