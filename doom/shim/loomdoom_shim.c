#define _GNU_SOURCE
#include <dlfcn.h>
#include <elf.h>
#include <errno.h>
#include <fcntl.h>
#include <link.h>
#include <pthread.h>
#include <signal.h>
#include <stdatomic.h>
#include <stddef.h>
#include <stdint.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <sys/mman.h>
#include <sys/stat.h>
#include <time.h>
#include <unistd.h>

/* SDL2 ABI declarations, kept local so SDL2 development headers are optional. */
typedef struct SDL_Window SDL_Window;
typedef struct SDL_Renderer SDL_Renderer;
typedef struct SDL_Texture SDL_Texture;
typedef struct SDL_PixelFormat {
    uint32_t format;
} SDL_PixelFormat;
typedef struct SDL_Surface {
    uint32_t flags;
    SDL_PixelFormat *format;
    int w, h, pitch;
    void *pixels;
} SDL_Surface;
typedef struct SDL_Rect { int x, y, w, h; } SDL_Rect;
typedef int SDL_bool;
typedef uint32_t SDL_PixelFormatEnum;

/* SDL2 ABI: the event union is 56 bytes on supported Linux platforms. */
typedef union SDL_Event {
    uint32_t type;
    uint64_t alignment;
    unsigned char bytes[56];
} SDL_Event;

#define INPUT_CAPACITY 256u
#define INPUT_UI_EVENT_CAPACITY 56u
#define INPUT_BYTES (64u + INPUT_CAPACITY * 56u + 64u)
typedef struct {
    _Atomic uint32_t head, tail;
    unsigned char reserved[56];
    SDL_Event events[INPUT_CAPACITY];
    _Atomic uint32_t ui_head, ui_tail;
    unsigned char ui_events[INPUT_UI_EVENT_CAPACITY];
} input_ring;
_Static_assert(sizeof(input_ring) == INPUT_BYTES, "input ring ABI");
_Static_assert(offsetof(input_ring, ui_head) == 64u + INPUT_CAPACITY * 56u, "UI action head SHM offset");

static input_ring *input_map;
static int input_initialized;
static pthread_mutex_t input_lock = PTHREAD_MUTEX_INITIALIZER;
static SDL_Event pending_input[INPUT_CAPACITY];
static unsigned pending_count;
static int32_t input_dx, input_dy;
static uint32_t input_buttons;

/* Chocolate Doom derives its simulation tic from SDL_GetTicks at 35 Hz.
   Scale that clock when loom-doom requests a higher engine/render rate. */
static pthread_once_t doom_clock_once = PTHREAD_ONCE_INIT;
static struct timespec doom_clock_origin;
static unsigned doom_clock_fps = 35;

static void initialize_doom_clock(void) {
    clock_gettime(CLOCK_MONOTONIC, &doom_clock_origin);
    const char *value = getenv("LOOM_DOOM_FPS");
    if (value && *value) {
        char *end = NULL;
        unsigned long parsed = strtoul(value, &end, 10);
        if (end != value && *end == '\0' && parsed >= 1 && parsed <= 240)
            doom_clock_fps = (unsigned)parsed;
    }
}

uint32_t SDL_GetTicks(void) {
    pthread_once(&doom_clock_once, initialize_doom_clock);
    struct timespec now;
    if (clock_gettime(CLOCK_MONOTONIC, &now) != 0) return 0;
    uint64_t elapsed_ns = (uint64_t)(now.tv_sec - doom_clock_origin.tv_sec) * 1000000000u;
    if (now.tv_nsec >= doom_clock_origin.tv_nsec)
        elapsed_ns += (uint64_t)(now.tv_nsec - doom_clock_origin.tv_nsec);
    else
        elapsed_ns -= (uint64_t)(doom_clock_origin.tv_nsec - now.tv_nsec);
    return (uint32_t)(elapsed_ns * doom_clock_fps / 35000000u);
}

static int terminal_input_active(void);

static void input_window_event(SDL_Event *event) {
    if (!event || event->type != 0x200 || !terminal_input_active()) return;
    /* Doom also updates its focus directly from window events. */
    if (event->bytes[12] == 13) event->bytes[12] = 12; /* lost -> gained */
    if (event->bytes[12] == 7) event->bytes[12] = 9;   /* minimized -> restored */
}

static uint32_t event_word(const SDL_Event *event, unsigned offset) {
    uint32_t value;
    memcpy(&value, event->bytes + offset, sizeof(value));
    return value;
}

/* Chocolate Doom binds one key per action, so WASD is translated to the default
   keys (up, down, comma, period) and the arrows keep working. This also applies
   to typed text (save names, cheats); LOOM_DOOM_WASD=0 turns it off. */
static int wasd_enabled(void) {
    const char *enabled = getenv("LOOM_DOOM_WASD");
    return !enabled || strcmp(enabled, "0");
}

/* Only the scancode changes: Doom moves by scancode, while cheats and menu
   hotkeys read the symbol (with vanilla_keyboard_mapping 0). */
static void remap_wasd(SDL_Event *event) {
    if (event->type != 0x300 && event->type != 0x301) return;
    if (!wasd_enabled()) return;
    int32_t scancode;
    switch (event_word(event, 16)) {
    case 26: scancode = 82; break; /* W: up */
    case 22: scancode = 81; break; /* S: down */
    case 4: scancode = 54; break; /* A: strafe left */
    case 7: scancode = 55; break; /* D: strafe right */
    default: return;
    }
    memcpy(event->bytes + 16, &scancode, sizeof(scancode));
}

