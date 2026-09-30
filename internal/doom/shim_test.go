package doom

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
)

// Exercise the actual shim with fake SDL functions and private buffers. No live
// SDL window, SHM object, or user media is read or changed by this test.
func TestShimNativeAndIntegerBackpath(t *testing.T) {
	cc, err := exec.LookPath("cc")
	if err != nil {
		t.Fatal("C compiler required for capture shim verification:", err)
	}
	_, file, _, _ := runtime.Caller(0)
	shim := filepath.Join(filepath.Dir(file), "../../doom/shim/loomdoom_shim.c")
	dir := t.TempDir()
	source := filepath.Join(dir, "capture.c")
	program := fmt.Sprintf(shimCaptureHarness, shim)
	if err := os.WriteFile(source, []byte(program), 0600); err != nil {
		t.Fatal(err)
	}
	binary := filepath.Join(dir, "capture")
	if output, err := exec.Command(cc, "-std=c11", "-Wall", "-Wextra", "-Werror", source, "-ldl", "-lrt", "-lpthread", "-o", binary).CombinedOutput(); err != nil {
		t.Fatalf("compile capture harness: %v\n%s", err, output)
	}
	if output, err := exec.Command(binary).CombinedOutput(); err != nil {
		t.Fatalf("capture harness: %v\n%s", err, output)
	}
}

