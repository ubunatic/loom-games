#define _GNU_SOURCE
#include <dlfcn.h>
#include <errno.h>
#include <fcntl.h>
#include <pthread.h>
#include <stdatomic.h>
#include <stdint.h>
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
#define SHM_BYTES (HEADER_BYTES + PIXEL_BYTES)
#define FORMAT_RGB 1u
#define FORMAT_RGBA 2u

typedef struct {
    _Atomic uint64_t seq;
    uint32_t width;
    uint32_t height;
    uint32_t pitch;
    uint32_t format;
    uint64_t timestamp_ns;
    uint8_t reserved[32];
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

static void cleanup(void) {
    pthread_mutex_lock(&capture_lock);
    if (shm_map && shm_map != MAP_FAILED) munmap(shm_map, SHM_BYTES);
    if (shm_fd >= 0) close(shm_fd);
    shm_map = NULL;
    shm_fd = -1;
    header = NULL;
    pixels = NULL;
    pthread_mutex_unlock(&capture_lock);
}

static void initialize(void) {
    pthread_mutex_lock(&capture_lock);
    if (!initialized) {
        initialized = 1;
        shm_fd = shm_open(SHM_NAME, O_CREAT | O_RDWR, 0600);
        if (shm_fd >= 0 && ftruncate(shm_fd, SHM_BYTES) == 0) {
            shm_map = mmap(NULL, SHM_BYTES, PROT_READ | PROT_WRITE, MAP_SHARED, shm_fd, 0);
            if (shm_map != MAP_FAILED) {
                header = (frame_header *)shm_map;
                pixels = shm_map + HEADER_BYTES;
                frame_seq = atomic_load_explicit(&header->seq, memory_order_relaxed);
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
    case SDL_PIXELFORMAT_RGBA8888: *r=0; *g=1; *b=2; *a=3; return 4;
    case SDL_PIXELFORMAT_BGRA8888: *r=2; *g=1; *b=0; *a=3; return 4;
    case SDL_PIXELFORMAT_ARGB8888: *r=1; *g=2; *b=3; *a=0; return 4;
    case SDL_PIXELFORMAT_ABGR8888: *r=3; *g=2; *b=1; *a=0; return 4;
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

static void publish_rgba(const unsigned char *src, int width, int height, int pitch,
                         unsigned r, unsigned g, unsigned b, unsigned a) {
    if (!src || width <= 0 || height <= 0 || pitch <= 0) return;
    initialize();
    if (!header || !pixels) return;

    const size_t required = (size_t)width * (size_t)height * 4u;
    if (required > 128u * 1024u * 1024u) return;
    pthread_mutex_lock(&capture_lock);
    for (unsigned y = 0; y < TARGET_H; ++y) {
        unsigned sy = (unsigned)((uint64_t)y * (unsigned)height / TARGET_H);
        const unsigned char *row = src + (size_t)sy * (size_t)pitch;
        for (unsigned x = 0; x < TARGET_W; ++x) {
            unsigned sx = (unsigned)((uint64_t)x * (unsigned)width / TARGET_W);
            const unsigned char *p = row + (size_t)sx * 4u;
            /* Source may alias rgba_scratch; never resample into it. */
            unsigned char *q = publish_pixels + ((size_t)y * TARGET_W + x) * 4u;
            q[0] = p[r]; q[1] = p[g]; q[2] = p[b]; q[3] = p[a];
        }
    }
    uint64_t odd = (frame_seq += 2u) - 1u;
    atomic_store_explicit(&header->seq, odd, memory_order_release);
    memcpy(pixels, publish_pixels, PIXEL_BYTES);
    header->width = TARGET_W;
    header->height = TARGET_H;
    header->pitch = TARGET_W * 4u;
    header->format = FORMAT_RGBA;
    header->timestamp_ns = now_ns();
    atomic_store_explicit(&header->seq, odd + 1u, memory_order_release);
    pthread_mutex_unlock(&capture_lock);
}

static void capture_surface(SDL_Surface *surface) {
    if (!surface || !surface->format || !surface->pixels) return;
    unsigned r, g, b, a;
    uint32_t out_format;
    int bpp = pixel_layout(surface->format->format, &r, &g, &b, &a, &out_format);
    (void)out_format;
    if (!bpp || surface->pitch < surface->w * bpp) return;
    if (bpp == 4) {
        publish_rgba(surface->pixels, surface->w, surface->h, surface->pitch, r, g, b, a);
        return;
    }
    pthread_mutex_lock(&capture_lock);
    if (!ensure_scratch((size_t)surface->w * (size_t)surface->h * 4u)) {
        pthread_mutex_unlock(&capture_lock);
        return;
    }
    for (int y = 0; y < surface->h; ++y) {
        const unsigned char *row = (const unsigned char *)surface->pixels + (size_t)y * (size_t)surface->pitch;
        for (int x = 0; x < surface->w; ++x) {
            const unsigned char *p = row + (size_t)x * 3u;
            unsigned char *q = rgba_scratch + ((size_t)y * (size_t)surface->w + (size_t)x) * 4u;
            q[0]=p[r]; q[1]=p[g]; q[2]=p[b]; q[3]=255;
        }
    }
    pthread_mutex_unlock(&capture_lock);
    publish_rgba(rgba_scratch, surface->w, surface->h, surface->w * 4, 0, 1, 2, 3);
}

typedef void (*render_present_fn)(SDL_Renderer *);
typedef int (*update_texture_fn)(SDL_Texture *, const SDL_Rect *, const void *, int);
typedef void (*flip_fn)(SDL_Surface *);
typedef SDL_Window *(*create_window_fn)(const char *, int, int, int, int, uint32_t);

void SDL_RenderPresent(SDL_Renderer *renderer) {
    static render_present_fn real_fn;
    if (!real_fn) real_fn = (render_present_fn)dlsym(RTLD_NEXT, "SDL_RenderPresent");
    if (real_fn) real_fn(renderer);

    typedef int (*read_pixels_fn)(SDL_Renderer *, const SDL_Rect *, SDL_PixelFormatEnum, void *, int);
    static read_pixels_fn read_pixels;
    static int (*get_output_size)(SDL_Renderer *, int *, int *);
    if (!read_pixels) read_pixels = (read_pixels_fn)dlsym(RTLD_NEXT, "SDL_RenderReadPixels");
    if (!get_output_size) get_output_size = (int (*)(SDL_Renderer *, int *, int *))dlsym(RTLD_NEXT, "SDL_GetRendererOutputSize");
    if (!read_pixels || !get_output_size) return;
    int w=0, h=0;
    if (get_output_size(renderer, &w, &h) != 0 || w <= 0 || h <= 0 || w > 16384 || h > 16384) return;
    size_t pitch=(size_t)w*4u, bytes=pitch*(size_t)h;
    if (bytes > 128u*1024u*1024u || !ensure_scratch(bytes)) return;
    if (read_pixels(renderer, NULL, SDL_PIXELFORMAT_ABGR8888, rgba_scratch, (int)pitch) == 0)
        publish_rgba(rgba_scratch, w, h, (int)pitch, 0, 1, 2, 3);
}

int SDL_UpdateTexture(SDL_Texture *texture, const SDL_Rect *rect, const void *data, int pitch) {
    static update_texture_fn real_fn;
    if (!real_fn) real_fn = (update_texture_fn)dlsym(RTLD_NEXT, "SDL_UpdateTexture");
    if (real_fn) {
        int result = real_fn(texture, rect, data, pitch);
        if (result == 0 && data && !rect) {
            typedef void (*query_texture_fn)(SDL_Texture *, uint32_t *, int *, int *, int *);
            static query_texture_fn query;
            if (!query) query = (query_texture_fn)dlsym(RTLD_NEXT, "SDL_QueryTexture");
            uint32_t format=0; int access=0, w=0, h=0;
            if (query) query(texture, &format, &access, &w, &h);
            unsigned r,g,b,a; uint32_t published;
            int bpp = pixel_layout(format, &r, &g, &b, &a, &published);
            (void)access; (void)published;
            if (bpp && w > 0 && h > 0 && pitch >= w*bpp) {
                if (bpp == 4) publish_rgba(data, w, h, pitch, r,g,b,a);
                else {
                    pthread_mutex_lock(&capture_lock);
                    int scratch_ok=ensure_scratch((size_t)w*(size_t)h*4u);
                    if (scratch_ok) {
                        const unsigned char *src=data;
                        for (int y=0; y<h; ++y) for (int x=0; x<w; ++x) {
                            const unsigned char *p=src+(size_t)y*(size_t)pitch+(size_t)x*3u;
                            unsigned char *q=rgba_scratch+((size_t)y*(size_t)w+(size_t)x)*4u;
                            q[0]=p[r]; q[1]=p[g]; q[2]=p[b]; q[3]=255;
                        }
                    }
                    pthread_mutex_unlock(&capture_lock);
                    if (scratch_ok) publish_rgba(rgba_scratch,w,h,w*4,0,1,2,3);
                }
            }
        }
        return result;
    }
    return -1;
}

void SDL_Flip(SDL_Surface *surface) {
    static flip_fn real_fn;
    if (!real_fn) real_fn = (flip_fn)dlsym(RTLD_NEXT, "SDL_Flip");
    if (real_fn) real_fn(surface);
    capture_surface(surface);
}

SDL_Window *SDL_CreateWindow(const char *title, int x, int y, int w, int h, uint32_t flags) {
    static create_window_fn real_fn;
    if (!real_fn) real_fn = (create_window_fn)dlsym(RTLD_NEXT, "SDL_CreateWindow");
    return real_fn ? real_fn(title, x, y, w, h, flags) : NULL;
}

__attribute__((constructor)) static void shim_start(void) {
    initialize();
    atexit(cleanup);
}

__attribute__((destructor)) static void shim_stop(void) {
    cleanup();
    free(rgba_scratch);
}