/* With vanilla_keyboard_mapping 0, Doom takes typed characters (save names)
   from the SDL_TEXTINPUT event following a key press; producers send none. */
static void queue_text(const SDL_Event *key) {
    uint32_t symbol = event_word(key, 20);
    if (key->type != 0x300 || symbol < 32 || symbol > 126 || !wasd_enabled()) return;
    SDL_Event *text = &pending_input[pending_count++];
    memset(text, 0, sizeof(*text));
    text->type = 0x303;
    text->bytes[12] = (unsigned char)symbol;
}

/* The producer supplies a private POSIX SHM path; no native-only session
   opens a stale queue left by a previous terminal game. */
static char cached_input_shm[4096];
static char cached_input_mode[64];
static char cached_frame_shm[4096];
static int cached_frame_shm_invalid;
static int env_scrubbed;

static void cache_and_scrub_env(int *out_parent_fd);

static void load_input(void) {
    if (!input_initialized) {
        input_initialized = 1;
        const char *path = cached_input_shm[0] ? cached_input_shm : getenv("LOOM_DOOM_INPUT_SHM");
        if (path && *path) {
            int fd = open(path, O_RDWR | O_CLOEXEC);
            if (fd >= 0 && fd < 3) {
                int safe = fcntl(fd, F_DUPFD_CLOEXEC, 3);
                close(fd);
                fd = safe;
            }
            struct stat st;
            if (fd >= 0 && fstat(fd, &st) == 0 && st.st_size == INPUT_BYTES) {
                void *map = mmap(NULL, INPUT_BYTES, PROT_READ | PROT_WRITE, MAP_SHARED, fd, 0);
                if (map != MAP_FAILED) input_map = map;
            }
            if (fd >= 0) close(fd);
        }
    }
    if (!input_map) return;
    uint32_t tail = atomic_load_explicit(&input_map->tail, memory_order_relaxed);
    uint32_t head = atomic_load_explicit(&input_map->head, memory_order_acquire);
    if (head - tail > INPUT_CAPACITY) return;
    while (tail != head && pending_count + 2 <= INPUT_CAPACITY) {
        SDL_Event *next = &pending_input[pending_count++];
        *next = input_map->events[tail % INPUT_CAPACITY];
        remap_wasd(next);
        queue_text(next);
        ++tail;
    }
    atomic_store_explicit(&input_map->tail, tail, memory_order_release);
}

static void consume_input(unsigned index) {
    SDL_Event *event = &pending_input[index];
    if (event->type == 0x400) {
        /* Unsigned addition gives defined wraparound even for extreme reports. */
        input_dx = (int32_t)((uint32_t)input_dx + event_word(event, 28));
        input_dy = (int32_t)((uint32_t)input_dy + event_word(event, 32));
    } else if ((event->type == 0x401 || event->type == 0x402) &&
               (event->bytes[16] == 1 || event->bytes[16] == 3)) {
        uint32_t mask = 1u << (event->bytes[16] - 1u);
        if (event->type == 0x401) input_buttons |= mask;
        else input_buttons &= ~mask;
    }
    --pending_count;
    memmove(pending_input + index, pending_input + index + 1,
            (pending_count - index) * sizeof(SDL_Event));
}

int SDL_PollEvent(SDL_Event *event) {
    static int (*real_fn)(SDL_Event *);
    if (!real_fn) real_fn = (int (*)(SDL_Event *))dlsym(RTLD_NEXT, "SDL_PollEvent");
    pthread_mutex_lock(&input_lock);
    load_input();
    if (pending_count) {
        if (event) { *event = pending_input[0]; consume_input(0); }
        pthread_mutex_unlock(&input_lock);
        return 1;
    }
    pthread_mutex_unlock(&input_lock);
    int result = real_fn ? real_fn(event) : 0;
    if (result > 0) input_window_event(event);
    return result;
}

int SDL_PeepEvents(SDL_Event *events, int numevents, int action, uint32_t minType, uint32_t maxType) {
    static int (*real_fn)(SDL_Event *, int, int, uint32_t, uint32_t);
    if (!real_fn) real_fn = (int (*)(SDL_Event *, int, int, uint32_t, uint32_t))dlsym(RTLD_NEXT, "SDL_PeepEvents");
    if (action == 0 || numevents < 0 || minType > maxType)
        return real_fn ? real_fn(events, numevents, action, minType, maxType) : -1;
    if (action != 1 && action != 2) return -1;
    pthread_mutex_lock(&input_lock);
    load_input();
    int count = 0;
    for (unsigned i = 0; i < pending_count && (!events || count < numevents);) {
        uint32_t type = pending_input[i].type;
        if (type >= minType && type <= maxType) {
            if (events) events[count] = pending_input[i];
            ++count;
            if (events && action == 2) { consume_input(i); continue; }
        }
        ++i;
    }
    pthread_mutex_unlock(&input_lock);
    if (events && count == numevents) return count;
    int native = real_fn ? real_fn(events ? events + count : NULL,
                                   events ? numevents - count : numevents,
                                   action, minType, maxType) : 0;
    if (events && native > 0)
        for (int i = 0; i < native; ++i) input_window_event(events + count + i);
    return native < 0 ? (count ? count : native) : count + native;
}

