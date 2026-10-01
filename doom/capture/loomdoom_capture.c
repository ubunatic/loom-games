#define _GNU_SOURCE
#include <dlfcn.h>
#include <errno.h>
#include <fcntl.h>
#include <signal.h>
#include <stdbool.h>
#include <stdarg.h>
#include <stddef.h>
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
typedef struct SDL_PixelFormat SDL_PixelFormat;
typedef struct {
    int x, y;
} SDL_Point;
typedef struct {
    uint32_t flags;
    SDL_PixelFormat *format;
} SDL_SurfaceFormatPrefix;

typedef struct {
    uint32_t flags, format;
    int32_t width, height;
} SDL3_SurfaceFormatPrefix;

typedef union {
    uint32_t type;
    uint64_t alignment;
    unsigned char bytes[128];
} SDL3_Event;

typedef struct {
    uint32_t type, reserved;
    uint64_t timestamp;
    uint32_t window_id, keyboard_id;
    int32_t scancode, keycode;
    uint16_t modifiers, raw;
    uint8_t down, repeat;
} SDL3_KeyboardEventLayout;

typedef struct {
    uint32_t type, reserved;
    uint64_t timestamp;
    uint32_t window_id, mouse_id, state;
    float x, y, xrel, yrel;
} SDL3_MouseMotionEventLayout;

typedef struct {
    uint32_t type, reserved;
    uint64_t timestamp;
    uint32_t window_id, mouse_id;
    uint8_t button, down, clicks, padding;
    float x, y;
} SDL3_MouseButtonEventLayout;

typedef struct {
    uint32_t type, reserved;
    uint64_t timestamp;
    uint32_t window_id, mouse_id;
    float x, y;
    int32_t direction;
    float mouse_x, mouse_y;
    int32_t integer_x, integer_y;
} SDL3_MouseWheelEventLayout;

typedef struct {
    uint32_t type, reserved;
    uint64_t timestamp;
    uint32_t window_id;
    int32_t data1, data2;
} SDL3_WindowEventLayout;

typedef struct {
    int x, y, w, h;
} SDL3_Rect;

_Static_assert(offsetof(SDL3_SurfaceFormatPrefix, format) == 4, "SDL3 surface format offset");
_Static_assert(offsetof(SDL3_SurfaceFormatPrefix, width) == 8, "SDL3 surface width offset");
_Static_assert(offsetof(SDL3_SurfaceFormatPrefix, height) == 12, "SDL3 surface height offset");
_Static_assert(sizeof(SDL3_Event) == 128, "SDL3 SDL_Event ABI size");
_Static_assert(offsetof(SDL3_Event, bytes) == 0, "SDL3 SDL_Event byte view");
_Static_assert(offsetof(SDL3_KeyboardEventLayout, keycode) == 28, "SDL3 keycode offset");
_Static_assert(offsetof(SDL3_KeyboardEventLayout, modifiers) == 32, "SDL3 key modifiers offset");
_Static_assert(offsetof(SDL3_KeyboardEventLayout, down) == 36, "SDL3 key down offset");
_Static_assert(sizeof(SDL3_KeyboardEventLayout) == 40, "SDL3 keyboard event size");
_Static_assert(offsetof(SDL3_MouseMotionEventLayout, xrel) == 36, "SDL3 motion xrel offset");
_Static_assert(offsetof(SDL3_MouseMotionEventLayout, yrel) == 40, "SDL3 motion yrel offset");
_Static_assert(sizeof(SDL3_MouseMotionEventLayout) == 48, "SDL3 motion event size");
_Static_assert(offsetof(SDL3_MouseButtonEventLayout, button) == 24, "SDL3 button ID offset");
_Static_assert(offsetof(SDL3_MouseButtonEventLayout, x) == 28, "SDL3 button x offset");
_Static_assert(sizeof(SDL3_MouseButtonEventLayout) == 40, "SDL3 button event size");
_Static_assert(offsetof(SDL3_MouseWheelEventLayout, x) == 24, "SDL3 wheel x offset");
_Static_assert(offsetof(SDL3_MouseWheelEventLayout, direction) == 32, "SDL3 wheel direction offset");
_Static_assert(offsetof(SDL3_MouseWheelEventLayout, integer_x) == 44, "SDL3 wheel integer x offset");
_Static_assert(offsetof(SDL3_MouseWheelEventLayout, integer_y) == 48, "SDL3 wheel integer y offset");
_Static_assert(sizeof(SDL3_MouseWheelEventLayout) == 56, "SDL3 wheel event size");
_Static_assert(offsetof(SDL3_WindowEventLayout, window_id) == 16, "SDL3 window ID offset");
_Static_assert(offsetof(SDL3_WindowEventLayout, data1) == 20, "SDL3 window data1 offset");
_Static_assert(offsetof(SDL3_WindowEventLayout, data2) == 24, "SDL3 window data2 offset");
_Static_assert(sizeof(SDL3_WindowEventLayout) == 32, "SDL3 window event size");

typedef struct {
    uint32_t type, timestamp, window_id;
    uint8_t event, padding[3];
    int32_t data1, data2;
} SDL_WindowEventLayout;

typedef struct {
    uint32_t type, timestamp, window_id;
    uint8_t state, repeat, padding[2];
    int32_t scancode, symbol;
    uint16_t modifiers, padding2;
    uint32_t unused;
} SDL_KeyboardEventLayout;

typedef union SDL_Event {
    uint32_t type;
    uint64_t alignment;
    unsigned char bytes[56];
} SDL_Event;

_Static_assert(sizeof(SDL_Event) == 56, "SDL2 SDL_Event ABI size");
_Static_assert(offsetof(SDL_Event, bytes) == 0, "SDL2 SDL_Event byte view");
_Static_assert(offsetof(SDL_WindowEventLayout, event) == 12, "SDL2 window event ID offset");
_Static_assert(offsetof(SDL_KeyboardEventLayout, scancode) == 16, "SDL2 key scancode offset");
_Static_assert(offsetof(SDL_KeyboardEventLayout, modifiers) == 24, "SDL2 key modifiers offset");
_Static_assert(offsetof(SDL_SurfaceFormatPrefix, format) == 8, "SDL2 surface format offset");
_Static_assert(sizeof(SDL_Point) == 8, "SDL2 point ABI size");

#define INPUT_CAPACITY 256u
#define INPUT_BYTES (64u + INPUT_CAPACITY * 56u)
#define STATUS_RUNNING 1u
#define STATUS_GRAB_ACTIVE 2u
#define STATUS_FOCUSED 4u
#define STATUS_RELATIVE 8u
#define STATUS_ERROR 16u
#define CAPTURE_REQUEST_REGRAB 1u
typedef struct {
    _Atomic uint32_t head, tail;
    unsigned char reserved[56];
    SDL_Event events[INPUT_CAPACITY];
} input_ring;
_Static_assert(sizeof(input_ring) == INPUT_BYTES, "input ring ABI");
_Static_assert(offsetof(input_ring, reserved) + 12 == 20, "capture request SHM offset");
_Static_assert(offsetof(input_ring, reserved) + 16 == 24, "capture error SHM offset");

enum {
    SDL_INIT_VIDEO = 0x00000020u,
    SDL_INIT_EVENTS = 0x00004000u,
    SDL_WINDOW_SHOWN = 0x00000004u,
    SDL_WINDOW_BORDERLESS = 0x00000010u,
    SDL_WINDOW_INPUT_FOCUS = 0x00000200u,
    SDL_WINDOW_ALWAYS_ON_TOP = 0x00008000u,
    SDL_WINDOW_FULLSCREEN = 0x00000001u,
    SDL_WINDOW_FULLSCREEN_DESKTOP = 0x00001001u,
    SDL_WINDOW_MOUSE_FOCUS = 0x00000400u,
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
    SDL_WINDOWEVENT_ENTER = 10,
    SDL_WINDOWEVENT_LEAVE = 11,
    SDL_SCANCODE_M = 16,
    SDL_SCANCODE_Q = 20,
    SDL_SCANCODE_ESCAPE = 41,
    SDL_SCANCODE_F10 = 67
};

