package apissv8

import (
	"sync"

	"gitlab.pyxdev.fr/noyau/go-libs/apissv8.git/pkg/apicr"
)

// définition des ressources lecteurs nécessaires aux API SV
type LecteurCartes struct {
	NomRessourcePS     string
	NomRessourceVitale string
	// NomRessourceLecteur uintptr
}

type Context struct {
	sesamIniFilename string
	LibFilename      string
	procnameInit     string
	once             sync.Once
	Err              error
	CrIni            apicr.SsvCR
	Logger           Logger // peut être ajouté/supprimé au grès du débugage nécessaire
}

// type Context struct {
// 	hndl   syscall.Handle
// 	logger Logger // peut être ajouté/supprimé au grès du débugage nécessaire
// }

// options d'initialisation des API
type SsvOptions struct {
	SesamIniFilename string // [facultatif] Filename du "sesam.ini", default=./sesam.ini
	LibPathname      string // [facultatif] répertoire des Dynamic Libraries, default=lib
	NoLazyInit       bool   // initialisation l'instanciation (si err lors chargement, apparait desuite)
}

// interface de définition des méthodes de débugage nécessaires
type Logger interface {
	Debug(params ...any)
	Info(params ...any)
	// méthode appelée en début d'API
	TraceStart(api string, methodName string, params string, in []byte)
	// méthode appelée en fin d'API
	TraceEnd(api string, methodName string, params string, in []byte, crText string, out []byte)
}
