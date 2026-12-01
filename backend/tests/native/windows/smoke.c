#include <windows.h>
#include <stdint.h>
#include <stdio.h>

typedef uint32_t (__cdecl *FLVersionFn)(void);
typedef int32_t (__cdecl *FLAddFn)(int32_t, int32_t);

int main(int argc, char **argv) {
    const char *path = argc > 1 ? argv[1] : "finishline.dll";

    HMODULE library = LoadLibraryA(path);

    if (!library) {
        fprintf(stderr, "LoadLibrary failed: %lu\n", GetLastError());
        return 1;
    }

    FLVersionFn version =
        (FLVersionFn)GetProcAddress(library, "FLVersion");

    FLAddFn add =
        (FLAddFn)GetProcAddress(library, "FLAdd");

    if (!version || !add) {
        fprintf(stderr, "Required exports not found.\n");
        FreeLibrary(library);
        return 2;
    }

    uint32_t protocol = version();
    int32_t result = add(19, 23);

    printf("PROTOCOL_VERSION=%u\n", protocol);
    printf("FLADD_RESULT=%d\n", result);

    FreeLibrary(library);

    return (protocol == 1 && result == 42) ? 0 : 3;
}