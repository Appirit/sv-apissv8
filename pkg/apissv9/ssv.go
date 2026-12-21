package apissv9

/*
#include <stdlib.h>
*/
import "C"
import (
	"path"
	"path/filepath"
	"runtime"
	"unsafe"

	"github.com/Appirit/sv-apissv9.git/pkg/apicr"
)

var ctx *Context

const SentinelNone = "__NONE__"

// libDir : dossier des librairies SSV, SRT, STS et MICA, relatif au dossier courant (identique pour tous les OS)
const libDir = "lib"

func DefaultOptions(options *SsvOptions, procnameInit, libWin, libMAC, libLinux string) (*Context, error) {
	if options == nil {
		options = &SsvOptions{}
	}
	// valeurs par défaut
	if options.SesamIniFilename == "" {
		options.SesamIniFilename = "./data/sesam.ini" // relatif
	}
	var libFilename string
	switch runtime.GOOS {
	case "windows":
		libFilename = libWin
	case "darwin":
		libFilename = libMAC
	default:
		libFilename = libLinux
	}

	ctx := &Context{
		sesamIniFilename: options.SesamIniFilename,
		procnameInit:     procnameInit,
		LibFilename:      path.Join(libDir, libFilename),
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

// Charger la DLL SSV et l'initialiser.
// À appeler une fois au démarrage, avant de lancer les goroutines qui utilisent les API.
func NewSsv(options *SsvOptions) error {
	var err error
	// affectation de la var locale aux API SSV
	ctx, err = DefaultOptions(options, "SSV_InitLIB2", "ssvw64.dll", "ssvsmsosx.framework", "libssvlux64.so")
	if err == nil {
		// déclancher l'Initlib2()
		if options != nil && options.NoLazyInit {
			return ctx.Init() // sans appeler de méthode
		}
	}

	return err
}

// termine une session avec les API SSV.
// À appeler quand plus aucun appel n'est en cours, y compris SSV_AttendreEvenementCarte.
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
