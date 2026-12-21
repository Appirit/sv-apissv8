module github.com/Appirit/sv-apissv9.git

go 1.27.5

require (
	github.com/Appirit/sv-cryptolibcps.git v0.0.2
	github.com/Appirit/sv-ssvutils.git v0.0.3
	github.com/Appirit/sv-testdata v1.0.0
	golang.org/x/term v0.49.0
)

require (
	github.com/miekg/pkcs11 v1.1.1 // indirect
	golang.org/x/sys v0.51.0 // indirect
)

// Ressources gitlab.pyxdev.fr/noyau/go-libs résolues localement
replace (
	github.com/Appirit/sv-annexe2.git => ../annexe2
	github.com/Appirit/sv-cerfa.git => ../cerfa
	github.com/Appirit/sv-crypto11.git => ../crypto11
	github.com/Appirit/sv-cryptolibcps.git => ../cryptolibcps
	github.com/Appirit/sv-pyxcorelib => ../pyxcorelib
	github.com/Appirit/sv-ssvutils.git => ../ssvutils
	github.com/Appirit/sv-tabexport.git => ../tabexport
	github.com/Appirit/sv-testdata => ../testdata
	github.com/Appirit/sv-tlsi.git => ../tlsi
)
