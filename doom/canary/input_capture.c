#define _POSIX_C_SOURCE 200809L
#include <stdbool.h>
#include <stdint.h>
#include <signal.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>

#if defined(_WIN32)
#include <windows.h>
#define SDL_LIBRARY_NAME "SDL3.dll"
typedef HMODULE library_handle;
static library_handle open_library(const char *name) { return LoadLibraryA(name); }
static void *load_symbol(library_handle handle, const char *name) { return (void *)GetProcAddress(handle, name); }
static void close_library(library_handle handle) { FreeLibrary(handle); }
#elif defined(__APPLE__)
#include <dlfcn.h>
#define SDL_LIBRARY_NAME "libSDL3.dylib"
typedef void *library_handle;
static library_handle open_library(const char *name) { return dlopen(name, RTLD_NOW | RTLD_LOCAL); }
static void *load_symbol(library_handle handle, const char *name) { return dlsym(handle, name); }
static void close_library(library_handle handle) { dlclose(handle); }
#else
#include <dlfcn.h>
#define SDL_LIBRARY_NAME "libSDL3.so.0"
typedef void *library_handle;
static library_handle open_library(const char *name) { return dlopen(name, RTLD_NOW | RTLD_LOCAL); }
static void *load_symbol(library_handle handle, const char *name) { return dlsym(handle, name); }
static void close_library(library_handle handle) { dlclose(handle); }
#endif

typedef struct SDL_Window SDL_Window;
typedef union {
    uint32_t type;
    uint64_t alignment;
    unsigned char bytes[128];
} SDL_Event;

typedef struct {
    uint32_t type, reserved;
    uint64_t timestamp;
    uint32_t window_id, keyboard_id;
    int32_t scancode, keycode;
    uint16_t modifiers, raw;
    uint8_t down, repeat;
} SDL3_KeyboardEvent;

typedef struct {
    uint32_t type, reserved;
    uint64_t timestamp;
    uint32_t window_id, mouse_id, state;
    float x, y, xrel, yrel;
} SDL3_MouseMotionEvent;

typedef struct {
    uint32_t type, reserved;
    uint64_t timestamp;
    uint32_t window_id;
    int32_t data1, data2;
} SDL3_WindowEvent;

typedef int (*SDL_Init_fn)(uint32_t);
typedef void (*SDL_Quit_fn)(void);
typedef SDL_Window *(*SDL_CreateWindow_fn)(const char *, int, int, uint64_t);
typedef void (*SDL_DestroyWindow_fn)(SDL_Window *);
typedef bool (*SDL_SetWindowRelativeMouseMode_fn)(SDL_Window *, bool);
typedef uint64_t (*SDL_GetWindowFlags_fn)(SDL_Window *);
typedef bool (*SDL_PollEvent_fn)(SDL_Event *);
typedef const char *(*SDL_GetError_fn)(void);
typedef const char *(*SDL_GetCurrentVideoDriver_fn)(void);
typedef int (*SDL_GetVersion_fn)(void);
typedef void (*SDL_Delay_fn)(uint32_t);

enum {
    SDL_INIT_VIDEO = 0x00000020u,
    SDL_WINDOW_HIDDEN = 0x00000008u,
    SDL_WINDOW_BORDERLESS = 0x00000010u,
    SDL_WINDOW_TRANSPARENT = 0x000000000000000040000000ULL,
    SDL_EVENT_QUIT = 0x100,
    SDL_EVENT_WINDOW_FOCUS_GAINED = 0x20e,
    SDL_EVENT_WINDOW_FOCUS_LOST = 0x20f,
    SDL_EVENT_KEY_DOWN = 0x300,
    SDL_EVENT_KEY_UP = 0x301,
    SDL_EVENT_MOUSE_MOTION = 0x400,
    SDL_EVENT_WINDOW_CLOSE_REQUESTED = 0x210,
    SDL_EVENT_KEYBOARD_ADDED = 0x305,
    SDL_EVENT_KEYBOARD_REMOVED = 0x306,
};

