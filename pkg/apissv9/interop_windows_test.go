package apissv9

import (
	"strings"
	"sync"
	"testing"
	"unsafe"

	"github.com/Appirit/sv-apissv9.git/pkg/apicr"
)

// contexte sur kernel32.dll : GetModuleHandleA("inexistant") retourne 0
// et simule une initialisation réussie
func contexteKernel32(t *testing.T) {
	old := ctx
	t.Cleanup(func() { ctx = old })
	ctx = &Context{LibFilename: "kernel32.dll", procnameInit: "GetModuleHandleA", sesamIniFilename: "inexistant"}
}

// Une fonction absente de la librairie doit retourner un code erreur,
// sans empêcher les appels suivants.
func TestFonctionAbsente(t *testing.T) {
	contexteKernel32(t)
	if _, cr := SSV_ChiffrerFacture([]byte{1}); cr == 0 || !strings.Contains(LastError(), "SSV_ChiffrerFacture") {
		t.Errorf("fonction absente : cr=%d err=%q, attendu une erreur", cr, LastError())
	}
	if _, cr := ctx.GetProc("GetTickCount"); cr != 0 {
		t.Errorf("fonction existante refusée après une fonction absente : %s", LastError())
	}
}

// Chaque goroutine doit appeler sa propre fonction, avec son propre code retour.
func TestGoroutines(t *testing.T) {
	contexteKernel32(t)
	var wg sync.WaitGroup
	for g := range 12 {
		wg.Go(func() {
			texte := append([]byte(strings.Repeat("x", g)), 0)
			for range 2000 {
				var cr, attendu apicr.SsvCR
				switch g % 3 {
				case 0:
					proc, _ := ctx.GetProc("lstrlenA")
					cr, attendu = proc.Call1(uintptr(unsafe.Pointer(&texte[0]))), apicr.SsvCR(g)
				case 1:
					proc, _ := ctx.GetProc("MulDiv")
					cr, attendu = proc.Call3(uintptr(g), 100, 1), apicr.SsvCR(g*100)
				case 2:
					_, cr = SSV_ChiffrerFacture([]byte{1})
					attendu = apicr.CrLoadInitLib
				}
				if cr != attendu {
					t.Errorf("goroutine %d : cr=%d, attendu %d", g, cr, attendu)
					return
				}
			}
		})
	}
	wg.Wait()
}