enum {
    SDL3_INIT_VIDEO = 0x00000020u,
    SDL3_INIT_EVENTS = 0x00004000u,
    SDL3_WINDOW_FULLSCREEN = 0x0000000000000001ULL,
    SDL3_WINDOW_BORDERLESS = 0x0000000000000010ULL,
    SDL3_WINDOW_INPUT_FOCUS = 0x0000000000000200ULL,
    SDL3_WINDOW_TRANSPARENT = 0x0000000040000000ULL,
    SDL3_EVENT_QUIT = 0x100,
    SDL3_EVENT_WINDOW_SHOWN = 0x202,
    SDL3_EVENT_WINDOW_EXPOSED = 0x204,
    SDL3_EVENT_WINDOW_RESIZED = 0x206,
    SDL3_EVENT_WINDOW_PIXEL_SIZE_CHANGED = 0x207,
    SDL3_EVENT_WINDOW_MOUSE_ENTER = 0x20c,
    SDL3_EVENT_WINDOW_MOUSE_LEAVE = 0x20d,
    SDL3_EVENT_WINDOW_FOCUS_GAINED = 0x20e,
    SDL3_EVENT_WINDOW_FOCUS_LOST = 0x20f,
    SDL3_EVENT_WINDOW_CLOSE_REQUESTED = 0x210,
    SDL3_EVENT_WINDOW_ENTER_FULLSCREEN = 0x217,
    SDL3_EVENT_WINDOW_LEAVE_FULLSCREEN = 0x218,
    SDL3_EVENT_KEY_DOWN = 0x300,
    SDL3_EVENT_KEY_UP = 0x301,
    SDL3_EVENT_MOUSE_MOTION = 0x400,
    SDL3_EVENT_MOUSE_BUTTON_DOWN = 0x401,
    SDL3_EVENT_MOUSE_BUTTON_UP = 0x402,
    SDL3_EVENT_MOUSE_WHEEL = 0x403,
    SDL3_KEY_ESCAPE = 0x1b
};

#define SDL_WINDOW_EVENT_ID_OFFSET ((unsigned)offsetof(SDL_WindowEventLayout, event))
#define SDL_KEY_SCANCODE_OFFSET ((unsigned)offsetof(SDL_KeyboardEventLayout, scancode))
#define SDL_KEY_MODIFIERS_OFFSET ((unsigned)offsetof(SDL_KeyboardEventLayout, modifiers))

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
typedef const char *(*sdl_get_current_video_driver_fn)(void);
typedef void *(*sdl_get_window_surface_fn)(SDL_Window *);
typedef const char *(*sdl_get_pixel_format_name_fn)(uint32_t);
typedef int (*sdl_pixel_format_enum_to_masks_fn)(uint32_t, int *, uint32_t *, uint32_t *, uint32_t *, uint32_t *);
typedef uint32_t (*sdl_map_rgba_fn)(const SDL_PixelFormat *, uint8_t, uint8_t, uint8_t, uint8_t);
typedef int (*sdl_fill_rect_fn)(void *, const void *, uint32_t);
typedef int (*sdl_update_window_surface_fn)(SDL_Window *);
typedef int (*sdl_set_window_opacity_fn)(SDL_Window *, float);
typedef uint32_t (*sdl_get_global_mouse_state_fn)(int *, int *);
typedef int (*sdl_get_point_display_index_fn)(const SDL_Point *);
typedef int (*sdl_set_window_fullscreen_fn)(SDL_Window *, uint32_t);
typedef void (*sdl_set_window_size_fn)(SDL_Window *, int, int);

static volatile sig_atomic_t g_running = 1;
static volatile sig_atomic_t g_signal_received;
static FILE *g_trace;

static void set_capture_error(input_ring *ring, const char *message);

static void tracef(const char *format, ...) {
    if (!g_trace) return;
    struct timespec now;
    if (clock_gettime(CLOCK_MONOTONIC, &now) == 0) {
        fprintf(g_trace, "[%lld.%03ld] ", (long long)now.tv_sec, now.tv_nsec / 1000000L);
    } else {
        fputs("[time-unavailable] ", g_trace);
    }
    va_list args;
    va_start(args, format);
    vfprintf(g_trace, format, args);
    va_end(args);
    fputc('\n', g_trace);
    fflush(g_trace);
}

static void trace_event(const SDL_Event *ev) {
    uint32_t window_id = 0;
    if (ev->type == SDL_WINDOWEVENT || ev->type == SDL_KEYDOWN || ev->type == SDL_KEYUP ||
        ev->type == SDL_MOUSEMOTION || ev->type == SDL_MOUSEBUTTONDOWN ||
        ev->type == SDL_MOUSEBUTTONUP || ev->type == SDL_MOUSEWHEEL) {
        memcpy(&window_id, ev->bytes + 8, sizeof(window_id));
    }
    if (ev->type == SDL_WINDOWEVENT) {
        tracef("event type=0x%03x window_id=%u window_event_id=%u", ev->type, window_id,
               ev->bytes[SDL_WINDOW_EVENT_ID_OFFSET]);
    } else {
        tracef("event type=0x%03x window_id=%u", ev->type, window_id);
    }
}

static int apply_window_opacity(SDL_Window *win, sdl_set_window_opacity_fn set_opacity_fn,
                                sdl_get_error_fn get_error_fn, const char *reason) {
    if (!set_opacity_fn) {
        tracef("opacity fallback method=SDL_SetWindowOpacity unavailable reason=%s", reason);
        return -1;
    }
    if (set_opacity_fn(win, 0.5f) < 0) {
        const char *error = get_error_fn ? get_error_fn() : "SDL_SetWindowOpacity failed";
        tracef("opacity fallback method=SDL_SetWindowOpacity opacity=0.50 reason=%s error=%s",
               reason, error);
        return -1;
    }
    tracef("opacity fallback method=SDL_SetWindowOpacity opacity=0.50 reason=%s", reason);
    return 0;
}

static int present_capture_surface(SDL_Window *win,
                                   sdl_get_window_surface_fn get_surface_fn,
                                   sdl_get_pixel_format_name_fn get_format_name_fn,
                                   sdl_pixel_format_enum_to_masks_fn format_masks_fn,
                                   sdl_map_rgba_fn map_rgba_fn,
                                   sdl_fill_rect_fn fill_rect_fn,
                                   sdl_update_window_surface_fn update_surface_fn,
                                   sdl_set_window_opacity_fn set_opacity_fn,
                                   sdl_get_error_fn get_error_fn,
                                   input_ring *ring) {
    if (!get_surface_fn || !map_rgba_fn || !fill_rect_fn || !update_surface_fn) {
        set_capture_error(ring, "missing SDL2 window surface symbols");
        tracef("surface error: missing SDL2 window surface symbols");
        apply_window_opacity(win, set_opacity_fn, get_error_fn, "surface symbols unavailable");
        return -1;
    }

    void *surface = get_surface_fn(win);
    if (!surface) {
        const char *error = get_error_fn ? get_error_fn() : "SDL_GetWindowSurface failed";
        set_capture_error(ring, error);
        tracef("surface error: %s", error);
        apply_window_opacity(win, set_opacity_fn, get_error_fn, "SDL_GetWindowSurface failed");
        return -1;
    }

    SDL_PixelFormat *format = NULL;
    memcpy(&format, (unsigned char *)surface + offsetof(SDL_SurfaceFormatPrefix, format), sizeof(format));
    uint32_t format_code = 0;
    memcpy(&format_code, format, sizeof(format_code));
    int bits_per_pixel = 0;
    uint32_t red_mask = 0, green_mask = 0, blue_mask = 0, alpha_mask = 0;
    int format_known = format_masks_fn &&
                       format_masks_fn(format_code, &bits_per_pixel, &red_mask, &green_mask,
                                       &blue_mask, &alpha_mask);
    const char *format_name = get_format_name_fn ? get_format_name_fn(format_code) : NULL;
    tracef("surface format=%s code=0x%08x bpp=%d masks=R%08x,G%08x,B%08x,A%08x alpha=%s",
           format_name ? format_name : "(unavailable)", format_code, bits_per_pixel,
           red_mask, green_mask, blue_mask, alpha_mask,
           format_known && alpha_mask ? "yes" : "no");
    if (!format_known) {
        const char *error = get_error_fn ? get_error_fn() : "SDL_PixelFormatEnumToMasks failed";
        tracef("surface format error: %s", error);
    }

    uint32_t magenta = map_rgba_fn(format, 255, 32, 160, 128);
    if (fill_rect_fn(surface, NULL, magenta) < 0) {
        const char *error = get_error_fn ? get_error_fn() : "SDL window surface update failed";
        set_capture_error(ring, error);
        tracef("surface fill error: %s", error);
        apply_window_opacity(win, set_opacity_fn, get_error_fn, "SDL_FillRect failed");
        return -1;
    }
    if (update_surface_fn(win) < 0) {
        const char *error = get_error_fn ? get_error_fn() : "SDL_UpdateWindowSurface failed";
        set_capture_error(ring, error);
        tracef("surface update error: %s", error);
        apply_window_opacity(win, set_opacity_fn, get_error_fn, "SDL_UpdateWindowSurface failed");
        return -1;
    }

    tracef("surface method=SDL_MapRGBA color=magenta alpha=128 presented");
    if (!format_known || !alpha_mask) {
        apply_window_opacity(win, set_opacity_fn, get_error_fn, "surface pixel format has no alpha channel");
    }
    return 0;
}

