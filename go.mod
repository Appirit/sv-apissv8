module gitlab.pyxdev.fr/noyau/go-libs/apissv8.git

go 1.25.1

require (
	gitlab.pyxdev.fr/noyau/go-libs/cryptolibcps.git v0.0.2
	gitlab.pyxdev.fr/noyau/go-libs/ssvutils.git v0.0.3
	gitlab.pyxdev.fr/noyau/go-libs/testdata v1.0.0
)

require github.com/miekg/pkcs11 v1.1.1 // indirect

replace gitlab.pyxdev.fr/noyau/go-libs/cryptolibcps => ../cryptolibcps

replace gitlab.pyxdev.fr/noyau/go-libs/testdata => ../testdata
