package apissv9

/*
#include <stdlib.h>
#include <stdio.h>
#include "interop.h"

#ifdef _WIN32
static void getLastError(const char *prefix, void* errorBuffer, size_t soerrorBuffer)
{
	if (errorBuffer && soerrorBuffer)
        *(char*)errorBuffer=0;

	DWORD errorCode = GetLastError();
    if (errorCode == 0) {
		snprintf(errorBuffer, soerrorBuffer,"%s : GetLastError()==0", prefix);
        return;
    }

    char *messageBuffer = NULL;

    FormatMessageA(
        FORMAT_MESSAGE_ALLOCATE_BUFFER |
        FORMAT_MESSAGE_FROM_SYSTEM |
        FORMAT_MESSAGE_IGNORE_INSERTS,
        NULL,
        errorCode,
        MAKELANGID(LANG_NEUTRAL, SUBLANG_DEFAULT),
        (LPSTR)&messageBuffer,
        0,
        NULL
    );

	snprintf(errorBuffer, soerrorBuffer,"%s : %s", prefix, messageBuffer);

    LocalFree(messageBuffer);
}

#else

static void getLastError(const char *prefix, void* errorBuffer, size_t soerrorBuffer)
{
	if (errorBuffer && soerrorBuffer) {
        *(char*)errorBuffer=0;
		const char *error = dlerror();
        if (error) {
            snprintf(errorBuffer, soerrorBuffer, "%s: %s", prefix, error);
        }
	}
}
#endif

// En cas d'échec, le libellé de l'erreur est écrit dans err : il doit être lu
// dans le même appel C, car GetLastError() et dlerror() sont propres au thread.
void* load_library(const char *path, char *err, size_t soerr)
{
	LIB_HANDLE handle = LOAD_LIB(path);
	if (!handle)
		getLastError("Dll Open", err, soerr);
	return (void*)handle;
}

void* get_symbol(void *handle, const char *name, char *err, size_t soerr)
{
	void *fn = (void*)GET_SYM((LIB_HANDLE)handle, name);
	if (!fn)
		getLastError(name, err, soerr);
	return fn;
}

// Appel d'une fonction sans arguments
intptr_t call0(void *fn)
{
    return ((intptr_t (*)(void))fn)();
}

// Appel d'une fonction avec 1 à 6 arguments
intptr_t call1(void *fn, intptr_t a1)
{
    return ((intptr_t (*)(intptr_t))fn)(a1);
}

intptr_t call2(void *fn, intptr_t a1, intptr_t a2)
{
    return ((intptr_t (*)(intptr_t, intptr_t))fn)(a1, a2);
}

intptr_t call3(void *fn, intptr_t a1, intptr_t a2, intptr_t a3)
{
    return ((intptr_t (*)(intptr_t, intptr_t, intptr_t))fn)(a1, a2, a3);
}

intptr_t call4(void *fn, intptr_t a1, intptr_t a2, intptr_t a3, intptr_t a4)
{
    return ((intptr_t (*)(intptr_t, intptr_t, intptr_t, intptr_t))fn)(a1, a2, a3, a4);
}

intptr_t call5(void *fn, intptr_t a1, intptr_t a2, intptr_t a3, intptr_t a4, intptr_t a5)
{
    return ((intptr_t (*)(intptr_t, intptr_t, intptr_t, intptr_t, intptr_t))fn)(a1, a2, a3, a4, a5);
}

intptr_t call6(void *fn, intptr_t a1, intptr_t a2, intptr_t a3, intptr_t a4, intptr_t a5, intptr_t a6)
{
    return ((intptr_t (*)(intptr_t, intptr_t, intptr_t, intptr_t, intptr_t, intptr_t))fn)(a1, a2, a3, a4, a5, a6);
}

intptr_t call7(void *fn, intptr_t a1, intptr_t a2, intptr_t a3, intptr_t a4, intptr_t a5, intptr_t a6, intptr_t a7)
{
    return ((intptr_t (*)(intptr_t, intptr_t, intptr_t, intptr_t, intptr_t, intptr_t, intptr_t))fn)(a1, a2, a3, a4, a5, a6, a7);
}
intptr_t call8(void *fn, intptr_t a1, intptr_t a2, intptr_t a3, intptr_t a4, intptr_t a5, intptr_t a6, intptr_t a7, intptr_t a8)
{
    return ((intptr_t (*)(intptr_t, intptr_t, intptr_t, intptr_t, intptr_t, intptr_t, intptr_t, intptr_t))fn)(a1, a2, a3, a4, a5, a6, a7, a8);
}
intptr_t call9(void *fn, intptr_t a1, intptr_t a2, intptr_t a3, intptr_t a4, intptr_t a5, intptr_t a6, intptr_t a7, intptr_t a8, intptr_t a9)
{
    return ((intptr_t (*)(intptr_t, intptr_t, intptr_t, intptr_t, intptr_t, intptr_t, intptr_t, intptr_t, intptr_t))fn)(a1, a2, a3, a4, a5, a6, a7, a8, a9);
}
intptr_t call10(void *fn, intptr_t a1, intptr_t a2, intptr_t a3, intptr_t a4, intptr_t a5, intptr_t a6, intptr_t a7, intptr_t a8, intptr_t a9, intptr_t a10)
{
    return ((intptr_t (*)(intptr_t, intptr_t, intptr_t, intptr_t, intptr_t, intptr_t, intptr_t, intptr_t, intptr_t, intptr_t))fn)(a1, a2, a3, a4, a5, a6, a7, a8, a9, a10);
}

*/
import "C"