uint32_t SDL_GetRelativeMouseState(int *x, int *y) {
    static uint32_t (*real_fn)(int *, int *);
    if (!real_fn) real_fn = (uint32_t (*)(int *, int *))dlsym(RTLD_NEXT, "SDL_GetRelativeMouseState");
    int native_x = 0, native_y = 0;
    uint32_t buttons = real_fn ? real_fn(&native_x, &native_y) : 0;
    pthread_mutex_lock(&input_lock);
    if (x) *x = (int32_t)((uint32_t)native_x + (uint32_t)input_dx);
    if (y) *y = (int32_t)((uint32_t)native_y + (uint32_t)input_dy);
    buttons |= input_buttons;
    input_dx = input_dy = 0;
    pthread_mutex_unlock(&input_lock);
    return buttons;
}

static int terminal_input_active(void) {
    if (env_scrubbed) return cached_input_shm[0] != '\0';
    const char *path = getenv("LOOM_DOOM_INPUT_SHM");
    return path && *path;
}

/* Doom gates mouse processing on SDL window focus. Dummy windows have no
   desktop focus; hybrid mouse input must also work while the terminal is active. */
uint32_t SDL_GetWindowFlags(SDL_Window *window) {
    static uint32_t (*real_fn)(SDL_Window *);
    if (!real_fn) real_fn = (uint32_t (*)(SDL_Window *))dlsym(RTLD_NEXT, "SDL_GetWindowFlags");
    uint32_t flags = real_fn ? real_fn(window) : 0;
    if (terminal_input_active()) flags = (flags | 0x200u) & ~0x40u;
    return flags;
}

/* Keep the pointer available to the terminal in hybrid mode. */
int SDL_SetRelativeMouseMode(SDL_bool enabled) {
    static int (*real_fn)(SDL_bool);
    if (!real_fn) real_fn = (int (*)(SDL_bool))dlsym(RTLD_NEXT, "SDL_SetRelativeMouseMode");
    const char *mode = env_scrubbed ? cached_input_mode : getenv("LOOM_DOOM_INPUT_MODE");
    if (mode && strcmp(mode, "hybrid") == 0) enabled = 0;
    return real_fn ? real_fn(enabled) : 0;
}

void SDL_SetWindowGrab(SDL_Window *window, SDL_bool grabbed) {
    static void (*real_fn)(SDL_Window *, SDL_bool);
    if (!real_fn) real_fn = (void (*)(SDL_Window *, SDL_bool))dlsym(RTLD_NEXT, "SDL_SetWindowGrab");
    const char *mode = env_scrubbed ? cached_input_mode : getenv("LOOM_DOOM_INPUT_MODE");
    if (mode && strcmp(mode, "hybrid") == 0) grabbed = 0;
    if (real_fn) real_fn(window, grabbed);
}

enum {
    SDL_PIXELFORMAT_ARGB8888 = 0x16362004u,
    SDL_PIXELFORMAT_RGBA8888 = 0x16462004u,
    SDL_PIXELFORMAT_ABGR8888 = 0x16762004u,
    SDL_PIXELFORMAT_BGRA8888 = 0x16862004u,
    SDL_PIXELFORMAT_RGB24 = 0x17101803u,
    SDL_PIXELFORMAT_BGR24 = 0x17401803u,
    SDL_PIXELFORMAT_RGBA32 = 0x16762004u,
    SDL_PIXELFORMAT_BGRA32 = 0x16862004u,
    SDL_PIXELFORMAT_ARGB32 = 0x16362004u,
    SDL_PIXELFORMAT_ABGR32 = 0x16462004u
};

#define SHM_NAME "/loom_doom_shm"
#define TARGET_W 320u
#define TARGET_H 200u
#define HEADER_BYTES 64u
#define PIXEL_BYTES (TARGET_W * TARGET_H * 4u)
/* Game values follow the pixels, written under the same frame sequence. */
typedef struct {
    uint32_t flags;
    int32_t health, armor, weapon;
    int32_t ammo[4], maxammo[4];
    uint32_t weapons, keys;
    uint32_t reserved[2];
} game_stats;
_Static_assert(sizeof(game_stats) == 64, "game stats ABI");
#define STATS_KNOWN 1u
#define STATS_PLAYING 2u
#define STATS_MENU 4u
#define STATS_BAR 8u
#define SHM_BYTES (HEADER_BYTES + PIXEL_BYTES + sizeof(game_stats))
#define FORMAT_RGB 1u
#define FORMAT_RGBA 2u

typedef struct {
    _Atomic uint64_t seq;
    uint32_t width;
    uint32_t height;
    uint32_t pitch;
    uint32_t format;
    uint64_t timestamp_ns;
    uint32_t src_width, src_height;
    uint32_t win_width, win_height;
    uint32_t capture_source; /* 0=texture, 1=window backpath, 2=surface, 3=dummy */
    uint8_t reserved[12];
} frame_header;

_Static_assert(sizeof(frame_header) == HEADER_BYTES, "shared memory header must be 64 bytes");

static pthread_mutex_t capture_lock = PTHREAD_MUTEX_INITIALIZER;
static int shm_fd = -1;
static uint8_t *shm_map;
static frame_header *header;
static uint8_t *pixels;
static uint64_t frame_seq;
static unsigned char *rgba_scratch;
static unsigned char publish_pixels[PIXEL_BYTES];
static size_t scratch_size;
static int initialized;
static SDL_Window *capture_window;
static int win_width, win_height;
static int native_pending;
static int dummy_native_captured;

