package apissv9

import (
	"os"
	"runtime"
	"testing"
)

func TestLocaliserSesamIni(t *testing.T) {
	t.Chdir(t.TempDir())
	dossier, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	const ini = "sesam.ini"
	// \xe9 : octet ANSI, fins de ligne CRLF : le reste du fichier doit être conservé à l'octet près
	source := "; \xe9\r\n[SSV]\r\nRepertoireTable=<local>\\data\r\ntempo=5\r\n[STS]\r\nRepertoireTable=<local>\\data"
	attendu := "; \xe9\r\n[SSV]\r\nRepertoireTable=" + dossier + "\\data\r\ntempo=5\r\n[STS]\r\nRepertoireTable=" + dossier + "\\data"
	if err := os.WriteFile(ini, []byte(source), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := localiserSesamIni(ini); err != nil {
		t.Fatal(err)
	}
	if lu, _ := os.ReadFile(ini); string(lu) != attendu {
		t.Fatalf("contenu : %q", lu)
	}

	// sans balise : pas de réécriture, donc pas d'erreur même en lecture seule
	os.Chmod(ini, 0o444)
	defer os.Chmod(ini, 0o644)
	if err := localiserSesamIni(ini); err != nil {
		t.Fatal(err)
	}
	// fichier absent : laissé à la librairie
	if err := localiserSesamIni("absent.ini"); err != nil {
		t.Fatal(err)
	}
	// balise présente mais fichier non modifiable : erreur
	os.Chmod(ini, 0o644)
	os.WriteFile(ini, []byte(source), 0o644)
	os.Chmod(ini, 0o444)
	if localiserSesamIni(ini) == nil {
		t.Fatal("erreur attendue : fichier en lecture seule")
	}
}

func TestEncoderChemin(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("encodage ANSI propre à Windows")
	}
	if b, err := encoderChemin(`C:\Jérôme`); err != nil || string(b) != "C:\\J\xe9r\xf4me" {
		t.Fatalf("%q, %v", b, err)
	}
	if _, err := encoderChemin(`C:\日本`); err == nil {
		t.Fatal("erreur attendue : caractère hors Windows-1252")
	}
}