import (
	"errors"
	"sync"
	"unsafe"

	"github.com/Appirit/sv-apissv9.git/pkg/apicr"
)

// verrou sérialise les appels aux librairies SSV, SRT, STS et MICA : rien ne garantit
// qu'elles acceptent des appels simultanés, et elles partagent des modules et les lecteurs.
var verrou sync.Mutex

// Proc est une fonction d'une librairie, obtenue par GetProc
type Proc struct {
	fn         unsafe.Pointer
	sansVerrou bool
}

// SansVerrou retourne la même fonction, appelée sans attendre ni bloquer les autres appels.
// Réservé aux fonctions qui attendent un évènement.
func (p Proc) SansVerrou() Proc {
	p.sansVerrou = true
	return p
}

func (p Proc) lock() {
	if !p.sansVerrou {
		verrou.Lock()
	}
}

func (p Proc) unlock() {
	if !p.sansVerrou {
		verrou.Unlock()
	}
}

func (ctx *Context) openLibrary() error {
	cpath := C.CString(ctx.LibFilename)
	defer C.free(unsafe.Pointer(cpath))

	var errRes [1024]C.char
	ctx.handle = C.load_library(cpath, &errRes[0], C.size_t(len(errRes)))
	if ctx.handle == nil {
		return errors.New(C.GoString(&errRes[0]))
	}
	return nil
}

// getSymbol retourne la fonction name de la librairie de ce contexte (SSV, SRT, STS ou MICA)
func (ctx *Context) getSymbol(name string) (Proc, error) {
	cname := C.CString(name)
	defer C.free(unsafe.Pointer(cname))

	var errRes [1024]C.char
	fn := C.get_symbol(ctx.handle, cname, &errRes[0], C.size_t(len(errRes)))
	if fn == nil {
		return Proc{}, errors.New(C.GoString(&errRes[0]))
	}
	return Proc{fn: fn}, nil
}

// Init charge la librairie et appelle sa fonction d'initialisation, une seule fois.
// Les appels suivants retournent le même résultat.
func (ctx *Context) Init() error {
	ctx.once.Do(func() {
		ctx.initCr = apicr.CrLoadInitLib // erreur avant l'appel de la fonction d'initialisation
		if ctx.initErr = ctx.openLibrary(); ctx.initErr != nil {
			return
		}
		proc, err := ctx.getSymbol(ctx.procnameInit)
		if err != nil {
			ctx.initErr = err
			return
		}

		var csesamIniFilename *C.char = nil
		if ctx.sesamIniFilename != SentinelNone {
			if ctx.initErr = localiserSesamIni(ctx.sesamIniFilename); ctx.initErr != nil {
				return
			}
			csesamIniFilename = C.CString(ctx.sesamIniFilename)
			defer C.free(unsafe.Pointer(csesamIniFilename))
		}
		ctx.initCr = proc.Call1(uintptr(unsafe.Pointer(csesamIniFilename)))
		if ctx.initCr != 0 && ctx.InitNonBloquant != nil && ctx.InitNonBloquant(ctx.initCr) {
			ctx.initCr = 0
		}
		if ctx.initCr != 0 {
			crText := apicr.CrText
			if ctx.CrText != nil {
				crText = ctx.CrText
			}
			ctx.initErr = errors.New(crText(ctx.initCr))
		}
	})
	return ctx.initErr
}

// GetProc initialise la librairie au 1er appel, puis retourne la fonction procName.
// En cas d'échec, le code retour est toujours différent de 0 et LastError() en donne la cause.
// Une fonction absente de la librairie n'empêche pas les appels suivants.
func (ctx *Context) GetProc(procName string) (Proc, apicr.SsvCR) {
	if err := ctx.Init(); err != nil {
		ctx.lastErr.Store(&err)
		return Proc{}, ctx.initCr
	}
	proc, err := ctx.getSymbol(procName)
	if err != nil {
		ctx.lastErr.Store(&err)
		return Proc{}, apicr.CrLoadInitLib
	}
	return proc, 0
}

