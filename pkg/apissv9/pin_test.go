package apissv9

import (
	"bytes"
	"testing"
	"unsafe"
)

func TestCPin(t *testing.T) {
	for _, pin := range [][]byte{[]byte("1234"), {}} {
		c := newCPin(pin)
		got := unsafe.Slice((*byte)(unsafe.Pointer(c.p)), len(pin)+1)
		if !bytes.Equal(got[:len(pin)], pin) || got[len(pin)] != 0 {
			t.Errorf("newCPin(%q) = %q, attendu le code terminé par un zéro", pin, got)
		}
		c.free()
	}
}

// un code nil doit être transmis comme pointeur NULL (code déjà présenté à la Cryptolib)
func TestCPinNil(t *testing.T) {
	c := newCPin(nil)
	if c.p != nil || c.ptr() != 0 {
		t.Errorf("newCPin(nil) = %p, attendu NULL", c.p)
	}
	c.free() // ne doit pas planter
}
