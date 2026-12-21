package apissv9

/*
#include <stdlib.h>
#include <stdio.h>
#include "interop.h"

#ifdef _WIN32
DWORD errorCode;

void lastError() { errorCode = GetLastError(); }

void getLastError(const char *prefix, void* errorBuffer, size_t soerrorBuffer)
{
	if (errorBuffer && soerrorBuffer)
        *(char*)errorBuffer=0;

	// DWORD errorCode = GetLastError();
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

const char *error;

void lastError() { error = dlerror(); }

void getLastError(const char *prefix, void* errorBuffer, size_t soerrorBuffer)
{
	if (errorBuffer && soerrorBuffer) {
        *(char*)errorBuffer=0;
		// const char *error = dlerror();
        if (error) {
            snprintf(errorBuffer, soerrorBuffer, "%s: %s", prefix, error);
        }
	}
}
#endif

void* load_library(const char *path)
{
	LIB_HANDLE handle = LOAD_LIB(path);
	lastError();
	return (void*)handle;
}

void *fn;

void* get_symbol(void *handle, const char *name)
{
	if (handle) {
		fn = GET_SYM((LIB_HANDLE)handle, name);
		lastError();
	} else
		fn = 0;
	return fn;
}

// Appel d'une fonction sans arguments
intptr_t call0()
{
    return ((intptr_t (*)(void))fn)();
}

// Appel d'une fonction avec 1 à 6 arguments
intptr_t call1(intptr_t a1)
{
    return ((intptr_t (*)(intptr_t))fn)(a1);
}

intptr_t call2(intptr_t a1, intptr_t a2)
{
    return ((intptr_t (*)(intptr_t, intptr_t))fn)(a1, a2);
}

intptr_t call3(intptr_t a1, intptr_t a2, intptr_t a3)
{
    return ((intptr_t (*)(intptr_t, intptr_t, intptr_t))fn)(a1, a2, a3);
}

intptr_t call4(intptr_t a1, intptr_t a2, intptr_t a3, intptr_t a4)
{
    return ((intptr_t (*)(intptr_t, intptr_t, intptr_t, intptr_t))fn)(a1, a2, a3, a4);
}

intptr_t call5(intptr_t a1, intptr_t a2, intptr_t a3, intptr_t a4, intptr_t a5)
{
    return ((intptr_t (*)(intptr_t, intptr_t, intptr_t, intptr_t, intptr_t))fn)(a1, a2, a3, a4, a5);
}

intptr_t call6(intptr_t a1, intptr_t a2, intptr_t a3, intptr_t a4, intptr_t a5, intptr_t a6)
{
    return ((intptr_t (*)(intptr_t, intptr_t, intptr_t, intptr_t, intptr_t, intptr_t))fn)(a1, a2, a3, a4, a5, a6);
}

intptr_t call7(intptr_t a1, intptr_t a2, intptr_t a3, intptr_t a4, intptr_t a5, intptr_t a6, intptr_t a7)
{
    return ((intptr_t (*)(intptr_t, intptr_t, intptr_t, intptr_t, intptr_t, intptr_t, intptr_t))fn)(a1, a2, a3, a4, a5, a6, a7);
}
intptr_t call8(intptr_t a1, intptr_t a2, intptr_t a3, intptr_t a4, intptr_t a5, intptr_t a6, intptr_t a7, intptr_t a8)
{
    return ((intptr_t (*)(intptr_t, intptr_t, intptr_t, intptr_t, intptr_t, intptr_t, intptr_t, intptr_t))fn)(a1, a2, a3, a4, a5, a6, a7, a8);
}
intptr_t call9(intptr_t a1, intptr_t a2, intptr_t a3, intptr_t a4, intptr_t a5, intptr_t a6, intptr_t a7, intptr_t a8, intptr_t a9)
{
    return ((intptr_t (*)(intptr_t, intptr_t, intptr_t, intptr_t, intptr_t, intptr_t, intptr_t, intptr_t, intptr_t))fn)(a1, a2, a3, a4, a5, a6, a7, a8, a9);
}
intptr_t call10(intptr_t a1, intptr_t a2, intptr_t a3, intptr_t a4, intptr_t a5, intptr_t a6, intptr_t a7, intptr_t a8, intptr_t a9, intptr_t a10)
{
    return ((intptr_t (*)(intptr_t, intptr_t, intptr_t, intptr_t, intptr_t, intptr_t, intptr_t, intptr_t, intptr_t, intptr_t))fn)(a1, a2, a3, a4, a5, a6, a7, a8, a9, a10);
}

*/
import "C"

import (
	"errors"
	"unsafe"

	"github.com/Appirit/sv-apissv9.git/pkg/apicr"
)

func (ctx *Context) openLibrary() bool {
	if ctx.LibFilename != "" {

		cpath := C.CString(ctx.LibFilename)
		defer C.free(unsafe.Pointer(cpath))
		ctx.handle = C.load_library(cpath)
		if ctx.handle != nil {
			return true // OK
		}

		var errRes [1024]byte
		prefix := C.CString("Dll Open")
		defer C.free(unsafe.Pointer(prefix))
		C.getLastError(prefix, unsafe.Pointer(&errRes[0]), C.size_t(len(errRes)))
		ctx.Err = errors.New(C.GoString((*C.char)(unsafe.Pointer(&errRes[0]))))
	}
	return false
}