static int dummy_video_driver(void) {
    static const char *(*get_driver)(void);
    if (!get_driver) get_driver = (const char *(*)(void))dlsym(RTLD_NEXT, "SDL_GetCurrentVideoDriver");
    const char *driver = get_driver ? get_driver() : NULL;
    if (!driver) driver = getenv("SDL_VIDEODRIVER");
    return driver && strcmp(driver, "dummy") == 0;
}

static void cleanup(void) {
    pthread_mutex_lock(&input_lock);
    if (input_map) munmap(input_map, INPUT_BYTES);
    input_map = NULL;
    pthread_mutex_unlock(&input_lock);
    pthread_mutex_lock(&capture_lock);
    if (shm_map && shm_map != MAP_FAILED) munmap(shm_map, SHM_BYTES);
    if (shm_fd >= 0) close(shm_fd);
    shm_map = NULL;
    shm_fd = -1;
    header = NULL;
    pixels = NULL;
    pthread_mutex_unlock(&capture_lock);
}

static int parent_watcher_started;
static int parent_watcher_fd = -1;

static int open_frame_shm(void) {
    if (env_scrubbed && cached_frame_shm_invalid) {
        fprintf(stderr, "loomdoom_shim: LOOM_DOOM_FRAME_SHM path too long (>= %zu bytes)\n", sizeof(cached_frame_shm));
        return -1;
    }
    const char *path = env_scrubbed ? cached_frame_shm : getenv("LOOM_DOOM_FRAME_SHM");
    if (!path || !*path) {
        int fd = shm_open(SHM_NAME, O_CREAT | O_RDWR, 0600);
        if (fd >= 0 && fd < 3) {
            int safe = fcntl(fd, F_DUPFD_CLOEXEC, 3);
            close(fd);
            fd = safe;
        }
        return fd;
    }
    size_t len = strlen(path);
    if (len == 0 || len >= 4096 || path[0] != '/' ||
        strstr(path, "/../") != NULL ||
        (len >= 3 && strcmp(path + len - 3, "/..") == 0)) {
        fprintf(stderr, "loomdoom_shim: invalid LOOM_DOOM_FRAME_SHM path\n");
        return -1;
    }
    int fd = open(path, O_CREAT | O_RDWR | O_CLOEXEC | O_NOFOLLOW, 0600);
    if (fd < 0) {
        fprintf(stderr, "loomdoom_shim: open LOOM_DOOM_FRAME_SHM failed: %s\n", strerror(errno));
        return -1;
    }
    if (fd < 3) {
        /* A closed stdio descriptor would make the lowest free fd our
           framebuffer, so engine log output would overwrite the header. */
        int safe = fcntl(fd, F_DUPFD_CLOEXEC, 3);
        close(fd);
        fd = safe;
        if (fd < 0) return -1;
    }
    struct stat st;
    if (fstat(fd, &st) != 0 || !S_ISREG(st.st_mode)) {
        fprintf(stderr, "loomdoom_shim: LOOM_DOOM_FRAME_SHM is not a regular file\n");
        close(fd);
        return -1;
    }
    return fd;
}

static void *parent_watcher_main(void *arg) {
    (void)arg;
    unsigned char buf;
    for (;;) {
        ssize_t n = read(parent_watcher_fd, &buf, 1);
        if (n < 0 && errno == EINTR) continue;
        break;
    }
    kill(getpid(), SIGTERM);
    struct timespec ts = {0, 200000000L};
    nanosleep(&ts, NULL);
    _exit(0);
    return NULL;
}

static void strip_self_from_ld_preload(void) {
    const char *preload = getenv("LD_PRELOAD");
    if (!preload || !*preload) return;
    Dl_info info;
    const char *self_path = NULL;
    if (dladdr((const void *)strip_self_from_ld_preload, &info) != 0 && info.dli_fname && *info.dli_fname) {
        self_path = info.dli_fname;
    }
    size_t plen = strlen(preload);
    char *out = malloc(plen + 1);
    if (!out) return;
    out[0] = '\0';
    size_t out_len = 0;
    const char *p = preload;
    while (*p) {
        while (*p == ':' || *p == ' ' || *p == '\t') ++p;
        if (!*p) break;
        const char *start = p;
        while (*p && *p != ':' && *p != ' ' && *p != '\t') ++p;
        size_t len = (size_t)(p - start);
        int is_self = 0;
        if (self_path && strlen(self_path) == len && memcmp(start, self_path, len) == 0) {
            is_self = 1;
        } else {
            const char *slash = start + len;
            while (slash > start && slash[-1] != '/') --slash;
            size_t base_len = (size_t)((start + len) - slash);
            if (base_len == strlen("libloomdoom.so") && memcmp(slash, "libloomdoom.so", base_len) == 0) {
                is_self = 1;
            }
        }
        if (!is_self) {
            if (out_len > 0) out[out_len++] = ':';
            memcpy(out + out_len, start, len);
            out_len += len;
            out[out_len] = '\0';
        }
    }
    if (out_len == 0) {
        unsetenv("LD_PRELOAD");
    } else {
        setenv("LD_PRELOAD", out, 1);
    }
    free(out);
}

