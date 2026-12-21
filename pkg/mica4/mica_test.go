package mica4

import (
	"strings"
	"testing"

	"github.com/Appirit/sv-apissv9.git/pkg/apicr"
)

// les libellés 0x9nnn et 0xAnnn de MICA ne sont pas ceux des SSV
func TestToError(t *testing.T) {
	for cr, attendu := range map[apicr.SsvCR]string{
		0xA007: "Carte Vitale absente",
		0xA20C: "159.adm",
		0x9010: "PC/SC",
	} {
		if err := ToError(cr); err == nil || !strings.Contains(err.Error(), attendu) {
			t.Errorf("ToError(0x%X) = %v, attendu %q", cr, err, attendu)
		}
	}
	if err := ToError(0); err != nil {
		t.Errorf("ToError(0) = %v, attendu nil", err)
	}
}

// ces tailles doivent être refusées sans appeler MICA, qui ne signerait rien ou des données tronquées
func TestSignatureTaille(t *testing.T) {
	for _, taille := range []int{0, 257, 65536 + 20} {
		if _, _, cr := MICA_SignatureVitale("", IdSig_AMO, make([]byte, taille)); cr != errTailleDonnees {
			t.Errorf("taille %d : cr=0x%X, attendu 0x%X", taille, cr, errTailleDonnees)
		}
	}
}
