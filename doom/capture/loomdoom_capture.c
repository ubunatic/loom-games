#define _GNU_SOURCE
#include <dlfcn.h>
#include <errno.h>
#include <fcntl.h>
#include <signal.h>
#include <stdatomic.h>
#include <stdint.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <sys/mman.h>
#include <sys/stat.h>
#include <time.h>
#include <unistd.h>

typedef struct SDL_Window SDL_Window;
typedef int SDL_bool;

typedef union SDL_Event {
    uint32_t type;
    uint64_t alignment;
    unsigned char bytes[56];
} SDL_Event;

#define INPUT_CAPACITY 256u
#define INPUT_BYTES (64u + INPUT_CAPACITY * 56u)
#define STATUS_RUNNING 1u
#define STATUS_GRAB_ACTIVE 2u
#define STATUS_FOCUSED 4u
#define STATUS_RELATIVE 8u
#define STATUS_ERROR 16u
typedef struct {
    _Atomic uint32_t head, tail;
    unsigned char reserved[56];
    SDL_Event events[INPUT_CAPACITY];
} input_ring;
_Static_assert(sizeof(input_ring) == INPUT_BYTES, "input ring ABI");

enum {
    SDL_INIT_VIDEO = 0x00000020u,
    SDL_INIT_EVENTS = 0x00004000u,
    SDL_WINDOW_SHOWN = 0x00000004u,
    SDL_WINDOW_BORDERLESS = 0x00000010u,
    SDL_WINDOW_INPUT_FOCUS = 0x00000200u,
    SDL_WINDOW_ALWAYS_ON_TOP = 0x00008000u,
    SDL_WINDOWPOS_UNDEFINED = 0x1FFF0000,
    SDL_DISABLE = 0,
    SDL_ENABLE = 1,
    SDL_QUERY = -1,
    SDL_QUIT = 0x100,
    SDL_WINDOWEVENT = 0x200,
    SDL_KEYDOWN = 0x300,
    SDL_KEYUP = 0x301,
    SDL_MOUSEMOTION = 0x400,
    SDL_MOUSEBUTTONDOWN = 0x401,
    SDL_MOUSEBUTTONUP = 0x402,
    SDL_MOUSEWHEEL = 0x403,
    SDL_WINDOWEVENT_FOCUS_GAINED = 12,
    SDL_WINDOWEVENT_FOCUS_LOST = 13,
    SDL_SCANCODE_M = 16,
    SDL_SCANCODE_Q = 20,
    SDL_SCANCODE_ESCAPE = 41,
    SDL_SCANCODE_F10 = 67
};

typedef int (*sdl_init_fn)(uint32_t);
typedef void (*sdl_quit_fn)(void);
typedef SDL_Window *(*sdl_create_window_fn)(const char *, int, int, int, int, uint32_t);
typedef void (*sdl_destroy_window_fn)(SDL_Window *);
typedef void (*sdl_set_window_grab_fn)(SDL_Window *, SDL_bool);
typedef int (*sdl_show_cursor_fn)(int);
typedef int (*sdl_set_relative_mouse_mode_fn)(SDL_bool);
typedef int (*sdl_poll_event_fn)(SDL_Event *);
typedef void (*sdl_delay_fn)(uint32_t);
typedef void (*sdl_raise_window_fn)(SDL_Window *);
typedef int (*sdl_set_window_input_focus_fn)(SDL_Window *);
typedef uint32_t (*sdl_get_window_flags_fn)(SDL_Window *);
typedef const char *(*sdl_get_error_fn)(void);

static volatile sig_atomic_t g_running = 1;

static void set_status(input_ring *ring, uint32_t flags) {
	uint32_t error = atomic_load_explicit((_Atomic uint32_t *)(void *)(ring->reserved), memory_order_relaxed) & STATUS_ERROR;
	atomic_store_explicit((_Atomic uint32_t *)(void *)(ring->reserved), flags | error, memory_order_release);
}

static void set_capture_error(input_ring *ring, const char *message) {
    uint32_t flags = atomic_load_explicit((_Atomic uint32_t *)(void *)(ring->reserved), memory_order_relaxed);
    if (flags & STATUS_ERROR) return;
    if (!message || !*message) message = "unspecified SDL2 error";
    size_t len = strlen(message);
    if (len > 44u) len = 44u;
    memset(ring->reserved + 12, 0, 44u);
    memcpy(ring->reserved + 12, message, len);
    atomic_fetch_or_explicit((_Atomic uint32_t *)(void *)(ring->reserved), STATUS_ERROR, memory_order_release);
}

