package apissv9

import (
	"sync"
	"sync/atomic"
	"unsafe"

	"github.com/Appirit/sv-apissv9.git/pkg/apicr"
)

// définition des ressources lecteurs nécessaires aux API SV
type LecteurCartes struct {
	NomRessourcePS     string
	NomRessourceVitale string
	// NomRessourceLecteur uintptr
}

// Context est utilisable par plusieurs goroutines
type Context struct {
	sesamIniFilename string
	LibFilename      string
	procnameInit     string
	CrText           func(apicr.SsvCR) string // [facultatif] libellé des codes retour, si différent de apicr.CrText
	InitNonBloquant  func(apicr.SsvCR) bool   // [facultatif] avertissements de l'initialisation à ignorer
	handle           unsafe.Pointer           // librairie chargée, propre à chaque API
	once             sync.Once
	initErr          error                 // résultat de Init, figé ensuite
	initCr           apicr.SsvCR           // idem
	lastErr          atomic.Pointer[error] // cf. LastError
}

// type Context struct {
// 	hndl   syscall.Handle
// 	logger Logger // peut être ajouté/supprimé au grès du débugage nécessaire
// }

// options d'initialisation des API
type SsvOptions struct {
	SesamIniFilename string // [facultatif] Filename du "sesam.ini", default=./data/sesam.ini ; <local> y est remplacé par le dossier courant
	NoLazyInit       bool   // initialisation l'instanciation (si err lors chargement, apparait desuite)
}

// Logger trace les appels d'API : Trace est appelée en début d'API,
// la fonction retournée en fin d'API (code retour et données en sortie).
// Le Logger doit accepter les appels simultanés si les API sont utilisées par plusieurs goroutines.
type Logger interface {
	Trace(api, method, params string, in []byte) (end func(cr string, out []byte))
}

func noTrace(string, []byte) {}

// logger statique, partagé par toutes les API (SSV, SRT, STS, MICA)
var logger atomic.Pointer[Logger]

// SetLogger définit (ou supprime avec nil) le Logger utilisé par toutes les API.
// Peut être appelé à tout moment, avant ou après NewSsv/NewSrt/NewSts/NewMica,
// pour ajouter/supprimer les traces au gré du débogage nécessaire.
func SetLogger(l Logger) {
	if l == nil {
		logger.Store(nil)
		return
	}
	logger.Store(&l)
}

// GetLogger retourne le Logger courant, ou nil si aucun n'est défini.
func GetLogger() Logger {
	if l := logger.Load(); l != nil {
		return *l
	}
	return nil
}

// Trace démarre une trace si un Logger est défini ; la fonction retournée la termine.
func (c *Context) Trace(api, method, params string, in []byte) func(cr string, out []byte) {
	l := GetLogger()
	if l == nil {
		return noTrace
	}
	return l.Trace(api, method, params, in)
}