func LastError() string {
	if ctx.Err != nil {
		return ctx.Err.Error()
	}
	return ""
}

// getSymbol sélectionne la fonction name dans la librairie de ce contexte (SSV, SRT, STS ou MICA)
func (ctx *Context) getSymbol(name string) bool {
	if name == SentinelNone {
		return true // cas particuler pour lancer l'Initlib2()
	}
	cname := C.CString(name)
	defer C.free(unsafe.Pointer(cname))
	n := C.get_symbol(ctx.handle, cname)
	if n == nil {

		var errRes [1024]byte
		prefix := C.CString("GetProcAddress")
		defer C.free(unsafe.Pointer(prefix))
		C.getLastError(prefix, unsafe.Pointer(&errRes[0]), C.size_t(len(errRes)))
		ctx.Err = errors.New(C.GoString((*C.char)(unsafe.Pointer(&errRes[0]))))
	}
	return n != nil
}

func (ctx *Context) GetProc(procName string) bool {
	ctx.once.Do(func() {
		if !ctx.openLibrary() {
			return
		}

		if ctx.getSymbol(ctx.procnameInit) {
			var csesamIniFilename *C.char = nil
			if ctx.sesamIniFilename != SentinelNone {
				csesamIniFilename = C.CString(ctx.sesamIniFilename)
				defer C.free(unsafe.Pointer(csesamIniFilename))
			}

			ctx.CrIni = Call1(uintptr(unsafe.Pointer(csesamIniFilename)))
			if ctx.CrIni != 0 {
				ctx.Err = errors.New(apicr.CrText(ctx.CrIni))
			}
			return
		}

		// syscall.Errno(0) signifie "pas d'erreur"
		// if callErr != syscall.Errno(0) {
		// 	return
		// }
	})

	return ctx.Err == nil && ctx.getSymbol(procName)
}

func Call0() apicr.SsvCR {
	return apicr.SsvCR(C.call0())
}

func Call1(a1 uintptr) apicr.SsvCR {
	return apicr.SsvCR(C.call1(C.intptr_t(a1)))
}

func Call2(a1, a2 uintptr) apicr.SsvCR {
	return apicr.SsvCR(C.call2(C.intptr_t(a1), C.intptr_t(a2)))
}

func Call3(a1, a2, a3 uintptr) apicr.SsvCR {
	return apicr.SsvCR(C.call3(C.intptr_t(a1), C.intptr_t(a2), C.intptr_t(a3)))
}

func Call4(a1, a2, a3, a4 uintptr) apicr.SsvCR {
	return apicr.SsvCR(C.call4(C.intptr_t(a1), C.intptr_t(a2), C.intptr_t(a3), C.intptr_t(a4)))
}

func Call5(a1, a2, a3, a4, a5 uintptr) apicr.SsvCR {
	return apicr.SsvCR(C.call5(C.intptr_t(a1), C.intptr_t(a2), C.intptr_t(a3), C.intptr_t(a4), C.intptr_t(a5)))
}

func Call6(a1, a2, a3, a4, a5, a6 uintptr) apicr.SsvCR {
	return apicr.SsvCR(C.call6(C.intptr_t(a1), C.intptr_t(a2), C.intptr_t(a3), C.intptr_t(a4), C.intptr_t(a5), C.intptr_t(a6)))
}

func Call7(a1, a2, a3, a4, a5, a6, a7 uintptr) apicr.SsvCR {
	return apicr.SsvCR(C.call7(C.intptr_t(a1), C.intptr_t(a2), C.intptr_t(a3), C.intptr_t(a4), C.intptr_t(a5), C.intptr_t(a6), C.intptr_t(a7)))
}

func Call8(a1, a2, a3, a4, a5, a6, a7, a8 uintptr) apicr.SsvCR {
	return apicr.SsvCR(C.call8(C.intptr_t(a1), C.intptr_t(a2), C.intptr_t(a3), C.intptr_t(a4), C.intptr_t(a5), C.intptr_t(a6), C.intptr_t(a7), C.intptr_t(a8)))
}

func Call9(a1, a2, a3, a4, a5, a6, a7, a8, a9 uintptr) apicr.SsvCR {
	return apicr.SsvCR(C.call9(C.intptr_t(a1), C.intptr_t(a2), C.intptr_t(a3), C.intptr_t(a4), C.intptr_t(a5), C.intptr_t(a6), C.intptr_t(a7), C.intptr_t(a8), C.intptr_t(a9)))
}

func Call10(a1, a2, a3, a4, a5, a6, a7, a8, a9, a10 uintptr) apicr.SsvCR {
	return apicr.SsvCR(C.call10(C.intptr_t(a1), C.intptr_t(a2), C.intptr_t(a3), C.intptr_t(a4), C.intptr_t(a5), C.intptr_t(a6), C.intptr_t(a7), C.intptr_t(a8), C.intptr_t(a9), C.intptr_t(a10)))
}
