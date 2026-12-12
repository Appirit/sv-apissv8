package apissv8

/*
#include <stdlib.h>
*/
import "C"
import (
	"path"
	"path/filepath"
	"runtime"
	"unsafe"

	"gitlab.pyxdev.fr/noyau/go-libs/apissv8.git/pkg/apicr"
)

var ctx *Context

const SentinelNone = "__NONE__"

func DefaultOptions(options *SsvOptions, logger Logger, procnameInit, libWin, libMAC, libLinux string) (*Context, error) {
	if options == nil {
		options = &SsvOptions{}
	}
	// valeurs par défaut
	if options.SesamIniFilename == "" {
		options.SesamIniFilename = "./sesam.ini" // relatif
	}
	var LibFilename string
	switch runtime.GOOS {
	case "windows":
		LibFilename = libWin
		if options.LibPathname == "" {
			options.LibPathname = "lib" // par défaut, les libraries sont dans le dossier relatif : ".\lib\"
		}
	case "darwin":
		LibFilename = libMAC
		if options.LibPathname == "" {
			options.LibPathname = "libm" // par défaut, les libraries sont dans le dossier relatif : ".\libm\"
		}
	default:
		LibFilename = libLinux
		if options.LibPathname == "" {
			options.LibPathname = "libx" // par défaut, les libraries sont dans le dossier relatif : ".\libx\"
		}
	}

	ctx := &Context{
		sesamIniFilename: options.SesamIniFilename,
		Logger:           logger,
		procnameInit:     procnameInit,
		LibFilename:      path.Join(options.LibPathname, LibFilename),
		CrIni:            apicr.CrLoadInitLib, // si cette erreur persiste après le 1er appel => erreur avant Initlib2() / Cf. ctx.err
	}

	// forcer les chemin absolues
	if runtime.GOOS != "windows" {
		var err error
		if ctx.sesamIniFilename != SentinelNone {
			ctx.sesamIniFilename, err = filepath.Abs(ctx.sesamIniFilename)
			if err != nil {
				return nil, err
			}
		}
		ctx.LibFilename, err = filepath.Abs(ctx.LibFilename)
		if err != nil {
			return nil, err
		}
	}
	return ctx, nil
}

// Charger la DLL STS et l'initialiser
func NewSsv(options *SsvOptions, logger Logger) error {
	var err error
	// affectation de la var locale aux API SSV
	ctx, err = DefaultOptions(options, logger, "SSV_InitLIB2", "ssvw64.dll", "ssvsmsosx.framework", "libssvlux64.so")
	if err == nil {
		// déclancher l'Initlib2()
		if options != nil && options.NoLazyInit {
			ctx.GetProc(SentinelNone) // appel qui va déclancher uniquement l'InitLib2() sans appeler de méthode
			return ctx.Err            // éventuelle erreur
		}
	}

	return err
}

// termine une session avec les API SSV
func Finalize() {
	SSV_TermLIB()
	// syscall.FreeLibrary(syscall.Handle(ctx.hndl))
}

// récupère le résultat en données GO et libère les données SSV
func extractResult(cr apicr.SsvCR, resultC_Content *byte, resultC_Size uintptr) ([]byte, apicr.SsvCR) {

	if resultC_Content == nil {
		return nil, cr
	}

	defer SSV_LibererZoneMem(resultC_Content)
	return C.GoBytes(unsafe.Pointer(resultC_Content), C.int(resultC_Size)), cr // clonage
}
