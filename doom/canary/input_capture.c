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
typedef struct SDL_Renderer SDL_Renderer;
typedef struct SDL_Surface SDL_Surface;
typedef struct { int x, y, width, height; } SDL3_Rect;
typedef struct {
    uint32_t format;
    uint8_t bits_per_pixel, bytes_per_pixel, padding[2];
    uint32_t rmask, gmask, bmask, amask;
    uint8_t rbits, gbits, bbits, abits;
    uint8_t rshift, gshift, bshift, ashift;
} SDL3_PixelFormatDetails;
struct SDL_Surface {
    uint32_t flags, format;
    int width, height, pitch;
    void *pixels;
};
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
typedef bool (*SDL_SetWindowMouseGrab_fn)(SDL_Window *, bool);
typedef bool (*SDL_SetWindowRelativeMouseMode_fn)(SDL_Window *, bool);
typedef bool (*SDL_SetWindowFullscreen_fn)(SDL_Window *, bool);
typedef SDL_Renderer *(*SDL_CreateRenderer_fn)(SDL_Window *, const char *);
typedef void (*SDL_DestroyRenderer_fn)(SDL_Renderer *);
typedef bool (*SDL_SetRenderDrawColor_fn)(SDL_Renderer *, uint8_t, uint8_t, uint8_t, uint8_t);
typedef bool (*SDL_RenderClear_fn)(SDL_Renderer *);
typedef bool (*SDL_RenderPresent_fn)(SDL_Renderer *);
typedef bool (*SDL_GetWindowSize_fn)(SDL_Window *, int *, int *);
typedef bool (*SDL_GetRenderOutputSize_fn)(SDL_Renderer *, int *, int *);
typedef const char *(*SDL_GetRendererName_fn)(SDL_Renderer *);
typedef uint32_t (*SDL_GetWindowPixelFormat_fn)(SDL_Window *);
typedef const char *(*SDL_GetPixelFormatName_fn)(uint32_t);
typedef const SDL3_PixelFormatDetails *(*SDL_GetPixelFormatDetails_fn)(uint32_t);
typedef SDL_Surface *(*SDL_RenderReadPixels_fn)(SDL_Renderer *, const SDL3_Rect *);
typedef void (*SDL_DestroySurface_fn)(SDL_Surface *);
typedef void (*SDL_GetRGBA_fn)(uint32_t, const SDL3_PixelFormatDetails *, void *, uint8_t *, uint8_t *, uint8_t *, uint8_t *);
typedef bool (*SDL_ShowWindow_fn)(SDL_Window *);
typedef bool (*SDL_HideWindow_fn)(SDL_Window *);
typedef uint64_t (*SDL_GetWindowFlags_fn)(SDL_Window *);
typedef bool (*SDL_PollEvent_fn)(SDL_Event *);
typedef const char *(*SDL_GetError_fn)(void);
typedef const char *(*SDL_GetCurrentVideoDriver_fn)(void);
typedef int (*SDL_GetVersion_fn)(void);
typedef void (*SDL_Delay_fn)(uint32_t);

enum {
    SDL_INIT_VIDEO = 0x00000020u,
    SDL_WINDOW_FULLSCREEN = 0x00000001u,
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
    SDL_EVENT_WINDOW_EXPOSED = 0x204,
    SDL_EVENT_WINDOW_RESIZED = 0x206,
    SDL_EVENT_WINDOW_PIXEL_SIZE_CHANGED = 0x207,
    SDL_EVENT_WINDOW_RESTORED = 0x20b,
    SDL_EVENT_WINDOW_DISPLAY_CHANGED = 0x213,
    SDL_EVENT_WINDOW_DISPLAY_SCALE_CHANGED = 0x214,
    SDL_EVENT_WINDOW_ENTER_FULLSCREEN = 0x217,
    SDL_EVENT_WINDOW_LEAVE_FULLSCREEN = 0x218,
    SDL_EVENT_RENDER_TARGETS_RESET = 0x2000,
    SDL_EVENT_RENDER_DEVICE_RESET = 0x2001,
    SDL_SCANCODE_C = 6,
    SDL_SCANCODE_LCTRL = 224,
    SDL_SCANCODE_RCTRL = 228,
    SDL_SCANCODE_F10 = 67,
    SDL_KMOD_CTRL = 0x00c0,
};