static void cache_and_scrub_env(int *out_parent_fd) {
    *out_parent_fd = -1;
    if (env_scrubbed) return;
    env_scrubbed = 1;
    const char *frame = getenv("LOOM_DOOM_FRAME_SHM");
    if (frame && *frame) {
        if (strlen(frame) < sizeof(cached_frame_shm)) {
            strcpy(cached_frame_shm, frame);
        } else {
            cached_frame_shm_invalid = 1;
        }
    }
    const char *input = getenv("LOOM_DOOM_INPUT_SHM");
    if (input && *input && strlen(input) < sizeof(cached_input_shm)) {
        strcpy(cached_input_shm, input);
    }
    const char *mode = getenv("LOOM_DOOM_INPUT_MODE");
    if (mode && *mode && strlen(mode) < sizeof(cached_input_mode)) {
        strcpy(cached_input_mode, mode);
    }
    const char *pfd = getenv("LOOM_DOOM_PARENT_FD");
    if (pfd && *pfd) {
        char *end = NULL;
        errno = 0;
        long raw = strtol(pfd, &end, 10);
        if (errno == 0 && end != pfd && *end == '\0' && raw >= 3 && raw <= 1048576) {
            int dupfd = fcntl((int)raw, F_DUPFD_CLOEXEC, 3);
            close((int)raw);
            if (dupfd >= 0) *out_parent_fd = dupfd;
        }
    }
    unsetenv("LOOM_DOOM_FRAME_SHM");
    unsetenv("LOOM_DOOM_PARENT_FD");
    unsetenv("LOOM_DOOM_INPUT_SHM");
    unsetenv("LOOM_DOOM_INPUT_MODE");
    strip_self_from_ld_preload();
}

static void start_parent_watcher(int dupfd) {
    if (parent_watcher_started) {
        if (dupfd >= 0) close(dupfd);
        return;
    }
    parent_watcher_started = 1;
    if (dupfd < 0) return;
    parent_watcher_fd = dupfd;
    pthread_t th;
    pthread_attr_t attr;
    if (pthread_attr_init(&attr) == 0) {
        pthread_attr_setdetachstate(&attr, PTHREAD_CREATE_DETACHED);
        if (pthread_create(&th, &attr, parent_watcher_main, NULL) != 0) {
            close(parent_watcher_fd);
            parent_watcher_fd = -1;
        }
        pthread_attr_destroy(&attr);
    } else {
        close(parent_watcher_fd);
        parent_watcher_fd = -1;
    }
}

static void find_doom_symbols(void);

static void initialize(void) {
    pthread_mutex_lock(&capture_lock);
    if (!initialized) {
        initialized = 1;
        int parent_fd = -1;
        cache_and_scrub_env(&parent_fd);
        start_parent_watcher(parent_fd);
        find_doom_symbols();
        shm_fd = open_frame_shm();
        if (shm_fd >= 0 && ftruncate(shm_fd, SHM_BYTES) == 0) {
            shm_map = mmap(NULL, SHM_BYTES, PROT_READ | PROT_WRITE, MAP_SHARED, shm_fd, 0);
            if (shm_map != MAP_FAILED) {
                header = (frame_header *)shm_map;
                pixels = shm_map + HEADER_BYTES;
                frame_seq = 0;
                atomic_store_explicit(&header->seq, 0, memory_order_release);
                header->width = TARGET_W;
                header->height = TARGET_H;
                header->pitch = TARGET_W * 4u;
                header->format = FORMAT_RGBA;
                if (frame_seq & 1u) ++frame_seq;
            } else {
                shm_map = NULL;
            }
        }
    }
    pthread_mutex_unlock(&capture_lock);
}

/* Chocolate Doom exports none of its state, so find it in the symbol table of
   an unstripped binary. Every size must match: `players` pins the 3.1.1
   player_t layout (4 players of 328 bytes). */
enum { SYM_GAMESTATE, SYM_USERGAME, SYM_DEMO, SYM_MENU, SYM_VIEWHEIGHT, SYM_AUTOMAP,
       SYM_CONSOLEPLAYER, SYM_PLAYERS, SYM_COUNT };
static const unsigned char *doom_symbols[SYM_COUNT];
static int doom_symbols_found;

static int main_base(struct dl_phdr_info *info, size_t size, void *base) {
    (void)size;
    *(uintptr_t *)base = info->dlpi_addr;
    return 1; /* The executable comes first. */
}

