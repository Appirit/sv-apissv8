package apissv9

/*
#include <stdlib.h>
#include <string.h>

// Efface puis libère une zone : l'écriture volatile empêche le compilateur
// C de supprimer l'effacement d'une mémoire libérée juste après.
static void ssv_wipe_free(char* p, size_t n) {
	volatile char* v = p;
	while (n--) *v++ = 0;
	free(p);
}
*/
import "C"
import "unsafe"

// Code porteur en mémoire C : copie terminée par un zéro, à effacer par free().
// Le code est reçu en []byte (jamais en string, non effaçable) pour que
// l'appelant puisse lui aussi effacer sa copie après l'appel.
// Un code nil est transmis comme pointeur NULL : les API SSV utilisent alors
// le code porteur déjà présenté à la Cryptolib CPS (pas de nouvelle saisie).
type cPin struct {
	p *C.char
	n C.size_t
}

func newCPin(pin []byte) cPin {
	if pin == nil {
		return cPin{} // NULL
	}
	n := C.size_t(len(pin) + 1)
	p := (*C.char)(C.malloc(n))
	b := unsafe.Slice((*byte)(unsafe.Pointer(p)), int(n))
	copy(b, pin)
	b[len(pin)] = 0
	return cPin{p: p, n: n}
}

func (c cPin) ptr() uintptr { return uintptr(unsafe.Pointer(c.p)) }

// Efface et libère la copie C du code porteur
func (c cPin) free() {
	if c.p != nil {
		C.ssv_wipe_free(c.p, c.n)
	}
}