// LastError retourne la dernière erreur de chargement, d'initialisation ou de fonction absente
// des API SSV, toutes goroutines confondues. Elle n'est pas effacée par un appel réussi.
func LastError() string { return ctx.LastError() }

// LastError retourne la dernière erreur de chargement, d'initialisation ou de fonction absente de ce contexte
func (ctx *Context) LastError() string {
	if err := ctx.lastErr.Load(); err != nil {
		return (*err).Error()
	}
	return ""
}

// Les fonctions CallN reçoivent des pointeurs convertis en uintptr. La directive
// go:uintptrescapes place les variables pointées sur le tas et les garde en vie pendant l'appel,
// à condition que la conversion uintptr(unsafe.Pointer(...)) soit écrite dans la liste d'arguments.

func (p Proc) Call0() apicr.SsvCR {
	p.lock()
	defer p.unlock()
	return apicr.SsvCR(C.call0(p.fn))
}

//go:uintptrescapes
func (p Proc) Call1(a1 uintptr) apicr.SsvCR {
	p.lock()
	defer p.unlock()
	return apicr.SsvCR(C.call1(p.fn, C.intptr_t(a1)))
}

//go:uintptrescapes
func (p Proc) Call2(a1, a2 uintptr) apicr.SsvCR {
	p.lock()
	defer p.unlock()
	return apicr.SsvCR(C.call2(p.fn, C.intptr_t(a1), C.intptr_t(a2)))
}

//go:uintptrescapes
func (p Proc) Call3(a1, a2, a3 uintptr) apicr.SsvCR {
	p.lock()
	defer p.unlock()
	return apicr.SsvCR(C.call3(p.fn, C.intptr_t(a1), C.intptr_t(a2), C.intptr_t(a3)))
}

//go:uintptrescapes
func (p Proc) Call4(a1, a2, a3, a4 uintptr) apicr.SsvCR {
	p.lock()
	defer p.unlock()
	return apicr.SsvCR(C.call4(p.fn, C.intptr_t(a1), C.intptr_t(a2), C.intptr_t(a3), C.intptr_t(a4)))
}

//go:uintptrescapes
func (p Proc) Call5(a1, a2, a3, a4, a5 uintptr) apicr.SsvCR {
	p.lock()
	defer p.unlock()
	return apicr.SsvCR(C.call5(p.fn, C.intptr_t(a1), C.intptr_t(a2), C.intptr_t(a3), C.intptr_t(a4), C.intptr_t(a5)))
}

//go:uintptrescapes
func (p Proc) Call6(a1, a2, a3, a4, a5, a6 uintptr) apicr.SsvCR {
	p.lock()
	defer p.unlock()
	return apicr.SsvCR(C.call6(p.fn, C.intptr_t(a1), C.intptr_t(a2), C.intptr_t(a3), C.intptr_t(a4), C.intptr_t(a5), C.intptr_t(a6)))
}

//go:uintptrescapes
func (p Proc) Call7(a1, a2, a3, a4, a5, a6, a7 uintptr) apicr.SsvCR {
	p.lock()
	defer p.unlock()
	return apicr.SsvCR(C.call7(p.fn, C.intptr_t(a1), C.intptr_t(a2), C.intptr_t(a3), C.intptr_t(a4), C.intptr_t(a5), C.intptr_t(a6), C.intptr_t(a7)))
}

//go:uintptrescapes
func (p Proc) Call8(a1, a2, a3, a4, a5, a6, a7, a8 uintptr) apicr.SsvCR {
	p.lock()
	defer p.unlock()
	return apicr.SsvCR(C.call8(p.fn, C.intptr_t(a1), C.intptr_t(a2), C.intptr_t(a3), C.intptr_t(a4), C.intptr_t(a5), C.intptr_t(a6), C.intptr_t(a7), C.intptr_t(a8)))
}

//go:uintptrescapes
func (p Proc) Call9(a1, a2, a3, a4, a5, a6, a7, a8, a9 uintptr) apicr.SsvCR {
	p.lock()
	defer p.unlock()
	return apicr.SsvCR(C.call9(p.fn, C.intptr_t(a1), C.intptr_t(a2), C.intptr_t(a3), C.intptr_t(a4), C.intptr_t(a5), C.intptr_t(a6), C.intptr_t(a7), C.intptr_t(a8), C.intptr_t(a9)))
}

//go:uintptrescapes
func (p Proc) Call10(a1, a2, a3, a4, a5, a6, a7, a8, a9, a10 uintptr) apicr.SsvCR {
	p.lock()
	defer p.unlock()
	return apicr.SsvCR(C.call10(p.fn, C.intptr_t(a1), C.intptr_t(a2), C.intptr_t(a3), C.intptr_t(a4), C.intptr_t(a5), C.intptr_t(a6), C.intptr_t(a7), C.intptr_t(a8), C.intptr_t(a9), C.intptr_t(a10)))
}