static void find_doom_symbols(void) {
    static const struct { const char *name; size_t size; } wanted[SYM_COUNT] = {
        {"gamestate", 4}, {"usergame", 4}, {"demoplayback", 4}, {"menuactive", 4},
        {"viewheight", 4}, {"automapactive", 4}, {"consoleplayer", 4}, {"players", 4 * 328}};
    int fd = open("/proc/self/exe", O_RDONLY | O_CLOEXEC);
    struct stat st;
    if (fd < 0) return;
    if (fstat(fd, &st) != 0 || (size_t)st.st_size < sizeof(ElfW(Ehdr))) { close(fd); return; }
    size_t length = (size_t)st.st_size;
    const unsigned char *elf = mmap(NULL, length, PROT_READ, MAP_PRIVATE, fd, 0);
    close(fd);
    if (elf == MAP_FAILED) return;
    const ElfW(Ehdr) *eh = (const ElfW(Ehdr) *)elf;
    uintptr_t base = 0;
    dl_iterate_phdr(main_base, &base);
    if (!memcmp(eh->e_ident, ELFMAG, SELFMAG) && eh->e_shoff < length &&
        eh->e_shnum <= (length - eh->e_shoff) / sizeof(ElfW(Shdr))) {
        const ElfW(Shdr) *sh = (const ElfW(Shdr) *)(elf + eh->e_shoff);
        int found = 0;
        for (unsigned i = 0; i < eh->e_shnum; ++i) {
            if (sh[i].sh_type != SHT_SYMTAB || sh[i].sh_link >= eh->e_shnum) continue;
            const ElfW(Shdr) *str = &sh[sh[i].sh_link];
            if (sh[i].sh_offset > length || sh[i].sh_size > length - sh[i].sh_offset ||
                str->sh_offset > length || str->sh_size > length - str->sh_offset) continue;
            const ElfW(Sym) *sym = (const ElfW(Sym) *)(elf + sh[i].sh_offset);
            for (size_t j = 0; j < sh[i].sh_size / sizeof(*sym); ++j) {
                for (int k = 0; k < SYM_COUNT; ++k) {
                    size_t n = strlen(wanted[k].name) + 1;
                    if (doom_symbols[k] || sym[j].st_size != wanted[k].size || sym[j].st_shndx == SHN_UNDEF ||
                        str->sh_size < n || sym[j].st_name > str->sh_size - n ||
                        memcmp(elf + str->sh_offset + sym[j].st_name, wanted[k].name, n)) continue;
                    doom_symbols[k] = (const unsigned char *)(base + sym[j].st_value);
                    ++found;
                }
            }
        }
        doom_symbols_found = found == SYM_COUNT;
    }
    munmap((void *)elf, length);
}

static int32_t doom_int(const void *address) {
    int32_t value;
    memcpy(&value, address, sizeof(value));
    return value;
}

static void read_game_stats(game_stats *stats) {
    memset(stats, 0, sizeof(*stats));
    if (!doom_symbols_found) return;
    stats->flags = STATS_KNOWN;
    if (doom_int(doom_symbols[SYM_MENU])) stats->flags |= STATS_MENU;
    int level = doom_int(doom_symbols[SYM_GAMESTATE]) == 0; /* GS_LEVEL */
    if (level && (doom_int(doom_symbols[SYM_VIEWHEIGHT]) < (int)TARGET_H || doom_int(doom_symbols[SYM_AUTOMAP])))
        stats->flags |= STATS_BAR;
    int32_t console = doom_int(doom_symbols[SYM_CONSOLEPLAYER]);
    /* Attract-mode demos are levels too. */
    if (!level || !doom_int(doom_symbols[SYM_USERGAME]) || doom_int(doom_symbols[SYM_DEMO]) ||
        console < 0 || console > 3) return;
    stats->flags |= STATS_PLAYING;
    const unsigned char *player = doom_symbols[SYM_PLAYERS] + (size_t)console * 328u;
    stats->health = doom_int(player + 44);
    stats->armor = doom_int(player + 48);
    stats->weapon = doom_int(player + 124);
    for (unsigned i = 0; i < 4; ++i) {
        stats->ammo[i] = doom_int(player + 168 + 4 * i);
        stats->maxammo[i] = doom_int(player + 184 + 4 * i);
    }
    for (unsigned i = 0; i < 6; ++i)
        if (doom_int(player + 80 + 4 * i)) stats->keys |= 1u << i;
    for (unsigned i = 0; i < 9; ++i)
        if (doom_int(player + 132 + 4 * i)) stats->weapons |= 1u << i;
}

static uint64_t now_ns(void) {
    struct timespec ts;
    if (clock_gettime(CLOCK_MONOTONIC, &ts) != 0) return 0;
    return (uint64_t)ts.tv_sec * 1000000000ull + (uint64_t)ts.tv_nsec;
}

static int pixel_layout(SDL_PixelFormatEnum format, unsigned *r, unsigned *g,
                        unsigned *b, unsigned *a, uint32_t *published_format) {
    *published_format = FORMAT_RGBA;
    switch (format) {
    case SDL_PIXELFORMAT_RGB24: *r=0; *g=1; *b=2; *a=3; *published_format=FORMAT_RGB; return 3;
    case SDL_PIXELFORMAT_BGR24: *r=2; *g=1; *b=0; *a=3; *published_format=FORMAT_RGB; return 3;
    /* SDL packed formats name bits, not bytes; SHM uses little-endian RGBA. */
    case SDL_PIXELFORMAT_RGBA8888: *r=3; *g=2; *b=1; *a=0; return 4;
    case SDL_PIXELFORMAT_BGRA8888: *r=1; *g=2; *b=3; *a=0; return 4;
    case SDL_PIXELFORMAT_ARGB8888: *r=2; *g=1; *b=0; *a=3; return 4;
    case SDL_PIXELFORMAT_ABGR8888: *r=0; *g=1; *b=2; *a=3; return 4;
    default: return 0;
    }
}

static int ensure_scratch(size_t bytes) {
    if (bytes <= scratch_size) return 1;
    unsigned char *next = realloc(rgba_scratch, bytes);
    if (!next) return 0;
    rgba_scratch = next;
    scratch_size = bytes;
    return 1;
}