typedef struct {
    SDL_Init_fn Init;
    SDL_Quit_fn Quit;
    SDL_CreateWindow_fn CreateWindow;
    SDL_DestroyWindow_fn DestroyWindow;
    SDL_SetWindowRelativeMouseMode_fn SetWindowRelativeMouseMode;
    SDL_GetWindowFlags_fn GetWindowFlags;
    SDL_PollEvent_fn PollEvent;
    SDL_GetError_fn GetError;
    SDL_GetCurrentVideoDriver_fn GetCurrentVideoDriver;
    SDL_GetVersion_fn GetVersion;
    SDL_Delay_fn Delay;
} SDL_API;

#define LOAD(api, library, member, symbol) \
    do { \
        *(void **)(&(api).member) = load_symbol((library), (symbol)); \
        if (!(api).member) { \
            fprintf(stderr, "Missing SDL3 symbol %s\n", (symbol)); \
            return 2; \
        } \
    } while (0)

static volatile sig_atomic_t stop_requested;

static void request_stop(int signal_number) {
    (void)signal_number;
    stop_requested = 1;
}

static void print_error(SDL_API *sdl, const char *operation) {
    fprintf(stderr, "%s failed: %s\n", operation, sdl->GetError());
}

static void print_window_state(SDL_API *sdl, SDL_Window *window, const char *label) {
    uint64_t flags = sdl->GetWindowFlags(window);
    printf("STATE %s flags=0x%llx shown=%s hidden=%s focused=%s transparent=%s\n",
           label, (unsigned long long)flags,
           (flags & SDL_WINDOW_HIDDEN) ? "no" : "yes",
           (flags & SDL_WINDOW_HIDDEN) ? "yes" : "no",
           (flags & 0x00000200u) ? "yes" : "no",
           (flags & SDL_WINDOW_TRANSPARENT) ? "yes" : "no");
    fflush(stdout);
}

