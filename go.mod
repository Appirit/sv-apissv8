module gitlab.pyxdev.fr/noyau/go-libs/apissv8.git

go 1.27.5

require (
	gitlab.pyxdev.fr/noyau/go-libs/cryptolibcps.git v0.0.2
	gitlab.pyxdev.fr/noyau/go-libs/ssvutils.git v0.0.3
	gitlab.pyxdev.fr/noyau/go-libs/testdata v1.0.0
)

require github.com/miekg/pkcs11 v1.1.1 // indirect

// Ressources gitlab.pyxdev.fr/noyau/go-libs résolues localement
replace (
	gitlab.pyxdev.fr/noyau/go-libs/annexe2.git => ../annexe2
	gitlab.pyxdev.fr/noyau/go-libs/cerfa.git => ../cerfa
	gitlab.pyxdev.fr/noyau/go-libs/crypto11.git => ../crypto11
	gitlab.pyxdev.fr/noyau/go-libs/cryptolibcps.git => ../cryptolibcps
	gitlab.pyxdev.fr/noyau/go-libs/pyxcorelib => ../pyxcorelib
	gitlab.pyxdev.fr/noyau/go-libs/ssvutils.git => ../ssvutils
	gitlab.pyxdev.fr/noyau/go-libs/tabexport.git => ../tabexport
	gitlab.pyxdev.fr/noyau/go-libs/testdata => ../testdata
	gitlab.pyxdev.fr/noyau/go-libs/tlsi.git => ../tlsi
)