static void handle_signal(int sig) {
    (void)sig;
    g_running = 0;
}

static int push_event(input_ring *ring, const SDL_Event *ev) {
    uint32_t tail = atomic_load_explicit(&ring->tail, memory_order_acquire);
    uint32_t head = atomic_load_explicit(&ring->head, memory_order_relaxed);
    if (head - tail >= INPUT_CAPACITY) {
        return 0; /* buffer full, drop event */
    }
    ring->events[head % INPUT_CAPACITY] = *ev;
    atomic_store_explicit(&ring->head, head + 1, memory_order_release);
    _Atomic uint32_t *counter = NULL;
    if (ev->type == 0x300u || ev->type == 0x301u) counter = (_Atomic uint32_t *)(void *)(ring->reserved + 4);
    if (ev->type >= 0x400u && ev->type <= 0x403u) counter = (_Atomic uint32_t *)(void *)(ring->reserved + 8);
    if (counter) atomic_fetch_add_explicit(counter, 1, memory_order_relaxed);
    return 1;
}

static uint8_t held_scancodes[512];

static void release_held_keys(input_ring *ring) {
    for (int sc = 0; sc < 512; sc++) {
        if (held_scancodes[sc]) {
            held_scancodes[sc] = 0;
            SDL_Event up;
            memset(&up, 0, sizeof(up));
            up.type = SDL_KEYUP;
            /* SDL_KeyboardEvent: type at 0, timestamp at 4, windowID at 8, state (0) at 12, repeat at 13 */
            /* keysym: scancode at 16 (uint32), sym at 20 (uint32), mod at 24 (uint16) */
            uint32_t val = sc;
            memcpy(up.bytes + 16, &val, sizeof(val));
            uint32_t sym = (1u << 30) | val;
            memcpy(up.bytes + 20, &sym, sizeof(sym));
            push_event(ring, &up);
        }
    }
}