static int elapsed_ms(struct timespec start, struct timespec now) {
    long long seconds = (long long)now.tv_sec - (long long)start.tv_sec;
    long nanoseconds = now.tv_nsec - start.tv_nsec;
    return (int)(seconds * 1000 + nanoseconds / 1000000L);
}

static void trace_mouse_motion_rate(struct timespec *bucket, uint32_t *count) {
    struct timespec now;
    if (clock_gettime(CLOCK_MONOTONIC, &now) != 0) return;
    int interval = elapsed_ms(*bucket, now);
    if (interval < 1000) return;
    tracef("phase=shrink mouse_motion_count_per_second=%u interval_ms=%d", *count, interval);
    *count = 0;
    *bucket = now;
}

static void set_status(input_ring *ring, uint32_t flags) {
	uint32_t error = atomic_load_explicit((_Atomic uint32_t *)(void *)(ring->reserved), memory_order_relaxed) & STATUS_ERROR;
	atomic_store_explicit((_Atomic uint32_t *)(void *)(ring->reserved), flags | error, memory_order_release);
}

static void set_capture_error(input_ring *ring, const char *message) {
    uint32_t flags = atomic_load_explicit((_Atomic uint32_t *)(void *)(ring->reserved), memory_order_relaxed);
    if (flags & STATUS_ERROR) return;
    if (!message || !*message) message = "unspecified SDL2 error";
    size_t len = strlen(message);
    if (len > 40u) len = 40u;
    memset(ring->reserved + 16, 0, 40u);
    memcpy(ring->reserved + 16, message, len);
    atomic_fetch_or_explicit((_Atomic uint32_t *)(void *)(ring->reserved), STATUS_ERROR, memory_order_release);
}

static int sdl3_present_surface(SDL_Window *window,
                               void *(*get_surface)(SDL_Window *),
                               uint32_t (*map_rgba)(void *, uint8_t, uint8_t, uint8_t, uint8_t),
                               bool (*fill_rect)(void *, const void *, uint32_t),
                               bool (*update_surface)(SDL_Window *),
                               const char *(*pixel_format_name)(uint32_t),
                               const char *(*get_error)(void), input_ring *ring,
                               uint8_t alpha, const char *reason) {
    void *surface = get_surface(window);
    if (!surface) {
        const char *error = get_error();
        tracef("SDL3 present reason=%s surface error=%s", reason, error);
        set_capture_error(ring, error);
        return 0;
    }
    const SDL3_SurfaceFormatPrefix *surface_info = (const SDL3_SurfaceFormatPrefix *)surface;
    const char *name = pixel_format_name ? pixel_format_name(surface_info->format) : NULL;
    uint32_t color = map_rgba(surface, 255, 32, 160, alpha);
    if (!fill_rect(surface, NULL, color)) {
        const char *error = get_error();
        tracef("SDL3 present reason=%s fill error=%s", reason, error);
        set_capture_error(ring, error);
        return 0;
    }
    if (!update_surface(window)) {
        const char *error = get_error();
        tracef("SDL3 present reason=%s update error=%s", reason, error);
        set_capture_error(ring, error);
        return 0;
    }
    tracef("SDL3 present reason=%s size=%dx%d format=%s alpha=0x%02x tint=%s",
           reason, surface_info->width, surface_info->height,
           name ? name : "(unavailable)", alpha, alpha ? "on" : "off");
    return 1;
}

static void handle_signal(int sig) {
    g_signal_received = sig;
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
static uint32_t held_key_symbols[512];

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
            memcpy(up.bytes + SDL_KEY_SCANCODE_OFFSET, &val, sizeof(val));
            uint32_t sym = held_key_symbols[sc] ? held_key_symbols[sc] : ((1u << 30) | val);
            held_key_symbols[sc] = 0;
            memcpy(up.bytes + offsetof(SDL_KeyboardEventLayout, symbol), &sym, sizeof(sym));
            push_event(ring, &up);
        }
    }
}

static const char *sdl3_window_event_name(uint32_t type) {
    switch (type) {
    case 0x202: return "SHOWN";
    case 0x203: return "HIDDEN";
    case SDL3_EVENT_WINDOW_EXPOSED: return "EXPOSED";
    case 0x205: return "MOVED";
    case 0x206: return "RESIZED";
    case SDL3_EVENT_WINDOW_PIXEL_SIZE_CHANGED: return "PIXEL_SIZE_CHANGED";
    case 0x208: return "METAL_VIEW_RESIZED";
    case 0x209: return "MINIMIZED";
    case 0x20a: return "MAXIMIZED";
    case 0x20b: return "RESTORED";
    case SDL3_EVENT_WINDOW_MOUSE_ENTER: return "MOUSE_ENTER";
    case SDL3_EVENT_WINDOW_MOUSE_LEAVE: return "MOUSE_LEAVE";
    case SDL3_EVENT_WINDOW_FOCUS_GAINED: return "FOCUS_GAINED";
    case SDL3_EVENT_WINDOW_FOCUS_LOST: return "FOCUS_LOST";
    case SDL3_EVENT_WINDOW_CLOSE_REQUESTED: return "CLOSE_REQUESTED";
    case 0x211: return "HIT_TEST";
    case 0x212: return "ICC_PROFILE_CHANGED";
    case 0x213: return "DISPLAY_CHANGED";
    case 0x214: return "DISPLAY_SCALE_CHANGED";
    case 0x215: return "SAFE_AREA_CHANGED";
    case 0x216: return "OCCLUDED";
    case SDL3_EVENT_WINDOW_ENTER_FULLSCREEN: return "ENTER_FULLSCREEN";
    case SDL3_EVENT_WINDOW_LEAVE_FULLSCREEN: return "LEAVE_FULLSCREEN";
    case 0x219: return "DESTROYED";
    case 0x21a: return "HDR_STATE_CHANGED";
    case 0x21b: return "SETTINGS_CHANGED";
    default: return "UNKNOWN_WINDOW_EVENT";
    }
}

static int sdl3_is_window_event(uint32_t type) {
    return type >= 0x202 && type <= 0x21b;
}

static void trace_sdl3_window_event(const SDL3_Event *event) {
    const SDL3_WindowEventLayout *window = (const SDL3_WindowEventLayout *)(const void *)event->bytes;
    tracef("SDL3 window_event=%s type=0x%x window_id=%u data1=%d data2=%d",
           sdl3_window_event_name(event->type), event->type,
           window->window_id, window->data1, window->data2);
}

static int32_t sdl3_float_to_int(float value) {
    if (value > 2147483000.0f) return INT32_MAX;
    if (value < -2147483000.0f) return INT32_MIN;
    return (int32_t)value;
}

