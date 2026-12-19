package apissv8

import (
	"sync"

	"github.com/Appirit/sv-apissv8.git/pkg/apicr"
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

// Logger trace les appels d'API : Trace est appelée en début d'API,
// la fonction retournée en fin d'API (code retour et données en sortie).
type Logger interface {
	Trace(api, method, params string, in []byte) (end func(cr string, out []byte))
}

func noTrace(string, []byte) {}

// Trace démarre une trace si un Logger est fourni ; la fonction retournée la termine.
func (c *Context) Trace(api, method, params string, in []byte) func(cr string, out []byte) {
	if c == nil || c.Logger == nil {
		return noTrace
	}
	return c.Logger.Trace(api, method, params, in)
}
