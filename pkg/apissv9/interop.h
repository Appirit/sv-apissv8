#include <stdint.h>

#ifdef _WIN32
#include <windows.h>
#define LIB_HANDLE HMODULE
#define LOAD_LIB(path) LoadLibraryA(path)
#define GET_SYM(handle, name) GetProcAddress(handle, name)
#else
#include <dlfcn.h>
#define LIB_HANDLE void *
#define LOAD_LIB(path) dlopen(path, RTLD_LAZY)
#define GET_SYM(handle, name) dlsym(handle, name)
#endif

// typedef enum
// {
//     SSV_PROCS,
//     MAX_DYN
// } DEFPROCS;

intptr_t call0(void *fn);
intptr_t call1(void *fn, intptr_t a1);
intptr_t call2(void *fn, intptr_t a1, intptr_t a2);
intptr_t call3(void *fn, intptr_t a1, intptr_t a2, intptr_t a3);
intptr_t call4(void *fn, intptr_t a1, intptr_t a2, intptr_t a3, intptr_t a4);
intptr_t call5(void *fn, intptr_t a1, intptr_t a2, intptr_t a3, intptr_t a4, intptr_t a5);
intptr_t call6(void *fn, intptr_t a1, intptr_t a2, intptr_t a3, intptr_t a4, intptr_t a5, intptr_t a6);
intptr_t call7(void *fn, intptr_t a1, intptr_t a2, intptr_t a3, intptr_t a4, intptr_t a5, intptr_t a6, intptr_t a7);
intptr_t call8(void *fn, intptr_t a1, intptr_t a2, intptr_t a3, intptr_t a4, intptr_t a5, intptr_t a6, intptr_t a7, intptr_t a8);
intptr_t call9(void *fn, intptr_t a1, intptr_t a2, intptr_t a3, intptr_t a4, intptr_t a5, intptr_t a6, intptr_t a7, intptr_t a8, intptr_t a9);
intptr_t call10(void *fn, intptr_t a1, intptr_t a2, intptr_t a3, intptr_t a4, intptr_t a5, intptr_t a6, intptr_t a7, intptr_t a8, intptr_t a9, intptr_t a10);