int main(int argc, char **argv) {
    bool hidden = false;
    bool transparent = false;
    unsigned long duration_seconds = 0;
    for (int i = 1; i < argc; ++i) {
        if (strcmp(argv[i], "--hidden") == 0) hidden = true;
        else if (strcmp(argv[i], "--transparent") == 0) transparent = true;
        else if (strncmp(argv[i], "--duration=", 11) == 0) {
            char *end = NULL;
            duration_seconds = strtoul(argv[i] + 11, &end, 10);
            if (!end || *end || duration_seconds == 0 || duration_seconds > 3600) {
                fprintf(stderr, "Invalid duration: %s (expected 1-3600 seconds)\n", argv[i]);
                return 2;
            }
        } else if (strcmp(argv[i], "--help") == 0) {
            printf("Usage: %s [--hidden] [--transparent] [--duration=seconds]\n", argv[0]);
            return 0;
        } else {
            fprintf(stderr, "Unknown argument: %s\n", argv[i]);
            return 2;
        }
    }

    library_handle library = open_library(SDL_LIBRARY_NAME);
#if defined(__APPLE__)
    if (!library) library = open_library("SDL3.framework/SDL3");
#endif
    if (!library) {
        fprintf(stderr, "Cannot load %s: %s\n", SDL_LIBRARY_NAME,
#if defined(_WIN32)
                "install SDL3.dll beside the canary or on PATH"
#else
                dlerror()
#endif
        );
        return 2;
    }
    SDL_API sdl = {0};
    LOAD(sdl, library, Init, "SDL_Init");
    LOAD(sdl, library, Quit, "SDL_Quit");
    LOAD(sdl, library, CreateWindow, "SDL_CreateWindow");
    LOAD(sdl, library, DestroyWindow, "SDL_DestroyWindow");
    LOAD(sdl, library, SetWindowRelativeMouseMode, "SDL_SetWindowRelativeMouseMode");
    LOAD(sdl, library, GetWindowFlags, "SDL_GetWindowFlags");
    LOAD(sdl, library, PollEvent, "SDL_PollEvent");
    LOAD(sdl, library, GetError, "SDL_GetError");
    LOAD(sdl, library, GetCurrentVideoDriver, "SDL_GetCurrentVideoDriver");
    LOAD(sdl, library, GetVersion, "SDL_GetVersion");
    LOAD(sdl, library, Delay, "SDL_Delay");

    int version = sdl.GetVersion();
    printf("SDL version=%d.%d.%d\n", version / 1000000,
           (version / 1000) % 1000, version % 1000);
    if (!sdl.Init(SDL_INIT_VIDEO)) {
        print_error(&sdl, "SDL_Init");
        close_library(library);
        return 1;
    }

    const char *driver = sdl.GetCurrentVideoDriver();
    printf("SDL video driver=%s\n", driver ? driver : "unknown");
    uint64_t flags = SDL_WINDOW_BORDERLESS;
    if (hidden) flags |= SDL_WINDOW_HIDDEN;
    if (transparent) flags |= SDL_WINDOW_TRANSPARENT;
    SDL_Window *window = sdl.CreateWindow("Loom input-capture canary", 640, 360, flags);
    if (!window) {
        print_error(&sdl, "SDL_CreateWindow");
        sdl.Quit();
        close_library(library);
        return 1;
    }

    printf("Canary started; click/focus the surface, press and release ordinary keys, and move the mouse.\n");
    printf("Ctrl+C or close the window to test teardown. Focus loss pauses relative mode; focus gain requests regrab.\n");
    printf("Surface requested: hidden=%s transparent=%s. Observe and report actual compositor visibility.\n",
           hidden ? "yes" : "no", transparent ? "yes" : "no");
    print_window_state(&sdl, window, "created");
    if (!hidden && !sdl.SetWindowRelativeMouseMode(window, true)) {
        print_error(&sdl, "SDL_SetWindowRelativeMouseMode(initial)");
    } else if (!hidden) {
        printf("RELATIVE_MODE enabled\n");
    } else {
        printf("RELATIVE_MODE not requested for hidden window; use focus tests to compare.\n");
    }
    fflush(stdout);

    signal(SIGINT, request_stop);
    signal(SIGTERM, request_stop);
    unsigned long elapsed_milliseconds = 0;
    bool running = true;
    while (running && !stop_requested &&
           (duration_seconds == 0 || elapsed_milliseconds < duration_seconds * 1000)) {
        SDL_Event event;
        while (sdl.PollEvent(&event)) {
            if (event.type == SDL_EVENT_QUIT || event.type == SDL_EVENT_WINDOW_CLOSE_REQUESTED) {
                printf("QUIT event\n");
                running = false;
            } else if (event.type == SDL_EVENT_WINDOW_FOCUS_LOST) {
                printf("FOCUS lost\n");
                print_window_state(&sdl, window, "focus-lost");
            } else if (event.type == SDL_EVENT_WINDOW_FOCUS_GAINED) {
                printf("FOCUS gained; requesting relative mode\n");
                if (!sdl.SetWindowRelativeMouseMode(window, true)) print_error(&sdl, "SDL_SetWindowRelativeMouseMode(regrab)");
                else printf("RELATIVE_MODE regrab-requested\n");
                print_window_state(&sdl, window, "focus-gained");
            } else if (event.type == SDL_EVENT_KEY_DOWN || event.type == SDL_EVENT_KEY_UP) {
                const SDL3_KeyboardEvent *key = (const SDL3_KeyboardEvent *)event.bytes;
                printf("KEY %s scancode=%d keycode=%d repeat=%u\n",
                       event.type == SDL_EVENT_KEY_DOWN ? "down" : "up",
                       key->scancode, key->keycode, key->repeat);
            } else if (event.type == SDL_EVENT_MOUSE_MOTION) {
                const SDL3_MouseMotionEvent *motion = (const SDL3_MouseMotionEvent *)event.bytes;
                printf("MOTION xrel=%.3f yrel=%.3f\n", motion->xrel, motion->yrel);
            }
        }
        sdl.Delay(8);
        elapsed_milliseconds += 8;
    }
    if (duration_seconds != 0 && elapsed_milliseconds >= duration_seconds * 1000) {
        printf("DURATION elapsed\n");
    }

    printf("TEARDOWN destroying window and quitting SDL\n");
    sdl.DestroyWindow(window);
    sdl.Quit();
    close_library(library);
    printf("TEARDOWN complete\n");
    return 0;
}