static void sdl3_set_common_sdl2_fields(SDL_Event *target, uint64_t timestamp, uint32_t window_id) {
    uint32_t sdl2_timestamp = (uint32_t)(timestamp / 1000000ULL);
    memcpy(target->bytes + 4, &sdl2_timestamp, sizeof(sdl2_timestamp));
    memcpy(target->bytes + 8, &window_id, sizeof(window_id));
}

static int sdl3_to_sdl2_event(const SDL3_Event *source, SDL_Event *target) {
    memset(target, 0, sizeof(*target));
    uint64_t timestamp = 0;
    uint32_t window_id = 0;
    memcpy(&timestamp, source->bytes + 8, sizeof(timestamp));
    memcpy(&window_id, source->bytes + 16, sizeof(window_id));
    target->type = source->type;
    sdl3_set_common_sdl2_fields(target, timestamp, window_id);

    if (source->type == SDL3_EVENT_KEY_DOWN || source->type == SDL3_EVENT_KEY_UP) {
        const SDL3_KeyboardEventLayout *key = (const SDL3_KeyboardEventLayout *)(const void *)source->bytes;
        int32_t scancode = key->scancode, keycode = key->keycode;
        uint16_t modifiers = key->modifiers;
        target->bytes[12] = key->down ? 1 : 0;
        target->bytes[13] = key->repeat;
        memcpy(target->bytes + 16, &scancode, sizeof(scancode));
        memcpy(target->bytes + 20, &keycode, sizeof(keycode));
        memcpy(target->bytes + 24, &modifiers, sizeof(modifiers));
        return 1;
    }
    if (source->type == SDL3_EVENT_MOUSE_MOTION) {
        const SDL3_MouseMotionEventLayout *motion = (const SDL3_MouseMotionEventLayout *)(const void *)source->bytes;
        int32_t x = sdl3_float_to_int(motion->x), y = sdl3_float_to_int(motion->y);
        int32_t xrel = sdl3_float_to_int(motion->xrel), yrel = sdl3_float_to_int(motion->yrel);
        memcpy(target->bytes + 12, &motion->mouse_id, sizeof(motion->mouse_id));
        memcpy(target->bytes + 16, &motion->state, sizeof(motion->state));
        memcpy(target->bytes + 20, &x, sizeof(x));
        memcpy(target->bytes + 24, &y, sizeof(y));
        memcpy(target->bytes + 28, &xrel, sizeof(xrel));
        memcpy(target->bytes + 32, &yrel, sizeof(yrel));
        return 1;
    }
    if (source->type == SDL3_EVENT_MOUSE_BUTTON_DOWN || source->type == SDL3_EVENT_MOUSE_BUTTON_UP) {
        const SDL3_MouseButtonEventLayout *button = (const SDL3_MouseButtonEventLayout *)(const void *)source->bytes;
        int32_t x = sdl3_float_to_int(button->x), y = sdl3_float_to_int(button->y);
        memcpy(target->bytes + 12, &button->mouse_id, sizeof(button->mouse_id));
        target->bytes[16] = button->button;
        target->bytes[17] = button->down ? 1 : 0;
        target->bytes[18] = button->clicks;
        memcpy(target->bytes + 20, &x, sizeof(x));
        memcpy(target->bytes + 24, &y, sizeof(y));
        return 1;
    }
    if (source->type == SDL3_EVENT_MOUSE_WHEEL) {
        const SDL3_MouseWheelEventLayout *wheel = (const SDL3_MouseWheelEventLayout *)(const void *)source->bytes;
        int32_t x = wheel->integer_x, y = wheel->integer_y;
        int32_t mouse_x = sdl3_float_to_int(wheel->mouse_x), mouse_y = sdl3_float_to_int(wheel->mouse_y);
        memcpy(target->bytes + 12, &wheel->mouse_id, sizeof(wheel->mouse_id));
        memcpy(target->bytes + 16, &x, sizeof(x));
        memcpy(target->bytes + 20, &y, sizeof(y));
        memcpy(target->bytes + 24, &wheel->direction, sizeof(wheel->direction));
        memcpy(target->bytes + 28, &wheel->x, sizeof(wheel->x));
        memcpy(target->bytes + 32, &wheel->y, sizeof(wheel->y));
        memcpy(target->bytes + 36, &mouse_x, sizeof(mouse_x));
        memcpy(target->bytes + 40, &mouse_y, sizeof(mouse_y));
        return 1;
    }
    return 0;
}

