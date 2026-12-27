package doom

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

func TestShimInputIPCAndInterception(t *testing.T) {
	_, file, _, _ := runtime.Caller(0)
	dir := t.TempDir()
	q, err := createInputQueue(filepath.Join(dir, "input"))
	if err != nil {
		t.Fatal(err)
	}
	defer q.close()
	p := inputTranslator{mode: "terminal", emit: q.push}
	if err := p.key('w', 1, 0, true, time.Now()); err != nil {
		t.Fatal(err)
	}
	p.toggleMouse()
	for _, seq := range []string{"\x1b[<0;10;20M", "\x1b[<32;13;18M", "\x1b[<0;13;18m"} {
		if err := p.sequence(seq, time.Now()); err != nil {
			t.Fatal(err)
		}
	}
	source := filepath.Join(dir, "input.c")
	program := fmt.Sprintf(shimInputHarness, filepath.Join(filepath.Dir(file), "../../doom/shim/loomdoom_shim.c"))
	if err := os.WriteFile(source, []byte(program), 0600); err != nil {
		t.Fatal(err)
	}
	bin := filepath.Join(dir, "input-test")
	if output, err := exec.Command("cc", "-std=c11", "-Wall", "-Wextra", "-Werror", source, "-ldl", "-lrt", "-lpthread", "-o", bin).CombinedOutput(); err != nil {
		t.Fatalf("compile input harness: %v\n%s", err, output)
	}
	cmd := exec.Command(bin)
	cmd.Env = append(os.Environ(), "LOOM_DOOM_INPUT_SHM="+q.file.Name())
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("input harness: %v\n%s", err, output)
	}
}