const shimCaptureHarness = `
#define _GNU_SOURCE
#include <dlfcn.h>
#include <assert.h>
#include <stdio.h>
/* Disable automatic SHM initialization/cleanup in this private-buffer harness. */
#define constructor unused
#define destructor unused
static void *fake_dlsym(void *, const char *);
#define dlsym fake_dlsym
#include %q
#undef dlsym
static int reads, presents, updates, query_failed, update_failed;
static int output_w = 1600, output_h = 1200;
static const char *video_driver = "x11";
static int minimum_w, minimum_h;
static int texture_w = 320, texture_h = 200;
static uint32_t texture_format = SDL_PIXELFORMAT_ABGR8888;
static unsigned char native[PIXEL_BYTES];
static unsigned char output[PIXEL_BYTES];
static frame_header test_header;

static int fake_update(SDL_Texture *t, const SDL_Rect *r, const void *p, int pitch) {
    (void)t; (void)r; (void)p; (void)pitch;
    ++updates;
    return update_failed ? -1 : 0;
}
static int fake_query(SDL_Texture *t, uint32_t *f, int *a, int *w, int *h) {
    (void)t; (void)a;
    *f = texture_format; *w = texture_w; *h = texture_h;
    return query_failed ? -1 : 0;
}
static int fake_size(SDL_Renderer *r, int *w, int *h) {
    (void)r; *w = output_w; *h = output_h; return 0;
}
static void fake_window_size(SDL_Window *window, int *w, int *h) {
    (void)window; *w = output_w; *h = output_h;
}
static const char *fake_driver(void) { return video_driver; }
static SDL_Window *fake_create_window(const char *title, int x, int y, int w, int h, uint32_t flags) {
    assert(!strcmp(title, "Doom") && x == 10 && y == 20 && flags == 0);
    output_w = w; output_h = h;
    return (SDL_Window *)1;
}
static void fake_set_size(SDL_Window *window, int w, int h) {
    assert(window == (SDL_Window *)1);
    output_w = w; output_h = h;
}
static void fake_set_minimum(SDL_Window *window, int w, int h) {
    assert(window == (SDL_Window *)1);
    minimum_w = w; minimum_h = h;
}
static void fake_present(SDL_Renderer *r) { (void)r; ++presents; }
static int fake_read(SDL_Renderer *r, const SDL_Rect *rect, uint32_t f, void *p, int pitch) {
    (void)r; (void)rect;
    assert(f == SDL_PIXELFORMAT_ABGR8888);
    /* Every read must precede the real presentation for that frame. */
    assert(presents == reads + 1);
    ++reads;
    for (int y=0; y<output_h; ++y) for (int x=0; x<output_w; ++x) {
        unsigned char *dst = (unsigned char *)p + (size_t)y*pitch + x*4;
        memcpy(dst, native + ((size_t)(y/6)*TARGET_W + x/5)*4, 4);
    }
    return 0;
}
static void *fake_dlsym(void *handle, const char *name) {
    (void)handle;
    if (!strcmp(name, "SDL_UpdateTexture")) return (void *)fake_update;
    if (!strcmp(name, "SDL_QueryTexture")) return (void *)fake_query;
    if (!strcmp(name, "SDL_GetRendererOutputSize")) return (void *)fake_size;
    if (!strcmp(name, "SDL_GetWindowSize")) return (void *)fake_window_size;
    if (!strcmp(name, "SDL_GetCurrentVideoDriver")) return (void *)fake_driver;
    if (!strcmp(name, "SDL_CreateWindow")) return (void *)fake_create_window;
    if (!strcmp(name, "SDL_SetWindowSize")) return (void *)fake_set_size;
    if (!strcmp(name, "SDL_SetWindowMinimumSize")) return (void *)fake_set_minimum;
    if (!strcmp(name, "SDL_RenderPresent")) return (void *)fake_present;
    if (!strcmp(name, "SDL_RenderReadPixels")) return (void *)fake_read;
    return NULL;
}
int main(void) {
    initialized = 1;
    header = &test_header;
    pixels = output;
    capture_window = (SDL_Window *)1;
    for (unsigned y=0; y<TARGET_H; ++y) for (unsigned x=0; x<TARGET_W; ++x) {
        unsigned char *p = native + ((size_t)y*TARGET_W+x)*4;
        p[0] = (unsigned char)x; p[1] = (unsigned char)y;
        p[2] = (x+y)&1 ? 255 : 0; p[3] = 255;
    }
    assert(SDL_UpdateTexture(NULL, NULL, native, TARGET_W*4) == 0);
    assert(header->capture_source == 0 && header->src_width == 320 && header->src_height == 200);
    assert(header->win_width == 1600 && header->win_height == 1200);
    assert(!memcmp(output, native, PIXEL_BYTES));
    uint64_t seq = header->seq;
    SDL_RenderPresent(NULL);
    assert(reads == 0 && presents == 1 && header->seq == seq);
    /* A missing texture tap on the next frame must enable readback again. */
    SDL_RenderPresent(NULL);
    assert(reads == 1 && presents == 2 && header->capture_source == 1);
    assert(header->src_width == 320 && header->src_height == 200);
    assert(header->win_width == 1600 && header->win_height == 1200);
    assert(!memcmp(output, native, PIXEL_BYTES));
    /* Failed updates, partial updates, query errors and non-native textures
       must never suppress fallback or publish incomplete data. */
    seq = header->seq;
    update_failed = 1;
    assert(SDL_UpdateTexture(NULL, NULL, native, TARGET_W*4) == -1);
    update_failed = 0;
    SDL_Rect partial = {0, 0, 10, 10};
    SDL_UpdateTexture(NULL, &partial, native, TARGET_W*4);
    query_failed = 1;
    SDL_UpdateTexture(NULL, NULL, native, TARGET_W*4);
    query_failed = 0;
    texture_w = 640;
    SDL_UpdateTexture(NULL, NULL, native, TARGET_W*4);
    texture_w = 320;
    SDL_UpdateTexture(NULL, NULL, native, 1);
    assert(header->seq == seq && !native_pending);
    SDL_RenderPresent(NULL);
    assert(reads == 2 && presents == 3);
    /* Zero-sized output must still present and must not allocate/read pixels. */
    output_w = output_h = 0;
    SDL_RenderPresent(NULL);
    assert(reads == 2 && presents == 4);
    SDL_UpdateTexture(NULL, NULL, native, TARGET_W*4);
    assert(header->win_width == 0 && header->win_height == 0);
    /* Check SDL packed-format channel order and the surface path. */
    unsigned char argb[PIXEL_BYTES];
    for (unsigned i=0; i<PIXEL_BYTES; i+=4) {
        argb[i]=30; argb[i+1]=20; argb[i+2]=10; argb[i+3]=255;
    }
    assert(capture_buffer(argb, 320, 200, 1280, SDL_PIXELFORMAT_ARGB8888, 2));
    assert(header->capture_source == 2 && output[0] == 10 && output[1] == 20 && output[2] == 30 && output[3] == 255);
    /* Actual SDL driver takes precedence over the requested environment. */
    assert(setenv("SDL_VIDEODRIVER", "dummy", 1) == 0);
    SDL_Window *window = SDL_CreateWindow("Doom", 10, 20, 1600, 1200, 0);
    assert(window && output_w == 1600 && output_h == 1200);
    SDL_SetWindowMinimumSize(window, 320, 240);
    assert(minimum_w == 320 && minimum_h == 240);
    SDL_SetWindowSize(window, 640, 480);
    assert(output_w == 640 && output_h == 480);
    video_driver = "dummy";
    assert(setenv("SDL_VIDEODRIVER", "x11", 1) == 0);
    window = SDL_CreateWindow("Doom", 10, 20, 1600, 1200, 0);
    assert(window && output_w == 320 && output_h == 200);
    SDL_SetWindowMinimumSize(window, 320, 240);
    assert(minimum_w == 320 && minimum_h == 200);
    SDL_SetWindowSize(window, 640, 480);
    assert(output_w == 320 && output_h == 200);
    refresh_window_size();
    assert(capture_buffer(native, 320, 200, 1280, SDL_PIXELFORMAT_ABGR8888, 1));
    assert(header->win_width == 320 && header->win_height == 200 && header->capture_source == 3);
    video_driver = NULL;
    assert(setenv("SDL_VIDEODRIVER", "dummy", 1) == 0);
    window = SDL_CreateWindow("Doom", 10, 20, 640, 480, 0);
    assert(window && output_w == 320 && output_h == 200);
    free(rgba_scratch);
    return 0;
}
`