static int run_sdl3_capture(input_ring *ring) {
    typedef bool (*init_fn)(uint32_t);
    typedef void (*quit_fn)(void);
    typedef SDL_Window *(*create_window_fn)(const char *, int, int, uint64_t);
    typedef void (*destroy_window_fn)(SDL_Window *);
    typedef uint64_t (*get_window_flags_fn)(SDL_Window *);
    typedef bool (*window_fn)(SDL_Window *);
    typedef bool (*visibility_fn)(SDL_Window *);
    typedef bool (*relative_mode_fn)(SDL_Window *, bool);
    typedef bool (*poll_event_fn)(SDL3_Event *);
    typedef void (*delay_fn)(uint32_t);
    typedef bool (*fullscreen_fn)(SDL_Window *, bool);
    typedef bool (*sync_window_fn)(SDL_Window *);
    typedef uint32_t (*get_display_fn)(SDL_Window *);
    typedef bool (*get_display_bounds_fn)(uint32_t, SDL3_Rect *);
    typedef bool (*set_window_position_fn)(SDL_Window *, int, int);
    typedef bool (*set_window_size_fn)(SDL_Window *, int, int);
    typedef void (*get_window_size_fn)(SDL_Window *, int *, int *);
    typedef void *(*get_surface_fn)(SDL_Window *);
    typedef uint32_t (*map_rgba_fn)(void *, uint8_t, uint8_t, uint8_t, uint8_t);
    typedef bool (*fill_surface_fn)(void *, const void *, uint32_t);
    typedef bool (*update_surface_fn)(SDL_Window *);
    typedef const char *(*string_fn)(void);
    typedef const char *(*format_name_fn)(uint32_t);

    void *sdl = dlopen("libSDL3.so.0", RTLD_NOW | RTLD_LOCAL);
    if (!sdl) {
        tracef("SDL3 dlopen error: %s", dlerror());
        return 1;
    }
#define SDL3_SYM(type, name) type name = (type)dlsym(sdl, "SDL_" #name)
    SDL3_SYM(init_fn, Init);
    SDL3_SYM(quit_fn, Quit);
    SDL3_SYM(create_window_fn, CreateWindow);
    SDL3_SYM(destroy_window_fn, DestroyWindow);
    SDL3_SYM(get_window_flags_fn, GetWindowFlags);
    SDL3_SYM(window_fn, RaiseWindow);
    SDL3_SYM(visibility_fn, ShowWindow);
    SDL3_SYM(visibility_fn, HideWindow);
    SDL3_SYM(relative_mode_fn, SetWindowRelativeMouseMode);
    SDL3_SYM(poll_event_fn, PollEvent);
    SDL3_SYM(delay_fn, Delay);
    SDL3_SYM(fullscreen_fn, SetWindowFullscreen);
    SDL3_SYM(sync_window_fn, SyncWindow);
    SDL3_SYM(get_display_fn, GetDisplayForWindow);
    SDL3_SYM(get_display_bounds_fn, GetDisplayBounds);
    SDL3_SYM(set_window_position_fn, SetWindowPosition);
    SDL3_SYM(set_window_size_fn, SetWindowSize);
    SDL3_SYM(get_window_size_fn, GetWindowSize);
    SDL3_SYM(get_surface_fn, GetWindowSurface);
    SDL3_SYM(map_rgba_fn, MapSurfaceRGBA);
    SDL3_SYM(fill_surface_fn, FillSurfaceRect);
    SDL3_SYM(update_surface_fn, UpdateWindowSurface);
    SDL3_SYM(string_fn, GetCurrentVideoDriver);
    SDL3_SYM(string_fn, GetError);
    SDL3_SYM(format_name_fn, GetPixelFormatName);
#undef SDL3_SYM
    int missing_symbol = 0;
#define SDL3_REQUIRE(name) do { \
        if (!(name)) { \
            tracef("SDL3 missing symbol=SDL_" #name); \
            set_capture_error(ring, "SDL3 required symbol missing; see capture trace"); \
            missing_symbol = 1; \
        } \
    } while (0)
    SDL3_REQUIRE(Init);
    SDL3_REQUIRE(Quit);
    SDL3_REQUIRE(CreateWindow);
    SDL3_REQUIRE(DestroyWindow);
    SDL3_REQUIRE(GetWindowFlags);
    SDL3_REQUIRE(RaiseWindow);
    SDL3_REQUIRE(ShowWindow);
    SDL3_REQUIRE(HideWindow);
    SDL3_REQUIRE(SetWindowRelativeMouseMode);
    SDL3_REQUIRE(PollEvent);
    SDL3_REQUIRE(Delay);
    SDL3_REQUIRE(SetWindowFullscreen);
    SDL3_REQUIRE(SyncWindow);
    SDL3_REQUIRE(GetDisplayForWindow);
    SDL3_REQUIRE(GetDisplayBounds);
    SDL3_REQUIRE(SetWindowPosition);
    SDL3_REQUIRE(SetWindowSize);
    SDL3_REQUIRE(GetWindowSize);
    SDL3_REQUIRE(GetWindowSurface);
    SDL3_REQUIRE(MapSurfaceRGBA);
    SDL3_REQUIRE(FillSurfaceRect);
    SDL3_REQUIRE(UpdateWindowSurface);
    SDL3_REQUIRE(GetError);
#undef SDL3_REQUIRE
    if (missing_symbol) {
        dlclose(sdl);
        return 1;
    }
    if (!Init(SDL3_INIT_VIDEO | SDL3_INIT_EVENTS)) {
        tracef("SDL3_Init error: %s", GetError());
        set_capture_error(ring, GetError());
        dlclose(sdl);
        return 1;
    }

    const char *driver = GetCurrentVideoDriver ? GetCurrentVideoDriver() : NULL;
    tracef("SDL3 video_driver=%s", driver ? driver : "(unavailable)");
    const uint64_t flags = SDL3_WINDOW_BORDERLESS | SDL3_WINDOW_TRANSPARENT;
    SDL_Window *window = CreateWindow("loom-doom SDL3 capture surface", 1280, 720, flags);
    if (!window) {
        tracef("SDL3_CreateWindow error: %s", GetError());
        set_capture_error(ring, GetError());
        Quit();
        dlclose(sdl);
        return 1;
    }
    const char *tint_env = getenv("LOOM_DOOM_CAPTURE_TINT");
    uint8_t alpha = tint_env && strcmp(tint_env, "1") == 0 ? 0x20 : 0;
    tracef("SDL3 tint=%s", alpha ? "enabled" : "disabled");
    bool fullscreen_entered = false;
    if (!SetWindowFullscreen(window, true)) tracef("SDL3_SetWindowFullscreen error: %s", GetError());
    if (!SyncWindow(window)) tracef("SDL3_SyncWindow error: %s", GetError());
    struct timespec fullscreen_started, now;
    clock_gettime(CLOCK_MONOTONIC, &fullscreen_started);
    while (1) {
        clock_gettime(CLOCK_MONOTONIC, &now);
        if (elapsed_ms(fullscreen_started, now) >= 1000 || fullscreen_entered) break;
        SDL3_Event pending;
        while (PollEvent(&pending)) {
            if (sdl3_is_window_event(pending.type)) {
                trace_sdl3_window_event(&pending);
                if (pending.type == SDL3_EVENT_WINDOW_ENTER_FULLSCREEN) fullscreen_entered = true;
                if (pending.type == SDL3_EVENT_WINDOW_RESIZED ||
                    pending.type == SDL3_EVENT_WINDOW_PIXEL_SIZE_CHANGED ||
                    pending.type == SDL3_EVENT_WINDOW_EXPOSED) {
                    sdl3_present_surface(window, GetWindowSurface, MapSurfaceRGBA, FillSurfaceRect,
                                         UpdateWindowSurface, GetPixelFormatName, GetError, ring,
                                         alpha, sdl3_window_event_name(pending.type));
                }
            }
        }
        Delay(5);
    }
    if (fullscreen_entered) {
        tracef("SDL3 fullscreen path=ENTER_FULLSCREEN");
    } else {
        tracef("SDL3 fullscreen fallback=display-bounds reason=ENTER_FULLSCREEN timeout");
        if (SetWindowFullscreen(window, false) && !SyncWindow(window)) {
            tracef("SDL3_SyncWindow after fullscreen leave error: %s", GetError());
        }
        SDL3_Rect bounds = {0, 0, 0, 0};
        uint32_t display = GetDisplayForWindow(window);
        if (GetDisplayBounds(display, &bounds) && bounds.w > 0 && bounds.h > 0) {
            bool positioned = SetWindowPosition(window, bounds.x, bounds.y);
            bool sized = SetWindowSize(window, bounds.w, bounds.h);
            bool synced = SyncWindow(window);
            tracef("SDL3 fullscreen fallback=display-bounds display=%u rect=%d,%d %dx%d position=%s size=%s sync=%s",
                   display, bounds.x, bounds.y, bounds.w, bounds.h,
                   positioned ? "ok" : "error", sized ? "ok" : "error", synced ? "ok" : "error");
        } else {
            tracef("SDL3 display-bounds fallback error: %s", GetError());
        }
    }
    int window_w = 0, window_h = 0;
    GetWindowSize(window, &window_w, &window_h);
    tracef("SDL3 final window size=%dx%d flags=0x%016llx",
           window_w, window_h, (unsigned long long)GetWindowFlags(window));

    sdl3_present_surface(window, GetWindowSurface, MapSurfaceRGBA, FillSurfaceRect,
                         UpdateWindowSurface, GetPixelFormatName, GetError, ring,
                         alpha, "initial-fullscreen");
    if (!RaiseWindow(window)) tracef("SDL3_RaiseWindow error: %s", GetError());
    bool grab_active = true;
    bool focused = (GetWindowFlags(window) & SDL3_WINDOW_INPUT_FOCUS) != 0;
    bool relative_active = SetWindowRelativeMouseMode(window, true);
    if (!relative_active) {
        tracef("SDL3_SetWindowRelativeMouseMode error: %s", GetError());
        set_capture_error(ring, GetError());
    } else tracef("SDL3 relative_mouse_mode=active");
    uint32_t status = STATUS_RUNNING | STATUS_GRAB_ACTIVE |
                      (focused ? STATUS_FOCUSED : 0u) | (relative_active ? STATUS_RELATIVE : 0u);
    set_status(ring, status);

    printf("READY\n");
    fflush(stdout);

    SDL3_Event event;
    struct timespec bucket;
    clock_gettime(CLOCK_MONOTONIC, &bucket);
    _Atomic uint32_t *key_counter = (_Atomic uint32_t *)(void *)(ring->reserved + 4);
    _Atomic uint32_t *mouse_counter = (_Atomic uint32_t *)(void *)(ring->reserved + 8);
    uint32_t last_key_count = atomic_load_explicit(key_counter, memory_order_relaxed);
    uint32_t last_mouse_count = atomic_load_explicit(mouse_counter, memory_order_relaxed);
    float motion_remainder_x = 0.0f, motion_remainder_y = 0.0f;
    g_running = 1;
    g_signal_received = 0;
    struct sigaction sa;
    memset(&sa, 0, sizeof(sa));
    sa.sa_handler = handle_signal;
    sigaction(SIGINT, &sa, NULL);
    sigaction(SIGTERM, &sa, NULL);
    const char *exit_reason = "unknown";
    tracef("SDL3 capture running");
    while (g_running) {
        while (PollEvent(&event)) {
            if (sdl3_is_window_event(event.type)) {
                trace_sdl3_window_event(&event);
                if (event.type == SDL3_EVENT_WINDOW_FOCUS_GAINED) {
                    focused = true;
                    status |= STATUS_FOCUSED;
                    if (grab_active) {
                        relative_active = SetWindowRelativeMouseMode(window, true);
                        if (relative_active) status |= STATUS_RELATIVE;
                        else {
                            status &= ~STATUS_RELATIVE;
                            set_capture_error(ring, GetError());
                            tracef("SDL3 relative mode on focus error: %s", GetError());
                        }
                    }
                    set_status(ring, status);
                } else if (event.type == SDL3_EVENT_WINDOW_FOCUS_LOST) {
                    focused = false;
                    status &= ~STATUS_FOCUSED;
                    status &= ~STATUS_RELATIVE;
                    relative_active = false;
                    release_held_keys(ring);
                    SetWindowRelativeMouseMode(window, false);
                    set_status(ring, status);
                } else if (event.type == SDL3_EVENT_WINDOW_CLOSE_REQUESTED) {
                    exit_reason = "window-close";
                    g_running = 0;
                } else if (event.type == SDL3_EVENT_WINDOW_RESIZED ||
                           event.type == SDL3_EVENT_WINDOW_PIXEL_SIZE_CHANGED ||
                           event.type == SDL3_EVENT_WINDOW_EXPOSED) {
                    sdl3_present_surface(window, GetWindowSurface, MapSurfaceRGBA, FillSurfaceRect,
                                         UpdateWindowSurface, GetPixelFormatName, GetError, ring,
                                         alpha, sdl3_window_event_name(event.type));
                }
                continue;
            }
            if (event.type == SDL3_EVENT_QUIT) {
                exit_reason = "quit-event";
                g_running = 0;
                break;
            }
            if (event.type == SDL3_EVENT_KEY_DOWN || event.type == SDL3_EVENT_KEY_UP) {
                SDL_Event translated;
                if (!sdl3_to_sdl2_event(&event, &translated)) continue;
                const SDL3_KeyboardEventLayout *key = (const SDL3_KeyboardEventLayout *)(const void *)event.bytes;
                uint32_t scancode = (uint32_t)key->scancode;
                uint16_t modifiers = key->modifiers;
                if (event.type == SDL3_EVENT_KEY_DOWN &&
                    ((scancode == SDL_SCANCODE_Q && (modifiers & 0x00c0)) || scancode == SDL_SCANCODE_F10)) {
                    const char *release = scancode == SDL_SCANCODE_F10 ? "F10" : "Ctrl-Q";
                    release_held_keys(ring);
                    if (!SetWindowRelativeMouseMode(window, false)) {
                        tracef("SDL3 release relative-mode error: %s", GetError());
                    }
                    relative_active = false;
                    focused = false;
                    grab_active = false;
                    status &= ~(STATUS_GRAB_ACTIVE | STATUS_FOCUSED | STATUS_RELATIVE);
                    set_status(ring, status);
                    if (!HideWindow(window)) {
                        tracef("SDL3_HideWindow error: %s", GetError());
                        set_capture_error(ring, GetError());
                    }
                    tracef("SDL3 capture released by=%s window=hidden", release);
                    continue;
                }
                if (event.type == SDL3_EVENT_KEY_DOWN && scancode < sizeof(held_scancodes)) {
                    held_scancodes[scancode] = 1;
                    held_key_symbols[scancode] = (uint32_t)key->keycode;
                } else if (event.type == SDL3_EVENT_KEY_UP && scancode < sizeof(held_scancodes)) {
                    held_scancodes[scancode] = 0;
                    held_key_symbols[scancode] = 0;
                }
                if (!push_event(ring, &translated)) set_capture_error(ring, "SDL3 input ring full; key event dropped");
            } else if (event.type == SDL3_EVENT_MOUSE_MOTION) {
                if (grab_active) {
                    SDL_Event translated;
                    if (sdl3_to_sdl2_event(&event, &translated)) {
                        const SDL3_MouseMotionEventLayout *motion =
                            (const SDL3_MouseMotionEventLayout *)(const void *)event.bytes;
                        float total_x = motion->xrel + motion_remainder_x;
                        float total_y = motion->yrel + motion_remainder_y;
                        int32_t relative_x = sdl3_float_to_int(total_x);
                        int32_t relative_y = sdl3_float_to_int(total_y);
                        motion_remainder_x = total_x - (float)relative_x;
                        motion_remainder_y = total_y - (float)relative_y;
                        memcpy(translated.bytes + 28, &relative_x, sizeof(relative_x));
                        memcpy(translated.bytes + 32, &relative_y, sizeof(relative_y));
                        if (!push_event(ring, &translated)) {
                            set_capture_error(ring, "SDL3 input ring full; mouse event dropped");
                        }
                    }
                }
            } else if (event.type == SDL3_EVENT_MOUSE_BUTTON_DOWN ||
                       event.type == SDL3_EVENT_MOUSE_BUTTON_UP || event.type == SDL3_EVENT_MOUSE_WHEEL) {
                SDL_Event translated;
                if (event.type == SDL3_EVENT_MOUSE_BUTTON_DOWN && !grab_active) {
                    grab_active = true;
                    status |= STATUS_GRAB_ACTIVE;
                    relative_active = focused && SetWindowRelativeMouseMode(window, true);
                    if (relative_active) status |= STATUS_RELATIVE;
                    else status &= ~STATUS_RELATIVE;
                    set_status(ring, status);
                    tracef("SDL3 grab re-engaged by click relative=%s", relative_active ? "yes" : "no");
                }
                if (grab_active && sdl3_to_sdl2_event(&event, &translated) && !push_event(ring, &translated)) {
                    set_capture_error(ring, "SDL3 input ring full; mouse event dropped");
                }
            }
        }
        if (g_signal_received) {
            exit_reason = g_signal_received == SIGINT ? "signal-SIGINT" :
                          g_signal_received == SIGTERM ? "signal-SIGTERM" : "signal";
            g_running = 0;
        }
        struct timespec now;
        clock_gettime(CLOCK_MONOTONIC, &now);
        if (elapsed_ms(bucket, now) >= 1000) {
            uint32_t key_count = atomic_load_explicit(key_counter, memory_order_relaxed);
            uint32_t mouse_count = atomic_load_explicit(mouse_counter, memory_order_relaxed);
            tracef("SDL3 ring_events_per_second keys=%u mouse=%u totals=%u,%u",
                   key_count - last_key_count, mouse_count - last_mouse_count, key_count, mouse_count);
            last_key_count = key_count;
            last_mouse_count = mouse_count;
            bucket = now;
        }

        if (atomic_exchange_explicit((_Atomic uint32_t *)(void *)(ring->reserved + 12),
                                     0, memory_order_acq_rel) == CAPTURE_REQUEST_REGRAB) {
            tracef("SDL3 regrab request received");
            if (!ShowWindow(window)) tracef("SDL3_ShowWindow error: %s", GetError());
            fullscreen_entered = false;
            if (!SetWindowFullscreen(window, true)) tracef("SDL3 regrab fullscreen error: %s", GetError());
            if (!SyncWindow(window)) tracef("SDL3 regrab sync error: %s", GetError());
            clock_gettime(CLOCK_MONOTONIC, &fullscreen_started);
            while (!fullscreen_entered) {
                clock_gettime(CLOCK_MONOTONIC, &now);
                if (elapsed_ms(fullscreen_started, now) >= 1000) break;
                SDL3_Event pending;
                while (PollEvent(&pending)) {
                    if (sdl3_is_window_event(pending.type)) {
                        trace_sdl3_window_event(&pending);
                        if (pending.type == SDL3_EVENT_WINDOW_ENTER_FULLSCREEN) fullscreen_entered = true;
                        if (pending.type == SDL3_EVENT_WINDOW_RESIZED ||
                            pending.type == SDL3_EVENT_WINDOW_PIXEL_SIZE_CHANGED ||
                            pending.type == SDL3_EVENT_WINDOW_EXPOSED) {
                            sdl3_present_surface(window, GetWindowSurface, MapSurfaceRGBA, FillSurfaceRect,
                                                 UpdateWindowSurface, GetPixelFormatName, GetError, ring,
                                                 alpha, sdl3_window_event_name(pending.type));
                        }
                    }
                }
                Delay(5);
            }
            if (!fullscreen_entered) {
                SDL3_Rect bounds = {0, 0, 0, 0};
                uint32_t display = GetDisplayForWindow(window);
                if (GetDisplayBounds(display, &bounds) && bounds.w > 0 && bounds.h > 0) {
                    bool positioned = SetWindowPosition(window, bounds.x, bounds.y);
                    bool sized = SetWindowSize(window, bounds.w, bounds.h);
                    bool synced = SyncWindow(window);
                    tracef("SDL3 regrab fallback=display-bounds display=%u rect=%d,%d %dx%d position=%s size=%s sync=%s",
                           display, bounds.x, bounds.y, bounds.w, bounds.h,
                           positioned ? "ok" : "error", sized ? "ok" : "error", synced ? "ok" : "error");
                } else {
                    tracef("SDL3 regrab display-bounds error: %s", GetError());
                }
            }
            if (!RaiseWindow(window)) tracef("SDL3 regrab raise error: %s", GetError());
            sdl3_present_surface(window, GetWindowSurface, MapSurfaceRGBA, FillSurfaceRect,
                                 UpdateWindowSurface, GetPixelFormatName, GetError, ring,
                                 alpha, "regrab");
            focused = (GetWindowFlags(window) & SDL3_WINDOW_INPUT_FOCUS) != 0;
            grab_active = true;
            relative_active = SetWindowRelativeMouseMode(window, true);
            if (!relative_active) {
                tracef("SDL3 regrab relative-mode error: %s", GetError());
                set_capture_error(ring, GetError());
            }
            status |= STATUS_RUNNING | STATUS_GRAB_ACTIVE;
            if (focused) status |= STATUS_FOCUSED;
            else status &= ~STATUS_FOCUSED;
            if (relative_active) status |= STATUS_RELATIVE;
            else status &= ~STATUS_RELATIVE;
            set_status(ring, status);
            tracef("SDL3 regrab complete fullscreen=%s focus=%s relative=%s",
                   fullscreen_entered ? "event" : "display-bounds",
                   focused ? "yes" : "no", relative_active ? "yes" : "no");
        }
        Delay(10);
    }
    if (g_signal_received && strcmp(exit_reason, "unknown") == 0) {
        exit_reason = g_signal_received == SIGINT ? "signal-SIGINT" :
                      g_signal_received == SIGTERM ? "signal-SIGTERM" : "signal";
    }
    clock_gettime(CLOCK_MONOTONIC, &now);
    uint32_t final_key_count = atomic_load_explicit(key_counter, memory_order_relaxed);
    uint32_t final_mouse_count = atomic_load_explicit(mouse_counter, memory_order_relaxed);
    tracef("SDL3 ring_events_per_second keys=%u mouse=%u interval_ms=%d final=1 totals=%u,%u",
           final_key_count - last_key_count, final_mouse_count - last_mouse_count,
           elapsed_ms(bucket, now), final_key_count, final_mouse_count);
    tracef("SDL3 exit reason=%s", exit_reason);
    release_held_keys(ring);
    SetWindowRelativeMouseMode(window, false);
    set_status(ring, 0);
    DestroyWindow(window);
    Quit();
    dlclose(sdl);
    return 0;
}