const shimInputHarness = `
#define _GNU_SOURCE
#include <assert.h>
#define constructor unused
#define destructor unused
static void *fake_dlsym(void *, const char *);
#define dlsym fake_dlsym
#include %q
#undef dlsym
static int polls, peeps, adds, relative_mode = -1, window_grab = -1;
static uint32_t fake_flags(SDL_Window *w) { (void)w; return 0x40; }
static int fake_relative(SDL_bool enabled) { relative_mode = enabled; return 0; }
static void fake_grab(SDL_Window *w, SDL_bool grabbed) { (void)w; window_grab = grabbed; }
static int fake_poll(SDL_Event *e) {
    ++polls;
    if (e) { memset(e, 0, sizeof(*e)); e->type = 0x200; e->bytes[12] = 13; }
    return 1;
}
static int fake_peep(SDL_Event *e, int n, int action, uint32_t min, uint32_t max) {
    (void)e; (void)n; (void)min; (void)max;
    ++peeps;
    if (action == 0) ++adds;
    return 0;
}
static uint32_t fake_mouse(int *x, int *y) { *x = 7; *y = 8; return 4; }
static void *fake_dlsym(void *h, const char *name) {
    (void)h;
    if (!strcmp(name, "SDL_PollEvent")) return (void *)fake_poll;
    if (!strcmp(name, "SDL_PeepEvents")) return (void *)fake_peep;
    if (!strcmp(name, "SDL_GetRelativeMouseState")) return (void *)fake_mouse;
    if (!strcmp(name, "SDL_GetWindowFlags")) return (void *)fake_flags;
    if (!strcmp(name, "SDL_SetRelativeMouseMode")) return (void *)fake_relative;
    if (!strcmp(name, "SDL_SetWindowGrab")) return (void *)fake_grab;
    return NULL;
}
int main(void) {
    SDL_Event e[4];
    assert(SDL_GetWindowFlags(NULL) == 0x200);
    assert(setenv("LOOM_DOOM_INPUT_MODE", "hybrid", 1) == 0);
    SDL_SetRelativeMouseMode(1); SDL_SetWindowGrab(NULL, 1);
    assert(relative_mode == 0 && window_grab == 0);
    /* NULL polling is a non-consuming query. */
    assert(SDL_PollEvent(NULL) == 1 && polls == 0);
    assert(SDL_PeepEvents(e, 1, 1, 0x300, 0x301) == 1);
    assert(e[0].type == 0x300 && event_word(e, 16) == 82 && event_word(e, 20) == 'w');
    assert(e[0].bytes[12] == 1 && peeps == 0);
    assert(SDL_PeepEvents(e, 1, 1, 0x303, 0x303) == 1 && e[0].bytes[12] == 'w');
    /* Range GET skips but retains the key for a later Poll. */
    assert(SDL_PeepEvents(e, 1, 2, 0x401, 0x402) == 1 && e[0].type == 0x401);
    assert(SDL_PollEvent(e) == 1 && e[0].type == 0x300 && polls == 0);
    assert(SDL_PollEvent(e) == 1 && e[0].type == 0x303 && polls == 0);
    assert(SDL_PeepEvents(NULL, 0, 2, 0x400, 0x402) == 2);
    assert(SDL_PeepEvents(e, 2, 1, 0x400, 0x402) == 2);
    assert(e[0].type == 0x400 && (int32_t)event_word(e, 28) == 24 && (int32_t)event_word(e, 32) == -16);
    int x, y;
    assert(SDL_GetRelativeMouseState(&x, &y) == 5 && x == 7 && y == 8);
    assert(SDL_PollEvent(e) == 1 && e[0].type == 0x400);
    assert(SDL_GetRelativeMouseState(&x, &y) == 5 && x == 31 && y == -8);
    assert(SDL_GetRelativeMouseState(&x, &y) == 5 && x == 7 && y == 8);
    assert(SDL_PeepEvents(e, 1, 2, 0x402, 0x402) == 1 && e[0].type == 0x402);
    assert(SDL_GetRelativeMouseState(&x, &y) == 4);
    assert(SDL_PollEvent(e) == 1 && polls == 1 && e[0].type == 0x200);
    assert(e[0].bytes[12] == 12);
    assert(SDL_PeepEvents(e, 1, 0, 0, UINT32_MAX) == 0 && adds == 1);
    assert(atomic_load(&input_map->head) == atomic_load(&input_map->tail));
    const uint32_t keys[][2] = {{26, 82}, {22, 81}, {4, 54}, {7, 55}, {8, 8}};
    for (unsigned i = 0; i < sizeof(keys) / sizeof(keys[0]); ++i) {
        SDL_Event key;
        memset(&key, 0, sizeof(key));
        key.type = 0x301;
        memcpy(key.bytes + 16, &keys[i][0], 4);
        key.bytes[20] = 'x';
        remap_wasd(&key);
        assert(event_word(&key, 16) == keys[i][1] && event_word(&key, 20) == 'x');
    }
    assert(setenv("LOOM_DOOM_WASD", "0", 1) == 0);
    SDL_Event off;
    memset(&off, 0, sizeof(off));
    off.type = 0x300;
    off.bytes[16] = 26;
    remap_wasd(&off);
    assert(event_word(&off, 16) == 26);
    unsetenv("LOOM_DOOM_WASD");
    munmap(input_map, INPUT_BYTES);
    input_map = NULL;
    unsetenv("LOOM_DOOM_INPUT_SHM"); unsetenv("LOOM_DOOM_INPUT_MODE");
    assert(SDL_GetWindowFlags(NULL) == 0x40);
    SDL_SetRelativeMouseMode(1); SDL_SetWindowGrab(NULL, 1);
    assert(relative_mode == 1 && window_grab == 1);
    /* With injection disabled, native input remains intact. */
    assert(SDL_PollEvent(e) == 1 && polls == 2);
    assert(e[0].bytes[12] == 13);
    return 0;
}
`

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
    /* A full native dummy texture must survive repeated presentations without
       falling back to a pillarboxed renderer buffer. Compare every pixel,
       including x=319, rather than only checking frame dimensions. */
    assert(SDL_UpdateTexture(NULL, NULL, native, TARGET_W*4) == 0);
    seq = header->seq;
    int previous_reads = reads;
    SDL_RenderPresent(NULL);
    SDL_RenderPresent(NULL);
    assert(reads == previous_reads && header->seq == seq);
    assert(header->capture_source == 0 && !memcmp(output, native, PIXEL_BYTES));
    native[PIXEL_BYTES-4] = 123;
    SDL_Rect full = {0, 0, 320, 200};
    assert(SDL_UpdateTexture(NULL, &full, native, TARGET_W*4) == 0);
    SDL_RenderPresent(NULL);
    assert(header->seq > seq && output[PIXEL_BYTES-4] == 123);
    assert(!memcmp(output, native, PIXEL_BYTES));
    video_driver = NULL;
    assert(setenv("SDL_VIDEODRIVER", "dummy", 1) == 0);
    window = SDL_CreateWindow("Doom", 10, 20, 640, 480, 0);
    assert(window && output_w == 320 && output_h == 200);
    free(rgba_scratch);
    return 0;
}
`