/* Caller holds capture_lock across scratch allocation, sampling and publication. */
static int publish_rgba(const unsigned char *src, int width, int height, int pitch,
                        unsigned r, unsigned g, unsigned b, unsigned a, uint32_t source) {
    if (!src || width <= 0 || height <= 0 || width > 16384 || height > 16384 ||
        pitch < width * 4 || !header || !pixels) return 0;
    const size_t required = (size_t)width * (size_t)height * 4u;
    if (required > 128u * 1024u * 1024u) return 0;
    unsigned scale_x = (unsigned)width / TARGET_W;
    unsigned scale_y = (unsigned)height / TARGET_H;
    int integer_backpath = source == 1 && scale_x && scale_y &&
        (unsigned)width % TARGET_W == 0 && (unsigned)height % TARGET_H == 0;
    for (unsigned y = 0; y < TARGET_H; ++y) {
        unsigned sy = integer_backpath ? y * scale_y + scale_y / 2u :
            (unsigned)((uint64_t)y * (unsigned)height / TARGET_H);
        const unsigned char *row = src + (size_t)sy * (size_t)pitch;
        for (unsigned x = 0; x < TARGET_W; ++x) {
            unsigned sx = integer_backpath ? x * scale_x + scale_x / 2u :
                (unsigned)((uint64_t)x * (unsigned)width / TARGET_W);
            const unsigned char *p = row + (size_t)sx * 4u;
            /* Source may alias rgba_scratch; never resample into it. */
            unsigned char *q = publish_pixels + ((size_t)y * TARGET_W + x) * 4u;
            q[0] = p[r]; q[1] = p[g]; q[2] = p[b]; q[3] = p[a];
        }
    }
    uint64_t odd = (frame_seq += 2u) - 1u;
    atomic_store_explicit(&header->seq, odd, memory_order_release);
    memcpy(pixels, publish_pixels, PIXEL_BYTES);
    game_stats stats;
    read_game_stats(&stats);
    memcpy(pixels + PIXEL_BYTES, &stats, sizeof(stats));
    header->width = TARGET_W;
    header->height = TARGET_H;
    header->pitch = TARGET_W * 4u;
    header->format = FORMAT_RGBA;
    header->timestamp_ns = now_ns();
    header->src_width = integer_backpath ? TARGET_W : (unsigned)width;
    header->src_height = integer_backpath ? TARGET_H : (unsigned)height;
    header->win_width = win_width > 0 ? (unsigned)win_width : 0;
    header->win_height = win_height > 0 ? (unsigned)win_height : 0;
    header->capture_source = source == 1 && dummy_video_driver() ? 3 : source;
    atomic_store_explicit(&header->seq, odd + 1u, memory_order_release);
    return 1;
}

static int capture_buffer(const void *data, int w, int h, int pitch,
                          uint32_t format, uint32_t source) {
    unsigned r, g, b, a;
    uint32_t out_format;
    int bpp = pixel_layout(format, &r, &g, &b, &a, &out_format);
    (void)out_format;
    if (!data || !bpp || w <= 0 || h <= 0 || w > 16384 || h > 16384 || pitch < w * bpp) return 0;
    if (bpp == 4) return publish_rgba(data, w, h, pitch, r, g, b, a, source);
    size_t bytes = (size_t)w * (size_t)h * 4u;
    if (bytes > 128u * 1024u * 1024u || !ensure_scratch(bytes)) return 0;
    for (int y = 0; y < h; ++y) {
        const unsigned char *row = (const unsigned char *)data + (size_t)y * (size_t)pitch;
        for (int x = 0; x < w; ++x) {
            const unsigned char *p = row + (size_t)x * 3u;
            unsigned char *q = rgba_scratch + ((size_t)y * (size_t)w + (size_t)x) * 4u;
            q[0]=p[r]; q[1]=p[g]; q[2]=p[b]; q[3]=255;
        }
    }
    return publish_rgba(rgba_scratch, w, h, w * 4, 0, 1, 2, 3, source);
}

typedef void (*render_present_fn)(SDL_Renderer *);
typedef int (*update_texture_fn)(SDL_Texture *, const SDL_Rect *, const void *, int);
typedef void (*flip_fn)(SDL_Surface *);
typedef SDL_Window *(*create_window_fn)(const char *, int, int, int, int, uint32_t);

/* SDL_GetWindowSize also keeps texture-only capture useful before first present. */
static void refresh_window_size(void) {
    static void (*get_size)(SDL_Window *, int *, int *);
    if (!get_size) get_size = (void (*)(SDL_Window *, int *, int *))dlsym(RTLD_NEXT, "SDL_GetWindowSize");
    if (capture_window && get_size) get_size(capture_window, &win_width, &win_height);
}

void SDL_RenderPresent(SDL_Renderer *renderer) {
    static render_present_fn real_fn;
    typedef int (*read_pixels_fn)(SDL_Renderer *, const SDL_Rect *, SDL_PixelFormatEnum, void *, int);
    static read_pixels_fn read_pixels;
    static int (*get_output_size)(SDL_Renderer *, int *, int *);
    if (!real_fn) real_fn = (render_present_fn)dlsym(RTLD_NEXT, "SDL_RenderPresent");
    if (!read_pixels) read_pixels = (read_pixels_fn)dlsym(RTLD_NEXT, "SDL_RenderReadPixels");
    if (!get_output_size) get_output_size = (int (*)(SDL_Renderer *, int *, int *))dlsym(RTLD_NEXT, "SDL_GetRendererOutputSize");
    initialize();
    pthread_mutex_lock(&capture_lock);
    int w=0, h=0;
    if (get_output_size && get_output_size(renderer, &w, &h) == 0) {
        win_width = w > 0 ? w : 0;
        win_height = h > 0 ? h : 0;
    }
    /* Repeated dummy presentations may contain aspect-corrected padding even
       when the native texture hasn't changed. Keep the last clean texture. */
    if (!native_pending && !(dummy_native_captured && dummy_video_driver()) &&
        read_pixels && w > 0 && h > 0 && w <= 16384 && h <= 16384) {
        size_t pitch = (size_t)w * 4u, bytes = pitch * (size_t)h;
        if (bytes <= 128u*1024u*1024u && ensure_scratch(bytes) &&
            read_pixels(renderer, NULL, SDL_PIXELFORMAT_ABGR8888, rgba_scratch, (int)pitch) == 0)
            publish_rgba(rgba_scratch, w, h, (int)pitch, 0, 1, 2, 3, 1);
    }
    native_pending = 0;
    pthread_mutex_unlock(&capture_lock);
    /* SDL requires main-target readback before presentation. */
    if (real_fn) real_fn(renderer);
}