int main(int argc, char **argv) {
    if (argc < 2) {
        fprintf(stderr, "Usage: %s <input_shm_path> [--test]\n", argv[0]);
        return 1;
    }

    int test_mode = (argc >= 3 && strcmp(argv[2], "--test") == 0);
    const char *shm_path = argv[1];
    const char *trace_path = getenv("LOOM_DOOM_CAPTURE_TRACE");
    if (trace_path && *trace_path) {
        g_trace = fopen(trace_path, "w");
        if (!g_trace) fprintf(stderr, "Failed to open capture trace %s: %s\n", trace_path, strerror(errno));
    }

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

    const char *sdl3_env = getenv("LOOM_DOOM_CAPTURE_SDL3");
    if (sdl3_env && strcmp(sdl3_env, "1") == 0) {
        int result = run_sdl3_capture(ring);
        munmap(ring, INPUT_BYTES);
        if (g_trace) fclose(g_trace);
        return result;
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
    sdl_get_current_video_driver_fn get_current_video_driver_fn =
        (sdl_get_current_video_driver_fn)dlsym(sdl, "SDL_GetCurrentVideoDriver");
    sdl_get_window_surface_fn get_window_surface_fn =
        (sdl_get_window_surface_fn)dlsym(sdl, "SDL_GetWindowSurface");
    sdl_get_pixel_format_name_fn get_format_name_fn =
        (sdl_get_pixel_format_name_fn)dlsym(sdl, "SDL_GetPixelFormatName");
    sdl_pixel_format_enum_to_masks_fn format_masks_fn =
        (sdl_pixel_format_enum_to_masks_fn)dlsym(sdl, "SDL_PixelFormatEnumToMasks");
    sdl_map_rgba_fn map_rgba_fn = (sdl_map_rgba_fn)dlsym(sdl, "SDL_MapRGBA");
    sdl_fill_rect_fn fill_rect_fn = (sdl_fill_rect_fn)dlsym(sdl, "SDL_FillRect");
    sdl_update_window_surface_fn update_window_surface_fn =
        (sdl_update_window_surface_fn)dlsym(sdl, "SDL_UpdateWindowSurface");
    sdl_set_window_opacity_fn set_window_opacity_fn =
        (sdl_set_window_opacity_fn)dlsym(sdl, "SDL_SetWindowOpacity");
    sdl_get_global_mouse_state_fn get_global_mouse_state_fn =
        (sdl_get_global_mouse_state_fn)dlsym(sdl, "SDL_GetGlobalMouseState");
    sdl_get_point_display_index_fn get_point_display_index_fn =
        (sdl_get_point_display_index_fn)dlsym(sdl, "SDL_GetPointDisplayIndex");
    sdl_set_window_fullscreen_fn set_window_fullscreen_fn =
        (sdl_set_window_fullscreen_fn)dlsym(sdl, "SDL_SetWindowFullscreen");
    sdl_set_window_size_fn set_window_size_fn = (sdl_set_window_size_fn)dlsym(sdl, "SDL_SetWindowSize");

    if (!init_fn || !quit_fn || !create_window_fn || !destroy_window_fn ||
        !show_cursor_fn || !set_relative_mouse_mode_fn || !poll_event_fn) {
        set_capture_error(ring, "missing required SDL2 symbols");
        tracef("SDL symbol error: missing required SDL2 symbols");
        fprintf(stderr, "Missing required SDL2 symbols\n");
        dlclose(sdl);
        munmap(ring, INPUT_BYTES);
        return 1;
    }

    if (init_fn(SDL_INIT_VIDEO | SDL_INIT_EVENTS) < 0) {
        const char *message = get_error_fn ? get_error_fn() : "SDL_Init failed";
        tracef("SDL_Init error: %s", message);
        set_capture_error(ring, message);
        fprintf(stderr, "SDL_Init failed\n");
        dlclose(sdl);
        munmap(ring, INPUT_BYTES);
        return 1;
    }

    const char *video_driver = get_current_video_driver_fn ? get_current_video_driver_fn() : NULL;
    tracef("video_driver=%s", video_driver ? video_driver : "(unavailable)");

    const char *shrink_env = getenv("LOOM_DOOM_CAPTURE_SHRINK");
    int shrink_enabled = shrink_env && strcmp(shrink_env, "1") == 0;
    int display_index = 0;
    int window_x = SDL_WINDOWPOS_UNDEFINED;
    int window_y = SDL_WINDOWPOS_UNDEFINED;
    uint32_t window_flags = SDL_WINDOW_SHOWN | SDL_WINDOW_BORDERLESS | SDL_WINDOW_ALWAYS_ON_TOP;
    if (shrink_enabled) {
        SDL_Point pointer = {0, 0};
        uint32_t pointer_buttons = 0;
        int wayland_global_pointer_unavailable = video_driver && strcmp(video_driver, "wayland") == 0;
        int pointer_known = get_global_mouse_state_fn && get_point_display_index_fn &&
                            !wayland_global_pointer_unavailable;
        if (pointer_known) {
            pointer_buttons = get_global_mouse_state_fn(&pointer.x, &pointer.y);
            display_index = get_point_display_index_fn(&pointer);
        }
        if (display_index < 0) {
            const char *error = get_error_fn ? get_error_fn() : "SDL_GetPointDisplayIndex failed";
            tracef("phase=display-selection fallback=primary pointer=%d,%d error=%s",
                   pointer.x, pointer.y, error);
            display_index = 0;
        } else if (!pointer_known) {
            const char *reason = wayland_global_pointer_unavailable
                                     ? "SDL Wayland backend has no global pointer coordinates"
                                     : "global pointer API unavailable";
            tracef("phase=display-selection fallback=primary reason=%s", reason);
        } else {
            tracef("phase=display-selection method=SDL_GetGlobalMouseState point=%d,%d buttons=0x%x display=%d",
                   pointer.x, pointer.y, pointer_buttons, display_index);
        }
        window_x = SDL_WINDOWPOS_UNDEFINED | (display_index & 0xffff);
        window_y = window_x;
        window_flags |= SDL_WINDOW_FULLSCREEN_DESKTOP;
        tracef("phase=fullscreen requested display=%d", display_index);
    }

    SDL_Window *win = create_window_fn(
        "loom-doom capture surface",
        window_x, window_y,
        32, 32,
        window_flags
    );

    if (!win) {
        const char *message = get_error_fn ? get_error_fn() : "Failed to create grab window";
        tracef("window create error: %s", message);
        set_capture_error(ring, message);
        fprintf(stderr, "Failed to create grab window\n");
        quit_fn();
        dlclose(sdl);
        munmap(ring, INPUT_BYTES);
        return 1;
    }

    uint32_t created_flags = get_window_flags_fn ? get_window_flags_fn(win) : 0;
    tracef("window after create flags=0x%08x", created_flags);
    if (shrink_enabled) tracef("phase=fullscreen window_flags=0x%08x", created_flags);
    present_capture_surface(win, get_window_surface_fn, get_format_name_fn, format_masks_fn,
                            map_rgba_fn, fill_rect_fn, update_window_surface_fn,
                            set_window_opacity_fn, get_error_fn, ring);

    if (raise_window_fn) {
        raise_window_fn(win);
    }
    uint32_t raised_flags = get_window_flags_fn ? get_window_flags_fn(win) : 0;
    tracef("window after raise flags=0x%08x", raised_flags);
    if (set_window_input_focus_fn && set_window_input_focus_fn(win) < 0) {
        const char *error = get_error_fn ? get_error_fn() : "SDL_SetWindowInputFocus failed";
        set_capture_error(ring, error);
        tracef("focus request error: %s", error);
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

    uint32_t initial_window_flags = get_window_flags_fn ? get_window_flags_fn(win) : 0;
    int window_focus_seen = (initial_window_flags & SDL_WINDOW_INPUT_FOCUS) != 0;
    int window_mouse_enter_seen = (initial_window_flags & SDL_WINDOW_MOUSE_FOCUS) != 0;
    int shrink_pending = shrink_enabled && !test_mode;
    int shrink_done = 0;
    uint32_t shrink_motion_count = 0;
    struct timespec shrink_wait_started = {0, 0};
    struct timespec shrink_motion_bucket = {0, 0};
    if (shrink_pending) {
        clock_gettime(CLOCK_MONOTONIC, &shrink_wait_started);
        tracef("phase=fullscreen focus_wait_started window_flags=0x%08x", initial_window_flags);
    }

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
        if (shrink_pending) {
            struct timespec now;
            clock_gettime(CLOCK_MONOTONIC, &now);
            uint32_t flags = get_window_flags_fn ? get_window_flags_fn(win) : 0;
            int flags_ready = (flags & SDL_WINDOW_INPUT_FOCUS) && (flags & SDL_WINDOW_MOUSE_FOCUS);
            int events_ready = window_focus_seen && window_mouse_enter_seen;
            int wait_elapsed = elapsed_ms(shrink_wait_started, now);
            if (flags_ready || events_ready || wait_elapsed >= 2000) {
                if (flags_ready || events_ready) {
                    if (grab_active) {
                        show_cursor_fn(SDL_DISABLE);
                        relative_active = set_relative_mouse_mode_fn(1) == 0;
                        if (relative_active) {
                            status |= STATUS_RELATIVE;
                            tracef("phase=lock-ready relative_mouse_mode=active");
                        } else {
                            status &= ~STATUS_RELATIVE;
                            const char *error = get_error_fn ? get_error_fn() : "SDL_SetRelativeMouseMode failed";
                            tracef("phase=lock-ready relative_mouse_mode=error error=%s", error);
                        }
                        set_status(ring, status);
                    }
                    tracef("phase=lock-ready elapsed_ms=%d window_flags=0x%08x source=%s",
                           wait_elapsed, flags, flags_ready ? "flags" : "events");
                } else {
                    tracef("phase=timeout elapsed_ms=%d window_flags=0x%08x", wait_elapsed, flags);
                }

                tracef("phase=shrink start window_flags=0x%08x", flags);
                if (set_window_fullscreen_fn) {
                    if (set_window_fullscreen_fn(win, 0) < 0) {
                        const char *error = get_error_fn ? get_error_fn() : "SDL_SetWindowFullscreen failed";
                        tracef("phase=shrink leave-fullscreen error=%s", error);
                    } else {
                        tracef("phase=shrink leave-fullscreen ok");
                    }
                } else {
                    tracef("phase=shrink leave-fullscreen error=SDL_SetWindowFullscreen unavailable");
                }
                flags = get_window_flags_fn ? get_window_flags_fn(win) : 0;
                tracef("phase=shrink after-fullscreen window_flags=0x%08x", flags);

                if (set_window_size_fn) {
                    set_window_size_fn(win, 1, 1);
                } else {
                    tracef("phase=shrink resize error=SDL_SetWindowSize unavailable");
                }
                present_capture_surface(win, get_window_surface_fn, get_format_name_fn, format_masks_fn,
                                        map_rgba_fn, fill_rect_fn, update_window_surface_fn,
                                        set_window_opacity_fn, get_error_fn, ring);
                flags = get_window_flags_fn ? get_window_flags_fn(win) : 0;
                tracef("phase=shrink complete window_flags=0x%08x size=1x1", flags);
                shrink_pending = 0;
                shrink_done = 1;
                clock_gettime(CLOCK_MONOTONIC, &shrink_motion_bucket);
            }
        }
        if (shrink_done) trace_mouse_motion_rate(&shrink_motion_bucket, &shrink_motion_count);

        SDL_Event ev;
        int got_event = 0;
        while (poll_event_fn(&ev)) {
            got_event = 1;
            trace_event(&ev);
            if (shrink_done && ev.type == SDL_MOUSEMOTION) shrink_motion_count++;
            if (shrink_done) trace_mouse_motion_rate(&shrink_motion_bucket, &shrink_motion_count);
            if (ev.type == SDL_QUIT) {
                g_running = 0;
                break;
            }

            if (ev.type == SDL_WINDOWEVENT) {
                uint8_t event_id = ev.bytes[SDL_WINDOW_EVENT_ID_OFFSET];
                if (event_id == SDL_WINDOWEVENT_FOCUS_GAINED) window_focus_seen = 1;
                if (event_id == SDL_WINDOWEVENT_FOCUS_LOST) window_focus_seen = 0;
                if (event_id == SDL_WINDOWEVENT_ENTER) window_mouse_enter_seen = 1;
                if (event_id == SDL_WINDOWEVENT_LEAVE) window_mouse_enter_seen = 0;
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
                memcpy(&scancode, ev.bytes + SDL_KEY_SCANCODE_OFFSET, sizeof(scancode));
                uint16_t mods = 0;
                memcpy(&mods, ev.bytes + SDL_KEY_MODIFIERS_OFFSET, sizeof(mods));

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

    if (shrink_done) {
        struct timespec now;
        if (clock_gettime(CLOCK_MONOTONIC, &now) == 0) {
            tracef("phase=shrink mouse_motion_count_per_second=%u interval_ms=%d final=1",
                   shrink_motion_count, elapsed_ms(shrink_motion_bucket, now));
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
    if (g_trace) fclose(g_trace);

    return 0;
}
