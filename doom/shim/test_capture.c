#define _GNU_SOURCE
#include <stdint.h>
#include <stddef.h>

typedef struct SDL_Window SDL_Window;
typedef struct SDL_Renderer SDL_Renderer;
extern int SDL_Init(uint32_t flags);
extern SDL_Window *SDL_CreateWindow(const char *, int, int, int, int, uint32_t);
extern SDL_Renderer *SDL_CreateRenderer(SDL_Window *, int, uint32_t);
extern int SDL_SetRenderDrawColor(SDL_Renderer *, uint8_t, uint8_t, uint8_t, uint8_t);
extern int SDL_RenderClear(SDL_Renderer *);
extern void SDL_RenderPresent(SDL_Renderer *);
extern void SDL_Delay(uint32_t);
extern void SDL_DestroyRenderer(SDL_Renderer *);
extern void SDL_DestroyWindow(SDL_Window *);
extern void SDL_Quit(void);

#define SDL_INIT_VIDEO 0x00000020u
#define SDL_WINDOWPOS_UNDEFINED 0x1fff0000
#define SDL_RENDERER_SOFTWARE 0x00000001u

int main(void) {
    if (SDL_Init(SDL_INIT_VIDEO) != 0) return 1;
    SDL_Window *window = SDL_CreateWindow("loom shim probe", SDL_WINDOWPOS_UNDEFINED,
                                          SDL_WINDOWPOS_UNDEFINED, 320, 200, 0);
    if (!window) return 2;
    SDL_Renderer *renderer = SDL_CreateRenderer(window, -1, SDL_RENDERER_SOFTWARE);
    if (!renderer) return 3;
    SDL_SetRenderDrawColor(renderer, 220, 40, 90, 255);
    SDL_RenderClear(renderer);
    SDL_RenderPresent(renderer);
    SDL_Delay(50);
    SDL_DestroyRenderer(renderer);
    SDL_DestroyWindow(window);
    SDL_Quit();
    return 0;
}