int main(int argc, char **argv) {
    if (argc < 2) {
        fprintf(stderr, "Usage: %s <input_shm_path> [--test]\n", argv[0]);
        return 1;
    }

    int test_mode = (argc >= 3 && strcmp(argv[2], "--test") == 0);
    const char *shm_path = argv[1];

    int fd = open(shm_path, O_RDWR | O_CLOEXEC);
    if (fd < 0) {
        fprintf(stderr, "Failed to open input SHM %s: %s\n", shm_path, strerror(errno));
        return 1;
    }

    struct stat st;
    if (fstat(fd, &st) != 0 || (size_t)st.st_size < INPUT_BYTES) {
        fprintf(stderr, "Invalid input SHM size: %zu (expected %zu)\n", (size_t)st.st_size, (size_t)INPUT_BYTES);
        close(fd);
        return 1;
    }

    input_ring *ring = mmap(NULL, INPUT_BYTES, PROT_READ | PROT_WRITE, MAP_SHARED, fd, 0);
    close(fd);
    if (ring == MAP_FAILED) {
        fprintf(stderr, "Failed to mmap input SHM: %s\n", strerror(errno));
        return 1;
    }

    void *sdl = dlopen("libSDL2-2.0.so.0", RTLD_LAZY);
    if (!sdl) {
        sdl = dlopen("libSDL2.so", RTLD_LAZY);
    }
    if (!sdl) {
        fprintf(stderr, "Failed to load libSDL2: %s\n", dlerror());
        munmap(ring, INPUT_BYTES);
        return 1;
    }

    sdl_init_fn init_fn = (sdl_init_fn)dlsym(sdl, "SDL_Init");
    sdl_quit_fn quit_fn = (sdl_quit_fn)dlsym(sdl, "SDL_Quit");
    sdl_create_window_fn create_window_fn = (sdl_create_window_fn)dlsym(sdl, "SDL_CreateWindow");
    sdl_destroy_window_fn destroy_window_fn = (sdl_destroy_window_fn)dlsym(sdl, "SDL_DestroyWindow");
    sdl_set_window_grab_fn set_window_grab_fn = (sdl_set_window_grab_fn)dlsym(sdl, "SDL_SetWindowGrab");
    sdl_show_cursor_fn show_cursor_fn = (sdl_show_cursor_fn)dlsym(sdl, "SDL_ShowCursor");
    sdl_set_relative_mouse_mode_fn set_relative_mouse_mode_fn = (sdl_set_relative_mouse_mode_fn)dlsym(sdl, "SDL_SetRelativeMouseMode");
    sdl_poll_event_fn poll_event_fn = (sdl_poll_event_fn)dlsym(sdl, "SDL_PollEvent");
    sdl_delay_fn delay_fn = (sdl_delay_fn)dlsym(sdl, "SDL_Delay");
    sdl_raise_window_fn raise_window_fn = (sdl_raise_window_fn)dlsym(sdl, "SDL_RaiseWindow");
    sdl_set_window_input_focus_fn set_window_input_focus_fn = (sdl_set_window_input_focus_fn)dlsym(sdl, "SDL_SetWindowInputFocus");
    sdl_get_window_flags_fn get_window_flags_fn = (sdl_get_window_flags_fn)dlsym(sdl, "SDL_GetWindowFlags");
    sdl_get_error_fn get_error_fn = (sdl_get_error_fn)dlsym(sdl, "SDL_GetError");

    if (!init_fn || !quit_fn || !create_window_fn || !destroy_window_fn ||
        !show_cursor_fn || !set_relative_mouse_mode_fn || !poll_event_fn) {
        set_capture_error(ring, "missing required SDL2 symbols");
        fprintf(stderr, "Missing required SDL2 symbols\n");
        dlclose(sdl);
        munmap(ring, INPUT_BYTES);
        return 1;
    }

    if (init_fn(SDL_INIT_VIDEO | SDL_INIT_EVENTS) < 0) {
        const char *message = get_error_fn ? get_error_fn() : "SDL_Init failed";
        set_capture_error(ring, message);
        fprintf(stderr, "SDL_Init failed\n");
        dlclose(sdl);
        munmap(ring, INPUT_BYTES);
        return 1;
    }

    SDL_Window *win = create_window_fn(
        "loom-doom capture surface",
        SDL_WINDOWPOS_UNDEFINED, SDL_WINDOWPOS_UNDEFINED,
        32, 32,
        SDL_WINDOW_SHOWN | SDL_WINDOW_BORDERLESS | SDL_WINDOW_ALWAYS_ON_TOP
    );

    if (!win) {
        const char *message = get_error_fn ? get_error_fn() : "Failed to create grab window";
        set_capture_error(ring, message);
        fprintf(stderr, "Failed to create grab window\n");
        quit_fn();
        dlclose(sdl);
        munmap(ring, INPUT_BYTES);
        return 1;
    }

    if (raise_window_fn) {
        raise_window_fn(win);
    }
    if (set_window_input_focus_fn && set_window_input_focus_fn(win) < 0) {
        set_capture_error(ring, get_error_fn ? get_error_fn() : "SDL_SetWindowInputFocus failed");
    }
    if (set_window_grab_fn) {
        set_window_grab_fn(win, 1);
    }

    int grab_active = 1;
    show_cursor_fn(SDL_DISABLE);
    int relative_active = set_relative_mouse_mode_fn(1) == 0;
    uint32_t focused = get_window_flags_fn && (get_window_flags_fn(win) & SDL_WINDOW_INPUT_FOCUS);
    uint32_t status = STATUS_RUNNING | (grab_active ? STATUS_GRAB_ACTIVE : 0u) |
                      (focused ? STATUS_FOCUSED : 0u) | (relative_active ? STATUS_RELATIVE : 0u);
    if (!relative_active && get_error_fn) set_capture_error(ring, get_error_fn());
    set_status(ring, status);

    struct sigaction sa;
    memset(&sa, 0, sizeof(sa));
    sa.sa_handler = handle_signal;
    sigaction(SIGINT, &sa, NULL);
    sigaction(SIGTERM, &sa, NULL);
    sigaction(SIGHUP, &sa, NULL);

    /* Signal readiness to parent on stdout */
    printf("READY\n");
    fflush(stdout);

    if (test_mode) {
        /* Synthetic test injection to verify ring buffer writing and held key release */
        SDL_Event test_ev;
        memset(&test_ev, 0, sizeof(test_ev));
        test_ev.type = SDL_KEYDOWN;
        uint32_t test_sc = SDL_SCANCODE_M;
        memcpy(test_ev.bytes + 16, &test_sc, sizeof(test_sc));
        held_scancodes[SDL_SCANCODE_M] = 1;
        push_event(ring, &test_ev);
        release_held_keys(ring);
        g_running = 0;
    }

    while (g_running) {
        SDL_Event ev;
        int got_event = 0;
        while (poll_event_fn(&ev)) {
            got_event = 1;
            if (ev.type == SDL_QUIT) {
                g_running = 0;
                break;
            }

            if (ev.type == SDL_WINDOWEVENT) {
                uint8_t event_id = ev.bytes[12];
                if (event_id == SDL_WINDOWEVENT_FOCUS_LOST) {
                    /* Focus lost: release held keys and show cursor */
                    release_held_keys(ring);
                    set_relative_mouse_mode_fn(0);
                    show_cursor_fn(SDL_ENABLE);
                    status &= ~STATUS_FOCUSED;
                    status &= ~STATUS_RELATIVE;
                    set_status(ring, status);
                } else if (event_id == SDL_WINDOWEVENT_FOCUS_GAINED) {
                    status |= STATUS_FOCUSED;
                    /* Regained focus: re-enable relative mode if grab is active */
                    if (grab_active) {
                        show_cursor_fn(SDL_DISABLE);
                        relative_active = set_relative_mouse_mode_fn(1) == 0;
                        if (relative_active) status |= STATUS_RELATIVE;
                        else {
                            status &= ~STATUS_RELATIVE;
                            if (get_error_fn) set_capture_error(ring, get_error_fn());
                        }
                    }
                    set_status(ring, status);
                }
                continue;
            }

            if (ev.type == SDL_KEYDOWN || ev.type == SDL_KEYUP) {
                uint32_t scancode = 0;
                memcpy(&scancode, ev.bytes + 16, sizeof(scancode));
                uint16_t mods = 0;
                memcpy(&mods, ev.bytes + 24, sizeof(mods));

                if (ev.type == SDL_KEYDOWN) {
                    if (scancode < 512) {
                        held_scancodes[scancode] = 1;
                    }

                    /* Escape or M key toggles mouse grab mode */
                    if (scancode == SDL_SCANCODE_ESCAPE || scancode == SDL_SCANCODE_M) {
                        grab_active = !grab_active;
                        if (grab_active) {
                            show_cursor_fn(SDL_DISABLE);
                            relative_active = set_relative_mouse_mode_fn(1) == 0;
                            if (relative_active) status |= STATUS_RELATIVE;
                            else {
                                status &= ~STATUS_RELATIVE;
                                if (get_error_fn) set_capture_error(ring, get_error_fn());
                            }
                        } else {
                            release_held_keys(ring);
                            set_relative_mouse_mode_fn(0);
                            show_cursor_fn(SDL_ENABLE);
                            status &= ~STATUS_RELATIVE;
                        }
                        if (grab_active) status |= STATUS_GRAB_ACTIVE;
                        else status &= ~STATUS_GRAB_ACTIVE;
                        set_status(ring, status);
                    }

                    /* Ctrl-Q or F10 or Ctrl-C hotkey to quit */
                    if ((scancode == SDL_SCANCODE_Q && (mods & 0x00c0)) || scancode == SDL_SCANCODE_F10) {
                        g_running = 0;
                        break;
                    }
                } else if (ev.type == SDL_KEYUP) {
                    if (scancode < 512) {
                        held_scancodes[scancode] = 0;
                    }
                }

                push_event(ring, &ev);
            } else if (ev.type == SDL_MOUSEMOTION ||
                       ev.type == SDL_MOUSEBUTTONDOWN ||
                       ev.type == SDL_MOUSEBUTTONUP ||
                       ev.type == SDL_MOUSEWHEEL) {
                if (ev.type == SDL_MOUSEBUTTONDOWN && !grab_active) {
                    /* Click re-engages grab */
                    grab_active = 1;
                    show_cursor_fn(SDL_DISABLE);
                    relative_active = set_relative_mouse_mode_fn(1) == 0;
                    if (relative_active) status |= STATUS_RELATIVE;
                    else {
                        status &= ~STATUS_RELATIVE;
                        if (get_error_fn) set_capture_error(ring, get_error_fn());
                    }
                    status |= STATUS_GRAB_ACTIVE;
                    set_status(ring, status);
                }
                if (grab_active) {
                    push_event(ring, &ev);
                }
            }
        }

        if (!got_event && delay_fn) {
            delay_fn(2);
        }
    }

    release_held_keys(ring);
    set_relative_mouse_mode_fn(0);
    set_status(ring, 0);
    show_cursor_fn(SDL_ENABLE);
    if (set_window_grab_fn) {
        set_window_grab_fn(win, 0);
    }
    destroy_window_fn(win);
    quit_fn();
    dlclose(sdl);
    munmap(ring, INPUT_BYTES);

    return 0;
}