int SDL_UpdateTexture(SDL_Texture *texture, const SDL_Rect *rect, const void *data, int pitch) {
    static update_texture_fn real_fn;
    typedef int (*query_texture_fn)(SDL_Texture *, uint32_t *, int *, int *, int *);
    static query_texture_fn query;
    if (!real_fn) real_fn = (update_texture_fn)dlsym(RTLD_NEXT, "SDL_UpdateTexture");
    if (!query) query = (query_texture_fn)dlsym(RTLD_NEXT, "SDL_QueryTexture");
    int result = real_fn ? real_fn(texture, rect, data, pitch) : -1;
    uint32_t format=0;
    int w=0, h=0;
    if (result == 0 && data && query && query(texture, &format, NULL, &w, &h) == 0 &&
        w == (int)TARGET_W && h == (int)TARGET_H &&
        (!rect || (rect->x == 0 && rect->y == 0 && rect->w == w && rect->h == h))) {
        initialize();
        pthread_mutex_lock(&capture_lock);
        refresh_window_size();
        if (capture_buffer(data, w, h, pitch, format, 0)) {
            native_pending = 1;
            if (dummy_video_driver()) dummy_native_captured = 1;
        }
        pthread_mutex_unlock(&capture_lock);
    }
    return result;
}

void SDL_Flip(SDL_Surface *surface) {
    static flip_fn real_fn;
    if (!real_fn) real_fn = (flip_fn)dlsym(RTLD_NEXT, "SDL_Flip");
    if (real_fn) real_fn(surface);
    if (!surface || !surface->format) return;
    initialize();
    pthread_mutex_lock(&capture_lock);
    refresh_window_size();
    capture_buffer(surface->pixels, surface->w, surface->h, surface->pitch, surface->format->format, 2);
    pthread_mutex_unlock(&capture_lock);
}

static void terminal_window_size(int *w, int *h) {
    /* Dummy windows only need the native framebuffer, even if Doom's config
       requests a larger, aspect-corrected desktop window. */
    if (dummy_video_driver()) {
        *w = (int)TARGET_W;
        *h = (int)TARGET_H;
    }
}

SDL_Window *SDL_CreateWindow(const char *title, int x, int y, int w, int h, uint32_t flags) {
    static create_window_fn real_fn;
    if (!real_fn) real_fn = (create_window_fn)dlsym(RTLD_NEXT, "SDL_CreateWindow");
    terminal_window_size(&w, &h);
    SDL_Window *window = real_fn ? real_fn(title, x, y, w, h, flags) : NULL;
    if (window) {
        pthread_mutex_lock(&capture_lock);
        capture_window = window;
        win_width = w > 0 ? w : 0;
        win_height = h > 0 ? h : 0;
        pthread_mutex_unlock(&capture_lock);
    }
    return window;
}

/* Chocolate Doom sets an aspect-corrected minimum and resizes after window
   creation. Keep those later requests from growing a dummy window to 320x240. */
void SDL_SetWindowMinimumSize(SDL_Window *window, int w, int h) {
    static void (*real_fn)(SDL_Window *, int, int);
    if (!real_fn) real_fn = (void (*)(SDL_Window *, int, int))dlsym(RTLD_NEXT, "SDL_SetWindowMinimumSize");
    terminal_window_size(&w, &h);
    if (real_fn) real_fn(window, w, h);
}

void SDL_SetWindowSize(SDL_Window *window, int w, int h) {
    static void (*real_fn)(SDL_Window *, int, int);
    if (!real_fn) real_fn = (void (*)(SDL_Window *, int, int))dlsym(RTLD_NEXT, "SDL_SetWindowSize");
    terminal_window_size(&w, &h);
    if (real_fn) real_fn(window, w, h);
}

void SDL_DestroyWindow(SDL_Window *window) {
    static void (*real_fn)(SDL_Window *);
    if (!real_fn) real_fn = (void (*)(SDL_Window *))dlsym(RTLD_NEXT, "SDL_DestroyWindow");
    pthread_mutex_lock(&capture_lock);
    if (window == capture_window) {
        capture_window = NULL;
        win_width = win_height = 0;
        dummy_native_captured = 0;
    }
    pthread_mutex_unlock(&capture_lock);
    if (real_fn) real_fn(window);
}

__attribute__((constructor)) static void shim_start(void) {
    initialize();
    atexit(cleanup);
}

__attribute__((destructor)) static void shim_stop(void) {
    cleanup();
    free(rgba_scratch);
}