typedef struct {
    SDL_Init_fn Init;
    SDL_Quit_fn Quit;
    SDL_CreateWindow_fn CreateWindow;
    SDL_DestroyWindow_fn DestroyWindow;
    SDL_SetWindowMouseGrab_fn SetWindowMouseGrab;
    SDL_SetWindowRelativeMouseMode_fn SetWindowRelativeMouseMode;
    SDL_SetWindowFullscreen_fn SetWindowFullscreen;
    SDL_CreateRenderer_fn CreateRenderer;
    SDL_DestroyRenderer_fn DestroyRenderer;
    SDL_SetRenderDrawColor_fn SetRenderDrawColor;
    SDL_RenderClear_fn RenderClear;
    SDL_RenderPresent_fn RenderPresent;
    SDL_GetWindowSize_fn GetWindowSize;
    SDL_GetRenderOutputSize_fn GetRenderOutputSize;
    SDL_GetRendererName_fn GetRendererName;
    SDL_GetWindowPixelFormat_fn GetWindowPixelFormat;
    SDL_GetPixelFormatName_fn GetPixelFormatName;
    SDL_GetPixelFormatDetails_fn GetPixelFormatDetails;
    SDL_RenderReadPixels_fn RenderReadPixels;
    SDL_DestroySurface_fn DestroySurface;
    SDL_GetRGBA_fn GetRGBA;
    SDL_ShowWindow_fn ShowWindow;
    SDL_HideWindow_fn HideWindow;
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

static volatile sig_atomic_t stop_signal;

static void request_stop(int signal_number) {
    stop_signal = signal_number;
}

static void print_error(SDL_API *sdl, const char *operation) {
    fprintf(stderr, "%s failed: %s\n", operation, sdl->GetError());
}

static bool render_tint(SDL_API *sdl, SDL_Renderer *renderer, bool diagnose_alpha, bool *alpha_ok) {
    if (alpha_ok) *alpha_ok = false;
    if (!sdl->SetRenderDrawColor(renderer, 24, 64, 128, 128)) {
        print_error(sdl, "SDL_SetRenderDrawColor");
        return false;
    }
    if (!sdl->RenderClear(renderer)) {
        print_error(sdl, "SDL_RenderClear");
        return false;
    }
    if (diagnose_alpha) {
        const SDL3_Rect first_pixel = { 0, 0, 1, 1 };
        SDL_Surface *pixels = sdl->RenderReadPixels(renderer, &first_pixel);
        if (!pixels) {
            fprintf(stderr, "BACKBUFFER_ALPHA readback=unavailable error=%s\n", sdl->GetError());
        } else {
            const SDL3_PixelFormatDetails *details = sdl->GetPixelFormatDetails(pixels->format);
            uint8_t r = 0, g = 0, b = 0, a = 0;
            if (details && details->bytes_per_pixel == 4 && pixels->pixels) {
                uint32_t pixel = *(const uint32_t *)pixels->pixels;
                sdl->GetRGBA(pixel, details, NULL, &r, &g, &b, &a);
                printf("BACKBUFFER_ALPHA readback=yes format=%s alpha_bits=%u rgba=%u,%u,%u,%u (pre-present only; compositor output unverified)\n",
                       sdl->GetPixelFormatName(pixels->format), details->abits, r, g, b, a);
                if (alpha_ok) *alpha_ok = details->abits > 0 && a == 128;
            } else {
                printf("BACKBUFFER_ALPHA readback=yes format=%s alpha_bits=%u pixel_check=unavailable\n",
                       sdl->GetPixelFormatName(pixels->format), details ? details->abits : 0);
            }
            sdl->DestroySurface(pixels);
            fflush(stdout);
        }
    }
    if (!sdl->RenderPresent(renderer)) {
        print_error(sdl, "SDL_RenderPresent");
        return false;
    }
    return true;
}

static bool print_surface_dimensions(SDL_API *sdl, SDL_Window *window, SDL_Renderer *renderer) {
    int window_width = 0;
    int window_height = 0;
    int output_width = 0;
    int output_height = 0;
    if (!sdl->GetWindowSize(window, &window_width, &window_height)) {
        print_error(sdl, "SDL_GetWindowSize");
        return false;
    }
    if (!sdl->GetRenderOutputSize(renderer, &output_width, &output_height)) {
        print_error(sdl, "SDL_GetRenderOutputSize");
        return false;
    }
    if (window_width <= 0 || window_height <= 0 || output_width <= 0 || output_height <= 0) {
        fprintf(stderr, "SURFACE_SIZE invalid window=%dx%d renderer=%dx%d\n",
                window_width, window_height, output_width, output_height);
        return false;
    }
    printf("SURFACE_SIZE window=%dx%d renderer=%dx%d\n",
           window_width, window_height, output_width, output_height);
    fflush(stdout);
    return true;
}

static void hide_after_setup_failure(SDL_API *sdl, SDL_Window *window) {
    if (!sdl->HideWindow(window)) {
        fprintf(stderr, "SDL_HideWindow after setup failure failed: %s\n", sdl->GetError());
    }
}

static bool set_relative_mouse_mode(SDL_API *sdl, SDL_Window *window, bool enabled, const char *phase) {
    if (!sdl->SetWindowRelativeMouseMode(window, enabled)) {
        fprintf(stderr, "RELATIVE_MODE request=%s phase=%s result=failed error=%s\n",
                enabled ? "enable" : "disable", phase, sdl->GetError());
        return false;
    }
    printf("RELATIVE_MODE request=%s phase=%s result=success\n",
           enabled ? "enable" : "disable", phase);
    fflush(stdout);
    return true;
}

static bool set_mouse_grab(SDL_API *sdl, SDL_Window *window, bool enabled, const char *phase) {
    if (!sdl->SetWindowMouseGrab(window, enabled)) {
        fprintf(stderr, "MOUSE_GRAB request=%s phase=%s result=failed error=%s\n",
                enabled ? "enable" : "disable", phase, sdl->GetError());
        return false;
    }
    printf("MOUSE_GRAB request=%s phase=%s result=success\n",
           enabled ? "enable" : "disable", phase);
    fflush(stdout);
    return true;
}

static void print_window_state(SDL_API *sdl, SDL_Window *window, const char *label) {
    uint64_t flags = sdl->GetWindowFlags(window);
    printf("STATE %s flags=0x%llx not_hidden=%s hidden=%s focused=%s transparent=%s\n",
           label, (unsigned long long)flags,
           (flags & SDL_WINDOW_HIDDEN) ? "no" : "yes",
           (flags & SDL_WINDOW_HIDDEN) ? "yes" : "no",
           (flags & 0x00000200u) ? "yes" : "no",
           (flags & SDL_WINDOW_TRANSPARENT) ? "yes" : "no");
    fflush(stdout);
}

int main(int argc, char **argv) {
    bool hidden = false;
    bool transparent = true;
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
    LOAD(sdl, library, SetWindowMouseGrab, "SDL_SetWindowMouseGrab");
    LOAD(sdl, library, SetWindowRelativeMouseMode, "SDL_SetWindowRelativeMouseMode");
    LOAD(sdl, library, SetWindowFullscreen, "SDL_SetWindowFullscreen");
    LOAD(sdl, library, CreateRenderer, "SDL_CreateRenderer");
    LOAD(sdl, library, DestroyRenderer, "SDL_DestroyRenderer");
    LOAD(sdl, library, SetRenderDrawColor, "SDL_SetRenderDrawColor");
    LOAD(sdl, library, RenderClear, "SDL_RenderClear");
    LOAD(sdl, library, RenderPresent, "SDL_RenderPresent");
    LOAD(sdl, library, GetWindowSize, "SDL_GetWindowSize");
    LOAD(sdl, library, GetRenderOutputSize, "SDL_GetRenderOutputSize");
    LOAD(sdl, library, GetRendererName, "SDL_GetRendererName");
    LOAD(sdl, library, GetWindowPixelFormat, "SDL_GetWindowPixelFormat");
    LOAD(sdl, library, GetPixelFormatName, "SDL_GetPixelFormatName");
    LOAD(sdl, library, GetPixelFormatDetails, "SDL_GetPixelFormatDetails");
    LOAD(sdl, library, RenderReadPixels, "SDL_RenderReadPixels");
    LOAD(sdl, library, DestroySurface, "SDL_DestroySurface");
    LOAD(sdl, library, GetRGBA, "SDL_GetRGBA");
    LOAD(sdl, library, ShowWindow, "SDL_ShowWindow");
    LOAD(sdl, library, HideWindow, "SDL_HideWindow");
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
    uint64_t flags = SDL_WINDOW_FULLSCREEN | SDL_WINDOW_BORDERLESS | SDL_WINDOW_HIDDEN;
    if (hidden) flags |= SDL_WINDOW_HIDDEN;
    if (transparent) flags |= SDL_WINDOW_TRANSPARENT;
    SDL_Window *window = sdl.CreateWindow("Loom input-capture canary", 640, 360, flags);
    if (!window) {
        print_error(&sdl, "SDL_CreateWindow");
        sdl.Quit();
        close_library(library);
        return 1;
    }

    if (!sdl.SetWindowFullscreen(window, true)) {
        fprintf(stderr, "FULLSCREEN request=desktop result=failed error=%s\n", sdl.GetError());
        sdl.DestroyWindow(window);
        sdl.Quit();
        close_library(library);
        return 1;
    } else {
        printf("FULLSCREEN request=desktop result=success (window-manager appearance unverified)\n");
        fflush(stdout);
    }

    uint64_t created_flags = sdl.GetWindowFlags(window);
    if ((created_flags & SDL_WINDOW_FULLSCREEN) == 0) {
        fprintf(stderr, "FULLSCREEN state=missing-after-request flags=0x%llx\n",
                (unsigned long long)created_flags);
        sdl.DestroyWindow(window);
        sdl.Quit();
        close_library(library);
        return 1;
    }
    if ((created_flags & SDL_WINDOW_TRANSPARENT) == 0) {
        fprintf(stderr, "TRANSPARENT_WINDOW setup=failed flags=0x%llx\n",
                (unsigned long long)created_flags);
        sdl.DestroyWindow(window);
        sdl.Quit();
        close_library(library);
        return 1;
    }

    SDL_Renderer *renderer = sdl.CreateRenderer(window, NULL);
    if (!renderer) {
        print_error(&sdl, "SDL_CreateRenderer");
        sdl.DestroyWindow(window);
        sdl.Quit();
        close_library(library);
        return 1;
    }
    uint32_t window_format = sdl.GetWindowPixelFormat(window);
    const SDL3_PixelFormatDetails *window_details = sdl.GetPixelFormatDetails(window_format);
    printf("RENDERER name=%s window_format=%s alpha_bits=%u alpha_mask=0x%08x\n",
           sdl.GetRendererName(renderer), sdl.GetPixelFormatName(window_format),
           window_details ? window_details->abits : 0,
           window_details ? window_details->amask : 0);
    fflush(stdout);
    bool backbuffer_alpha_ok = false;
    if (!render_tint(&sdl, renderer, true, &backbuffer_alpha_ok)) {
        sdl.DestroyRenderer(renderer);
        sdl.DestroyWindow(window);
        sdl.Quit();
        close_library(library);
        return 1;
    }
    if (!backbuffer_alpha_ok) {
        fprintf(stderr, "RENDERER alpha=not-confirmed retry=opengles2\n");
        sdl.DestroyRenderer(renderer);
        renderer = sdl.CreateRenderer(window, "opengles2");
        if (!renderer) {
            fprintf(stderr, "ALPHA_CHECK result=failed renderer=opengles2 error=%s action=exit-before-show\n",
                    sdl.GetError());
            hide_after_setup_failure(&sdl, window);
            sdl.DestroyWindow(window);
            sdl.Quit();
            close_library(library);
            return 1;
        }
        printf("RENDERER selected=%s fallback=alpha-check\n", sdl.GetRendererName(renderer));
        if (!render_tint(&sdl, renderer, true, &backbuffer_alpha_ok)) {
            fprintf(stderr, "ALPHA_CHECK result=failed renderer=%s reason=diagnostic-render-failed action=exit-before-show\n",
                    sdl.GetRendererName(renderer));
            sdl.DestroyRenderer(renderer);
            hide_after_setup_failure(&sdl, window);
            sdl.DestroyWindow(window);
            sdl.Quit();
            close_library(library);
            return 1;
        }
        if (!backbuffer_alpha_ok) {
            fprintf(stderr, "ALPHA_CHECK result=failed renderer=%s required_bits=positive required_alpha=128 action=exit-before-show\n",
                    sdl.GetRendererName(renderer));
            sdl.DestroyRenderer(renderer);
            hide_after_setup_failure(&sdl, window);
            sdl.DestroyWindow(window);
            sdl.Quit();
            close_library(library);
            return 1;
        }
    }
    printf("TINT color=24,64,128,128 premultiplied-alpha intended-rgb=48,128,255 global-opacity=not-requested\n");
    if (!hidden && !sdl.ShowWindow(window)) {
        print_error(&sdl, "SDL_ShowWindow");
        hide_after_setup_failure(&sdl, window);
        sdl.DestroyRenderer(renderer);
        sdl.DestroyWindow(window);
        sdl.Quit();
        close_library(library);
        return 1;
    }
    if (!hidden && !print_surface_dimensions(&sdl, window, renderer)) {
        hide_after_setup_failure(&sdl, window);
        sdl.DestroyRenderer(renderer);
        sdl.DestroyWindow(window);
        sdl.Quit();
        close_library(library);
        return 1;
    }
    if (!hidden && !render_tint(&sdl, renderer, false, NULL)) {
        hide_after_setup_failure(&sdl, window);
        sdl.DestroyRenderer(renderer);
        sdl.DestroyWindow(window);
        sdl.Quit();
        close_library(library);
        return 1;
    }

    printf("Canary started with desktop fullscreen requested at creation; click/focus the surface, press and release ordinary keys, and move the mouse.\n");
    printf("Focused-window quit shortcuts: Ctrl+C and F10. Terminal Ctrl+C sends SIGINT.\n");
    printf("Focus loss releases mouse grab and relative mode; focus gain requests both again. SDL pointer confinement does not prevent OS focus changes or Alt+Tab.\n");
    printf("Relative-mode API success and SDL flags do not prove delivered input or actual visibility.\n");
    printf("Surface requested: hidden=%s transparent=%s desktop-fullscreen=yes premultiplied-tint=24,64,128,128. Observe actual visibility and translucency.\n",
           hidden ? "yes" : "no", transparent ? "yes" : "no");
    print_window_state(&sdl, window, "created");
    if (hidden) {
        printf("RELATIVE_MODE not requested for hidden window; use focus tests to compare.\n");
    } else {
        printf("Mouse grab and relative mode will be requested after FOCUS_GAINED.\n");
    }
    fflush(stdout);

    signal(SIGINT, request_stop);
    signal(SIGTERM, request_stop);
    unsigned long elapsed_milliseconds = 0;
    bool running = true;
    bool ctrl_down = false;
    const char *quit_reason = NULL;
    while (running && !stop_signal &&
           (duration_seconds == 0 || elapsed_milliseconds < duration_seconds * 1000)) {
        SDL_Event event;
        while (running && sdl.PollEvent(&event)) {
            if (event.type == SDL_EVENT_QUIT) {
                quit_reason = "SDL quit event";
                running = false;
            } else if (event.type == SDL_EVENT_WINDOW_CLOSE_REQUESTED) {
                quit_reason = "window close request";
                running = false;
            } else if (event.type == SDL_EVENT_WINDOW_EXPOSED ||
                       event.type == SDL_EVENT_WINDOW_RESIZED ||
                       event.type == SDL_EVENT_WINDOW_PIXEL_SIZE_CHANGED ||
                       event.type == SDL_EVENT_WINDOW_RESTORED ||
                       event.type == SDL_EVENT_WINDOW_DISPLAY_CHANGED ||
                       event.type == SDL_EVENT_WINDOW_DISPLAY_SCALE_CHANGED ||
                       event.type == SDL_EVENT_WINDOW_ENTER_FULLSCREEN ||
                       event.type == SDL_EVENT_WINDOW_LEAVE_FULLSCREEN ||
                       event.type == SDL_EVENT_RENDER_TARGETS_RESET ||
                       event.type == SDL_EVENT_RENDER_DEVICE_RESET) {
                printf("REDRAW event=0x%x\n", event.type);
                if (!print_surface_dimensions(&sdl, window, renderer) ||
                    !render_tint(&sdl, renderer, false, NULL)) {
                    hide_after_setup_failure(&sdl, window);
                    quit_reason = "tint redraw failed";
                    running = false;
                }
            } else if (event.type == SDL_EVENT_WINDOW_FOCUS_LOST) {
                printf("FOCUS lost; releasing mouse grab and relative mode\n");
                set_mouse_grab(&sdl, window, false, "focus-lost");
                set_relative_mouse_mode(&sdl, window, false, "focus-lost");
                print_window_state(&sdl, window, "focus-lost");
            } else if (event.type == SDL_EVENT_WINDOW_FOCUS_GAINED) {
                printf("FOCUS gained; requesting mouse grab and relative mode\n");
                set_mouse_grab(&sdl, window, true, "focus-gained");
                set_relative_mouse_mode(&sdl, window, true, "focus-gained");
                print_window_state(&sdl, window, "focus-gained");
            } else if (event.type == SDL_EVENT_KEY_DOWN || event.type == SDL_EVENT_KEY_UP) {
                const SDL3_KeyboardEvent *key = (const SDL3_KeyboardEvent *)event.bytes;
                bool key_down = event.type == SDL_EVENT_KEY_DOWN;
                bool ctrl_key = key->scancode == SDL_SCANCODE_LCTRL ||
                                key->scancode == SDL_SCANCODE_RCTRL;
                bool ctrl_held = ctrl_down || (key->modifiers & SDL_KMOD_CTRL) != 0;
                bool quit_shortcut = false;
                if (key_down && key->scancode == SDL_SCANCODE_F10) {
                    quit_reason = "focused F10 shortcut";
                    running = false;
                    quit_shortcut = true;
                } else if (key_down && key->scancode == SDL_SCANCODE_C && ctrl_held) {
                    quit_reason = "focused Ctrl+C shortcut";
                    running = false;
                    quit_shortcut = true;
                }
                if (!quit_shortcut) {
                    printf("KEY %s scancode=%d keycode=%d repeat=%u\n",
                           key_down ? "down" : "up", key->scancode, key->keycode, key->repeat);
                }
                if (ctrl_key) ctrl_down = key_down;
            } else if (event.type == SDL_EVENT_MOUSE_MOTION) {
                const SDL3_MouseMotionEvent *motion = (const SDL3_MouseMotionEvent *)event.bytes;
                printf("MOTION xrel=%.3f yrel=%.3f\n", motion->xrel, motion->yrel);
            }
        }
        sdl.Delay(8);
        elapsed_milliseconds += 8;
    }
    if (!quit_reason && stop_signal == SIGINT) quit_reason = "terminal SIGINT";
    else if (!quit_reason && stop_signal == SIGTERM) quit_reason = "terminal SIGTERM";
    else if (!quit_reason && duration_seconds != 0 && elapsed_milliseconds >= duration_seconds * 1000)
        quit_reason = "bounded duration elapsed";
    else if (!quit_reason) quit_reason = "capture loop ended";
    printf("QUIT reason=%s\n", quit_reason);

    set_mouse_grab(&sdl, window, false, "teardown");
    set_relative_mouse_mode(&sdl, window, false, "teardown");
    printf("TEARDOWN destroying renderer, window, and quitting SDL\n");
    sdl.DestroyRenderer(renderer);
    sdl.DestroyWindow(window);
    sdl.Quit();
    close_library(library);
    printf("TEARDOWN complete\n");
    return 0;
}
